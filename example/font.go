package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"unicode"
)

// face is one font file, with what @font-face says of it.
type face struct {
	family string
	weight int
	italic bool
	mime   string
	data   []byte
	covers map[rune]bool
	used   bool
}

const maxTable = 64 << 20 // bytes

var errShort = errors.New("the font is cut short")

// fontTables opens a WOFF 1 or a TrueType file. WOFF 2 needs Brotli, which
// this program does not have: such a font cannot be read, and so gives no permission.
func fontTables(b []byte) (mime string, tables map[string][]byte, err error) {
	if len(b) < 14 {
		return "", nil, errShort
	}
	be := binary.BigEndian
	start, size, count := 12, 16, int(be.Uint16(b[4:]))
	switch string(b[:4]) {
	case "wOFF":
		mime, start, size, count = "font/woff", 44, 20, int(be.Uint16(b[12:]))
	case "\x00\x01\x00\x00", "true":
		mime = "font/ttf"
	case "wOF2":
		return "", nil, errors.New("this program cannot read WOFF 2")
	default:
		return "", nil, errors.New("it is not a WOFF or a TrueType font")
	}
	tables = map[string][]byte{}
	for i := range count {
		at := start + i*size
		if at+size > len(b) {
			return "", nil, errShort
		}
		r := b[at:]
		offset, packed, length := uint64(be.Uint32(r[4:])), uint64(be.Uint32(r[8:])), uint64(0)
		if mime == "font/ttf" {
			offset, packed = uint64(be.Uint32(r[8:])), uint64(be.Uint32(r[12:]))
			length = packed
		} else {
			length = uint64(be.Uint32(r[12:]))
		}
		if offset+packed > uint64(len(b)) || length > maxTable {
			return "", nil, errShort
		}
		data := b[offset : offset+packed]
		if packed < length {
			z, err := zlib.NewReader(bytes.NewReader(data))
			if err != nil {
				return "", nil, err
			}
			if data, err = io.ReadAll(io.LimitReader(z, int64(length))); err != nil || uint64(len(data)) != length {
				return "", nil, errShort
			}
		}
		tables[string(r[:4])] = data
	}
	return mime, tables, nil
}

// mayEmbed is font-permission and font-permission-unknown, for a whole font in
// a document that can be edited.
func mayEmbed(os2 []byte) error {
	if len(os2) < 10 {
		return errors.New("it does not say whether it may be embedded")
	}
	version, bits := binary.BigEndian.Uint16(os2), binary.BigEndian.Uint16(os2[8:])
	if version <= 1 {
		bits &= 0x000F
	}
	usage := bits & 0x000E
	several := usage&(usage-1) != 0
	switch {
	case bits&0x0200 != 0:
		return fmt.Errorf("it allows bitmaps only (fsType 0x%04X)", bits)
	case several && version >= 3:
		return fmt.Errorf("its permission contradicts itself (fsType 0x%04X)", bits)
	case usage == 0 || usage&0x0008 != 0:
		return nil
	}
	return fmt.Errorf("it does not allow embedding in a document that can be edited (fsType 0x%04X)", bits)
}

// coverage reads the characters of a cmap, of formats 4 and 12.
func coverage(cmap []byte) (out map[rune]bool, err error) {
	defer func() {
		if recover() != nil { // an offset past the end
			err = errShort
		}
	}()
	be := binary.BigEndian
	out = map[rune]bool{}
	for i := range int(be.Uint16(cmap[2:])) {
		r := cmap[4+8*i:]
		platform, encoding := be.Uint16(r), be.Uint16(r[2:])
		if platform != 0 && !(platform == 3 && (encoding == 1 || encoding == 10)) {
			continue
		}
		t := cmap[be.Uint32(r[4:]):]
		switch be.Uint16(t) {
		case 4:
			n := int(be.Uint16(t[6:])) // twice the number of segments
			for s := 0; s < n; s += 2 {
				last, first := int(be.Uint16(t[14+s:])), int(be.Uint16(t[16+n+s:]))
				delta, at := int(be.Uint16(t[16+2*n+s:])), 16+3*n+s
				offset := int(be.Uint16(t[at:]))
				for c := first; c <= last && c < 0xFFFF; c++ {
					glyph := c
					if offset != 0 {
						if glyph = int(be.Uint16(t[at+offset+2*(c-first):])); glyph == 0 {
							continue
						}
					}
					if (glyph+delta)&0xFFFF != 0 {
						out[rune(c)] = true
					}
				}
			}
		case 12:
			for g := range int(be.Uint32(t[12:])) {
				r := t[16+12*g:]
				first, last, glyph := be.Uint32(r), be.Uint32(r[4:]), be.Uint32(r[8:])
				for c := first; c <= last && c <= unicode.MaxRune; c++ {
					if glyph+c-first != 0 {
						out[rune(c)] = true
					}
				}
			}
		}
	}
	return out, nil
}

// has is whether the face can draw r, by itself or by font-replace.
func (f *face) has(r rune) bool {
	switch {
	case f.covers[r]:
		return true
	case r == 0x2011:
		return f.covers[0x2010]
	case r >= 0x2000 && r <= 0x200A, r == 0x202F, r == 0x205F:
		return f.covers[' ']
	}
	return false
}

// look is what a style asks of a font.
type look struct {
	family string
	weight int
	italic bool
}

// choose is font-choice and font-overlap: the face that draws r, or nil.
func choose(faces []*face, families []string, l look, r rune) *face {
	for _, family := range families {
		var in []*face
		for _, f := range faces {
			if f.family == family {
				in = append(in, f)
			}
		}
		if same := slices.DeleteFunc(slices.Clone(in), func(f *face) bool { return f.italic != l.italic }); len(same) > 0 {
			in = same
		}
		best := -1
		for _, f := range in {
			d, b := distance(f.weight, l.weight), distance(best, l.weight)
			if best < 0 || d < b || d == b && (f.weight < best) == (l.weight <= 500) {
				best = f.weight
			}
		}
		for _, f := range slices.Backward(in) {
			if f.weight == best && f.has(r) {
				return f
			}
		}
	}
	return nil
}

func distance(a, b int) int { return max(a-b, b-a) }

// isDrawn is false for a character with no shape of its own.
func isDrawn(r rune) bool {
	return !unicode.In(r, unicode.Cf, unicode.Cc, unicode.Variation_Selector) && r != 0x034F
}

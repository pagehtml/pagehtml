package main

import (
	"encoding/json"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

type result struct {
	Reported bool         `json:"reported"`
	Edition  *json.Number `json:"edition"`
	Text     []string     `json:"text"`
	Names    []*string    `json:"names"`
	Hidden   []string     `json:"hidden"`
	Notes    []*note      `json:"notes"`
	Links    []*link      `json:"links"`
}

type note struct {
	ID   *string `json:"id"`
	Text string  `json:"text"`
	Call *string `json:"call"`
}

type link struct {
	Text  string  `json:"text"`
	Opens *string `json:"opens"`
}

// flow gathers the text of one paragraph after another. In raw, a space is
// white space of the file and "\n" is a br.
type flow struct {
	raw    strings.Builder
	owner  *html.Node // the block that the text is directly in
	hidden bool
	emit   func(text string, owner *html.Node)
}

func (f *flow) flush() {
	if text := lines(f.raw.String()); strings.Trim(text, "\n") != "" {
		f.emit(text, f.owner)
	}
	f.raw.Reset()
}

// lines applies space-collapse and space-br.
func lines(raw string) string {
	all := strings.Split(raw, "\n")
	for i, l := range all {
		all[i] = strings.Join(strings.FieldsFunc(l, func(r rune) bool { return r == ' ' }), " ")
	}
	if n := len(all) - 1; n > 0 && all[n] == "" { // the last br opens no line
		all = all[:n]
	}
	return strings.Join(all, "\n")
}

type reader struct {
	*doc
	res   *result
	notes []*html.Node          // of res.Notes
	calls map[*html.Node]string // note → the text of its first call
	runs  []*strings.Builder    // the text of the links that are open
}

func read(d *doc) *result {
	r := &reader{doc: d, calls: map[*html.Node]string{},
		res: &result{Text: []string{}, Names: []*string{}, Hidden: []string{}, Notes: []*note{}, Links: []*link{}}}
	if d.edition != "" {
		number := json.Number(d.edition)
		r.res.Edition = &number
	}
	named := map[*html.Node]bool{}
	page := &flow{emit: func(text string, owner *html.Node) {
		r.res.Text = append(r.res.Text, text)
		var name *string
		if v, ok := d.blockNames[owner]; ok && !named[owner] {
			name = &v
		}
		named[owner] = true
		r.res.Names = append(r.res.Names, name)
	}}
	if d.body == nil {
		d.report("file-html", "the file has no body")
	} else {
		r.walk(d.body, page)
		page.flush()
	}
	for i, n := range r.notes {
		if call, ok := r.calls[n]; ok {
			r.res.Notes[i].Call = &call
		} else {
			d.report("note-reader", "the note %q has no call", attr(n, "id"))
		}
	}
	r.res.Reported = d.reported
	return r.res
}

func isNote(n *html.Node) bool {
	return n != nil && n.Data == "aside" && strings.EqualFold(strings.TrimSpace(attr(n, "role")), "doc-footnote")
}

func (r *reader) isShownNote(n *html.Node) bool {
	if !isNote(n) || !within(n, r.body) {
		return false
	}
	for ; n != nil; n = parentElement(n) {
		if r.shownAs(n) == "none" || n == r.part || inList("script style", n.Data) {
			return false
		}
	}
	return true
}

// shownAs is the display, but a damaged renderer part is always content.
func (d *doc) shownAs(n *html.Node) string {
	if _, ok := attrOK(n, rendererAttr); ok && n != d.part {
		return "block"
	}
	return d.display(n)
}

func (r *reader) add(f *flow, s string) {
	f.raw.WriteString(s)
	if !f.hidden {
		for _, b := range r.runs {
			b.WriteString(s)
		}
	}
}

func (r *reader) children(n *html.Node, f *flow) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		r.walk(c, f)
	}
}

// block reads n as a block of its own, and goes back to the block around it.
func (r *reader) block(n *html.Node, f *flow) {
	f.flush()
	owner := f.owner
	f.owner = n
	r.children(n, f)
	f.flush()
	f.owner = owner
}

var whiteSpace = strings.NewReplacer("\t", " ", "\n", " ", "\r", " ", "\f", " ")

func (r *reader) walk(n *html.Node, f *flow) {
	if n.Type == html.TextNode {
		r.add(f, whiteSpace.Replace(n.Data))
	}
	if n.Type != html.ElementNode || n == r.part || inList("script style template", n.Data) {
		return
	}
	display := r.shownAs(n)
	if display == "none" {
		if !f.hidden {
			h := &flow{hidden: true, emit: func(text string, _ *html.Node) { r.res.Hidden = append(r.res.Hidden, text) }}
			r.content(n, h, "inline")
			h.flush()
			return
		}
		// Inside hidden text all is hidden: only the shape of the blocks is asked.
		if display = firstDisplay(n); display == "none" {
			display = "inline"
		}
	}
	if isNote(n) && !f.hidden {
		f.flush()
		r.note(n)
		return
	}
	r.content(n, f, display)
}

func (r *reader) content(n *html.Node, f *flow, display string) {
	switch {
	case n.Data == "br":
		r.add(f, "\n")
	case n.Data == "img":
		if display != "inline" {
			f.flush()
		}
		if err := checkImage(attr(n, "src")); err != nil {
			r.report("image-bad", "an image cannot be shown: %v", err)
			r.add(f, whiteSpace.Replace(attr(n, "alt")))
		}
		if display != "inline" {
			f.flush()
		}
	case display != "inline":
		r.block(n, f)
	case n.Data == "a" && !f.hidden:
		r.anchor(n, f)
	default:
		r.children(n, f)
	}
}

func (r *reader) note(n *html.Node) {
	x := &note{}
	if id, ok := attrOK(n, "id"); ok {
		x.ID = &id
	}
	r.res.Notes = append(r.res.Notes, x)
	r.notes = append(r.notes, n)
	var parts []string
	f := &flow{owner: n, emit: func(text string, _ *html.Node) { parts = append(parts, text) }}
	r.children(n, f)
	f.flush()
	x.Text = strings.Join(parts, "\n")
}

func (r *reader) anchor(n *html.Node, f *flow) {
	href, ok := attrOK(n, "href")
	if !ok { // the target of a link, and not a link
		r.children(n, f)
		return
	}
	href = cleanAddress(href)
	target := r.target(href)
	call := target != nil && r.isShownNote(target)
	var l *link
	if !call {
		l = &link{}
		if target != nil || opensOutside(href) {
			l.Opens = &href
		}
		r.res.Links = append(r.res.Links, l)
		if strings.EqualFold(strings.TrimSpace(attr(n, "role")), "doc-noteref") {
			r.report("note-reader", "a call of a note that is not there: %q", href)
		}
	}
	var b strings.Builder
	r.runs = append(r.runs, &b)
	r.children(n, f)
	r.runs = r.runs[:len(r.runs)-1]
	text := lines(b.String())
	if !call {
		l.Text = text
	} else if _, again := r.calls[target]; !again {
		r.calls[target] = text
	}
}

// cleanAddress reads an address as HTML does.
func cleanAddress(s string) string {
	s = strings.NewReplacer("\t", "", "\n", "", "\r", "").Replace(s)
	return strings.TrimFunc(s, func(r rune) bool { return r <= ' ' })
}

// target is the element that an address in the file leads to, or nil.
func (d *doc) target(href string) *html.Node {
	id, ok := strings.CutPrefix(href, "#")
	if !ok {
		return nil
	}
	if n := d.ids[id]; n != nil {
		return n
	}
	if plain, err := url.PathUnescape(id); err == nil {
		return d.ids[plain]
	}
	return nil
}

func scheme(href string) string {
	s, _, ok := strings.Cut(href, ":")
	if !ok {
		return ""
	}
	return strings.ToLower(s)
}

func opensOutside(href string) bool { return inList("http https mailto tel", scheme(href)) }

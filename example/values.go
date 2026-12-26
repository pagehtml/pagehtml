package main

import (
	"regexp"
	"strings"
)

// Contexts of a declaration, spelled as in the table of properties.
const (
	onElement = "elements"
	onPage    = "@page"
	inBox     = "margin boxes"
	inFace    = "@font-face"
)

var properties = func() map[string]map[string]string { // name, context → values
	out := map[string]map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(propertyTable), "\n") {
		f := strings.Split(line, "\t")
		if out[f[0]] == nil {
			out[f[0]] = map[string]string{}
		}
		for _, ctx := range strings.Split(f[1], ", ") {
			out[f[0]][ctx] = f[2]
		}
	}
	return out
}()

// Shorthands made of one to max values, each of the longhand named here.
var sides = map[string]struct {
	longhand string
	max      int
}{
	"margin": {"margin-left", 4}, "margin-inline": {"margin-left", 2}, "margin-block": {"margin-top", 2},
	"padding": {"padding-top", 4}, "padding-inline": {"padding-top", 2}, "padding-block": {"padding-top", 2},
	"border-width": {"border-top-width", 4}, "border-style": {"border-top-style", 4}, "border-color": {"border-top-color", 4},
}

// Shorthands whose parts come in any order, each at most once.
var mixes = map[string]string{"list-style": "list-style-type list-style-position"}

func init() {
	for _, n := range strings.Fields("border border-block border-inline border-top border-right border-bottom border-left") {
		mixes[n] = "border-top-width border-top-style border-top-color"
	}
}

var logicalSide = regexp.MustCompile(`^(margin|padding|border)-(inline|block)-(start|end)(-(width|style|color))?$`)

var extensionProperty = regexp.MustCompile(`^--x-[a-z][a-z0-9]*-[a-z][a-z0-9-]*$`)

// judge says whether the core knows the property in this place, and the value.
func judge(d decl, ctx string) (name, value bool) {
	if extensionProperty.MatchString(d.name) {
		return true, true
	}
	n := d.name
	if m := logicalSide.FindStringSubmatch(n); m != nil { // css-logical names them, the table does not
		n = m[1] + "-top" + m[4]
		if m[1] == "border" && m[4] == "" {
			n = "border-top"
		}
	}
	inherit := ctx != inFace && len(d.value) == 1 && d.value[0].word("inherit")
	parts := spaced(d.value)
	if table, ok := properties[n]; ok {
		grammar, ok := table[ctx]
		return ok, ok && (inherit || matches(grammar, d.value))
	}
	if s, ok := sides[n]; ok {
		grammar, ok := properties[s.longhand][ctx]
		good := len(parts) >= 1 && len(parts) <= s.max
		for _, p := range parts {
			good = good && matches(grammar, p)
		}
		return ok, ok && (inherit || good)
	}
	if ctx == onElement && mixes[n] != "" {
		return true, inherit || matchMix(strings.Fields(mixes[n]), parts)
	}
	if ctx == onElement && strings.HasPrefix(n, "page-break-") {
		grammar := properties[strings.TrimPrefix(n, "page-")][ctx] + " | always | avoid"
		return true, inherit || matches(grammar, d.value)
	}
	if n == "font" && properties["font-size"][ctx] != "" {
		return true, inherit || matchFont(d.value)
	}
	return false, false
}

func spaced(t []token) [][]token {
	var out [][]token
	start := 0
	for i := 0; i <= len(t); {
		if i == len(t) || t[i].kind == tSpace {
			if i > start {
				out = append(out, t[start:i])
			}
			i++
			start = i
		} else {
			i = blockEnd(t, i)
		}
	}
	return out
}

func matchMix(longhands []string, parts [][]token) bool {
	used := map[string]bool{}
next:
	for _, p := range parts {
		for _, l := range longhands {
			if !used[l] && matches(properties[l][onElement], p) {
				used[l] = true
				continue next
			}
		}
		return false
	}
	return len(parts) > 0
}

func matchFont(t []token) bool {
	parts := spaced(t)
	for i, p := range parts {
		if len(p) == 1 && (p[0].word("normal") || p[0].word("italic") || p[0].word("bold") || matches("<hundreds>", p)) {
			continue
		}
		var rest []token
		for _, q := range parts[i:] {
			rest = append(append(rest, q...), token{kind: tSpace})
		}
		size := split(rest, "/")
		if len(size) == 2 { // size / line-height family
			more := spaced(size[1])
			if len(more) < 2 || !matches(properties["line-height"][onElement], more[0]) {
				return false
			}
			return matches(properties["font-size"][onElement], size[0]) && matches("<families>", trim(size[1][len(more[0]):]))
		}
		return matches(properties["font-size"][onElement], p) && matches("<families>", trim(rest[len(p):]))
	}
	return false
}

// matches reads one cell of the table: alternatives with "|" between them.
func matches(grammar string, t []token) bool {
	for _, alt := range strings.Split(grammar, " | ") {
		if rest, twice := strings.CutSuffix(alt, "{1,2}"); twice {
			p := spaced(t)
			if len(p) == 1 && matches(rest, p[0]) || len(p) == 2 && matches(rest, p[0]) && matches(rest, p[1]) {
				return true
			}
		} else if !strings.HasPrefix(alt, "<") {
			if len(t) == 1 && t[0].word(alt) {
				return true
			}
		} else if matchType(strings.Trim(alt, "<>"), t) {
			return true
		}
	}
	return false
}

const (
	units         = "px pt pc mm cm in q em rem"
	counterStyles = "decimal | hebrew | lower-roman | upper-roman | lower-alpha | upper-alpha | lower-latin | upper-latin"
)

var (
	hexColor     = regexp.MustCompile(`^([0-9a-fA-F]{3,4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
	unicodeRange = regexp.MustCompile(`(?i)^u\+[0-9a-f?]{1,6}(-[0-9a-f]{1,6})?$`)
	dataURL      = regexp.MustCompile(`(?i)^data:`)
)

func matchType(name string, t []token) bool {
	name, limits, _ := strings.Cut(name, " ")
	if len(t) == 0 {
		return false
	}
	one := t[0]
	if len(t) > 1 {
		one = token{kind: tBad}
	}
	number := one.kind == tNumber && !(strings.HasPrefix(limits, "[0") && one.num < 0) && !(strings.HasPrefix(limits, "[1") && one.num < 1)
	switch name {
	case "length":
		return number && (inList(units, one.unit) || one.unit == "" && one.num == 0)
	case "percentage":
		return number && one.unit == "%"
	case "positive-percentage":
		return number && one.unit == "%" && one.num > 0
	case "number":
		return number && one.unit == ""
	case "integer":
		return number && one.unit == "" && !strings.ContainsAny(one.text, ".eE")
	case "hundreds":
		return number && one.unit == "" && inList("100 200 300 400 500 600 700 800 900", one.text)
	case "color":
		return one.kind == tHash && hexColor.MatchString(one.text) ||
			one.kind == tIdent && inList(colorNames, strings.ToLower(one.text)) ||
			t[0].fn("rgb hsl") && blockEnd(t, 0) == len(t)
	case "families":
		for _, f := range split(t, ",") {
			if len(f) == 0 {
				return false
			}
			for _, x := range f {
				if x.kind != tIdent && x.kind != tSpace && !(x.kind == tString && len(f) == 1) {
					return false
				}
			}
		}
		return true
	case "decoration", "decoration-line":
		if one.word("none") {
			return true
		}
		p := spaced(t)
		return len(p) <= 2 && matchMixOf(p, "underline", "line-through")
	case "line-style":
		return matches("solid | double | dotted | dashed | none | hidden", t)
	case "counter-style":
		return matches(counterStyles, t)
	case "min-of-both":
		a := arguments(t, "min")
		return len(a) == 2 && matches("<length>", a[0]) && matches("<percentage>", a[1])
	case "share-and-length":
		a := arguments(t, "calc")
		if len(a) != 1 {
			return false
		}
		p := spaced(a[0])
		return len(p) == 3 && matches("<percentage>", p[0]) && (p[1][0].is("+") || p[1][0].is("-")) && matches("<length>", p[2])
	case "text-field":
		return pageReference(t)
	case "page-size":
		p := spaced(t)
		if matches("<length [0,∞]>{1,2}", t) {
			return true
		}
		names, turns := "A3 | A4 | A5 | A6 | B5 | letter", "portrait | landscape"
		return len(p) == 1 && matches(names, p[0]) ||
			len(p) == 2 && (matches(names, p[0]) && matches(turns, p[1]) || matches(turns, p[0]) && matches(names, p[1]))
	case "margin-content":
		for i := 0; i < len(t); {
			end := blockEnd(t, i)
			if a := arguments(t[i:end], "counter"); t[i].kind != tString && t[i].kind != tSpace &&
				!(len(a) > 0 && len(a) <= 2 && matches("page | pages", a[0]) && (len(a) == 1 || matches(counterStyles, a[1]))) {
				return false
			}
			i = end
		}
		return true
	case "embedded-font":
		parts := spaced(t)
		if len(parts) == 0 || len(parts) > 2 || len(parts) == 2 && len(arguments(parts[1], "format")) != 1 {
			return false
		}
		u, ok := urlOf(parts[0])
		return ok && dataURL.MatchString(u)
	case "unicode-ranges":
		for _, r := range split(t, ",") {
			s := ""
			for _, x := range r {
				s += x.text + x.unit
			}
			if !unicodeRange.MatchString(s) {
				return false
			}
		}
		return true
	}
	return false
}

func matchMixOf(parts [][]token, words ...string) bool {
	seen := map[string]bool{}
	for _, p := range parts {
		w := strings.ToLower(p[0].text)
		if len(p) != 1 || p[0].kind != tIdent || seen[w] || !inList(strings.Join(words, " "), w) {
			return false
		}
		seen[w] = true
	}
	return len(parts) > 0
}

// arguments gives what is between the commas of t, when t is one call of fn.
func arguments(t []token, fn string) [][]token {
	if len(t) < 3 || !t[0].fn(fn) || blockEnd(t, 0) != len(t) || !t[len(t)-1].is(")") {
		return nil
	}
	return split(t[1:len(t)-1], ",")
}

func pageReference(t []token) bool {
	a := arguments(t, "target-counter")
	if len(a) < 2 || len(a) > 3 || !matches("page", a[1]) || len(a) == 3 && !matches(counterStyles, a[2]) {
		return false
	}
	in := arguments(a[0], "attr")
	if len(in) != 1 {
		return false
	}
	p := spaced(in[0])
	return len(p) == 2 && matches("href", p[0]) && matches("url", p[1])
}

func urlOf(t []token) (string, bool) {
	if len(t) == 1 && t[0].kind == tURL {
		return t[0].text, true
	}
	a := arguments(t, "url")
	if len(a) == 1 && len(a[0]) == 1 && a[0][0].kind == tString {
		return a[0][0].text, true
	}
	return "", false
}

const colorNames = `transparent currentcolor aliceblue antiquewhite aqua aquamarine azure beige bisque black blanchedalmond blue
blueviolet brown burlywood cadetblue chartreuse chocolate coral cornflowerblue cornsilk crimson cyan darkblue darkcyan
darkgoldenrod darkgray darkgreen darkgrey darkkhaki darkmagenta darkolivegreen darkorange darkorchid darkred darksalmon
darkseagreen darkslateblue darkslategray darkslategrey darkturquoise darkviolet deeppink deepskyblue dimgray dimgrey
dodgerblue firebrick floralwhite forestgreen fuchsia gainsboro ghostwhite gold goldenrod gray green greenyellow grey
honeydew hotpink indianred indigo ivory khaki lavender lavenderblush lawngreen lemonchiffon lightblue lightcoral lightcyan
lightgoldenrodyellow lightgray lightgreen lightgrey lightpink lightsalmon lightseagreen lightskyblue lightslategray
lightslategrey lightsteelblue lightyellow lime limegreen linen magenta maroon mediumaquamarine mediumblue mediumorchid
mediumpurple mediumseagreen mediumslateblue mediumspringgreen mediumturquoise mediumvioletred midnightblue mintcream
mistyrose moccasin navajowhite navy oldlace olive olivedrab orange orangered orchid palegoldenrod palegreen paleturquoise
palevioletred papayawhip peachpuff peru pink plum powderblue purple rebeccapurple red rosybrown royalblue saddlebrown
salmon sandybrown seagreen seashell sienna silver skyblue slateblue slategray slategrey snow springgreen steelblue tan
teal thistle tomato turquoise violet wheat white whitesmoke yellow yellowgreen`

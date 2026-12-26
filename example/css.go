package main

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// A small reading of CSS Syntax 3 and Selectors 4: as much as the core allows.
// What is outside it comes out as "unknown" and is reported by the checks.

type kind int

const (
	tIdent kind = iota
	tFunc
	tAt
	tHash
	tString
	tURL
	tNumber // unit "" is a number, "%" a percentage, and else a dimension
	tSpace
	tDelim // also the brackets, the colon, the comma and the semicolon
	tBad
)

type token struct {
	kind kind
	text string // the name, the string, the sign, or the number as written
	unit string
	num  float64
}

func (t token) is(sign string) bool { return t.kind == tDelim && t.text == sign }
func (t token) word(w string) bool  { return t.kind == tIdent && strings.EqualFold(t.text, w) }
func (t token) fn(names string) bool {
	return t.kind == tFunc && inList(names, strings.ToLower(t.text))
}

func inList(list, word string) bool {
	for _, w := range strings.Fields(list) {
		if w == word {
			return true
		}
	}
	return false
}

func isNameRune(r rune) bool {
	return r == '-' || r == '_' || r >= 0x80 || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }
func isSpace(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f' }

type scanner struct {
	s string
	i int
}

func (z *scanner) peek(n int) byte {
	if z.i+n < len(z.s) {
		return z.s[z.i+n]
	}
	return 0
}

func (z *scanner) escape() string { // z.i is after the backslash
	start := z.i
	for z.i < len(z.s) && z.i-start < 6 && strings.IndexByte("0123456789abcdefABCDEF", z.s[z.i]) >= 0 {
		z.i++
	}
	if z.i == start {
		r, n := utf8.DecodeRuneInString(z.s[z.i:])
		z.i += n
		return string(r)
	}
	code, _ := strconv.ParseInt(z.s[start:z.i], 16, 32)
	if isSpace(z.peek(0)) {
		z.i++
	}
	if code == 0 || !utf8.ValidRune(rune(code)) {
		code = 0xFFFD
	}
	return string(rune(code))
}

func (z *scanner) name() string {
	var b strings.Builder
	for z.i < len(z.s) {
		r, n := utf8.DecodeRuneInString(z.s[z.i:])
		if r == '\\' && z.peek(1) != '\n' {
			z.i++
			b.WriteString(z.escape())
		} else if isNameRune(r) {
			b.WriteRune(r)
			z.i += n
		} else {
			break
		}
	}
	return b.String()
}

func (z *scanner) startsName() bool {
	rest := z.s[z.i:]
	if strings.HasPrefix(rest, "--") {
		return true
	}
	rest = strings.TrimPrefix(rest, "-")
	r, _ := utf8.DecodeRuneInString(rest)
	return r == '\\' || rest != "" && isNameRune(r) && r != '-' && !(r >= '0' && r <= '9')
}

func (z *scanner) quoted(q byte) token {
	var b strings.Builder
	for z.i++; z.i < len(z.s); {
		c := z.s[z.i]
		switch {
		case c == q:
			z.i++
			return token{kind: tString, text: b.String()}
		case c == '\n':
			return token{kind: tBad}
		case c == '\\' && z.peek(1) == '\n':
			z.i += 2
		case c == '\\':
			z.i++
			b.WriteString(z.escape())
		default:
			b.WriteByte(c)
			z.i++
		}
	}
	return token{kind: tString, text: b.String()}
}

func (z *scanner) number() token {
	start := z.i
	digits := func() {
		for isDigit(z.peek(0)) {
			z.i++
		}
	}
	if c := z.peek(0); c == '+' || c == '-' {
		z.i++
	}
	digits()
	if z.peek(0) == '.' && isDigit(z.peek(1)) {
		z.i++
		digits()
	}
	if e := z.peek(0); (e == 'e' || e == 'E') && (isDigit(z.peek(1)) || (z.peek(1) == '-' || z.peek(1) == '+') && isDigit(z.peek(2))) {
		z.i += 2
		digits()
	}
	t := token{kind: tNumber, text: z.s[start:z.i]}
	t.num, _ = strconv.ParseFloat(t.text, 64)
	if z.peek(0) == '%' {
		z.i++
		t.unit = "%"
	} else if z.startsName() {
		t.unit = strings.ToLower(z.name())
	}
	return t
}

func tokenize(s string) []token {
	s = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\f", "\n").Replace(s)
	z := &scanner{s: s}
	var out []token
	for z.i < len(s) {
		c := s[z.i]
		next := z.peek(1)
		signed := c == '+' || c == '-'
		switch {
		case strings.HasPrefix(s[z.i:], "/*"):
			if end := strings.Index(s[z.i+2:], "*/"); end >= 0 {
				z.i += end + 4
			} else {
				z.i = len(s)
			}
		case strings.HasPrefix(s[z.i:], "<!--"):
			z.i += 4
		case strings.HasPrefix(s[z.i:], "-->"):
			z.i += 3
		case isSpace(c):
			for isSpace(z.peek(0)) {
				z.i++
			}
			out = append(out, token{kind: tSpace, text: " "})
		case c == '"' || c == '\'':
			out = append(out, z.quoted(c))
		case isDigit(c), c == '.' && isDigit(next),
			signed && (isDigit(next) || next == '.' && isDigit(z.peek(2))):
			out = append(out, z.number())
		case c == '#':
			z.i++
			if n := z.name(); n != "" {
				out = append(out, token{kind: tHash, text: n})
			} else {
				out = append(out, token{kind: tDelim, text: "#"})
			}
		case c == '@':
			z.i++
			if z.startsName() {
				out = append(out, token{kind: tAt, text: strings.ToLower(z.name())})
			} else {
				out = append(out, token{kind: tDelim, text: "@"})
			}
		case z.startsName():
			n := z.name()
			if z.peek(0) != '(' {
				out = append(out, token{kind: tIdent, text: n})
				continue
			}
			z.i++
			if strings.EqualFold(n, "url") {
				if q := strings.TrimLeft(s[z.i:], " \t\n"); q == "" || q[0] != '"' && q[0] != '\'' {
					end := strings.IndexByte(s[z.i:], ')')
					if end < 0 {
						end = len(s) - z.i
					}
					out = append(out, token{kind: tURL, text: strings.TrimSpace(s[z.i : z.i+end])})
					z.i = min(z.i+end+1, len(s))
					continue
				}
			}
			out = append(out, token{kind: tFunc, text: n})
		default:
			_, n := utf8.DecodeRuneInString(s[z.i:])
			out = append(out, token{kind: tDelim, text: s[z.i : z.i+n]})
			z.i += n
		}
	}
	return out
}

// blockEnd returns the index just after the block or function that opens at i.
func blockEnd(t []token, i int) int {
	var open []string
	for ; i < len(t); i++ {
		switch {
		case t[i].kind == tFunc || t[i].is("("):
			open = append(open, ")")
		case t[i].is("["):
			open = append(open, "]")
		case t[i].is("{"):
			open = append(open, "}")
		case len(open) > 0 && t[i].is(open[len(open)-1]):
			open = open[:len(open)-1]
		}
		if len(open) == 0 {
			return i + 1
		}
	}
	return i
}

func split(t []token, sign string) [][]token {
	var out [][]token
	start := 0
	for i := 0; i < len(t); {
		if t[i].is(sign) {
			out = append(out, trim(t[start:i]))
			i++
			start = i
		} else {
			i = blockEnd(t, i)
		}
	}
	return append(out, trim(t[start:]))
}

func trim(t []token) []token {
	for len(t) > 0 && t[0].kind == tSpace {
		t = t[1:]
	}
	for len(t) > 0 && t[len(t)-1].kind == tSpace {
		t = t[:len(t)-1]
	}
	return t
}

type decl struct {
	name      string
	value     []token
	important bool
}

// rule is a style rule (at == "") or an at-rule. A rule with no block has body == nil.
type rule struct {
	at      string
	prelude []token
	body    []token
}

func parseRules(t []token) []rule {
	var out []rule
	for {
		if t = trim(t); len(t) == 0 {
			return out
		}
		var r rule
		if t[0].kind == tAt {
			r.at = t[0].text
			t = t[1:]
		}
		i := 0
		for i < len(t) && !t[i].is("{") && !(r.at != "" && t[i].is(";")) {
			i = blockEnd(t, i)
		}
		r.prelude = trim(t[:i])
		if i < len(t) && t[i].is("{") {
			end := blockEnd(t, i)
			inner := t[i+1 : end]
			if n := len(inner); n > 0 && inner[n-1].is("}") {
				inner = inner[:n-1]
			}
			r.body = append([]token{}, inner...)
			t = t[end:]
		} else {
			t = t[min(i+1, len(t)):]
		}
		out = append(out, r)
	}
}

// parseDecls reads what is in a block: declarations, and rules inside it.
func parseDecls(t []token) (decls []decl, rules []rule, bad int) {
	for {
		for len(t) > 0 && (t[0].kind == tSpace || t[0].is(";")) {
			t = t[1:]
		}
		if len(t) == 0 {
			return
		}
		i, block := 0, false
		custom := t[0].kind == tIdent && strings.HasPrefix(t[0].text, "--")
		for i < len(t) && !t[i].is(";") && !block {
			block = t[i].is("{") && !custom
			i = blockEnd(t, i)
		}
		item := t[:i]
		t = t[i:]
		if block || item[0].kind == tAt {
			rules = append(rules, parseRules(item)...)
			continue
		}
		d := decl{}
		if item[0].kind == tIdent {
			d.name = item[0].text
			if !custom {
				d.name = strings.ToLower(d.name)
			}
		}
		rest := trim(item[1:])
		if d.name == "" || len(rest) == 0 || !rest[0].is(":") {
			bad++
			continue
		}
		d.value = trim(rest[1:])
		if n := len(d.value); n > 1 && d.value[n-1].word("important") {
			if v := trim(d.value[:n-1]); len(v) > 0 && v[len(v)-1].is("!") {
				d.value, d.important = trim(v[:len(v)-1]), true
			}
		}
		decls = append(decls, d)
	}
}

// Selectors. A complex selector is a list of compounds, each with the
// combinator that stands before it.

type simple struct {
	kind  byte // 't' type, '*', '.', '#', '[', 'n' nth-child, 'l' last-child, '!' not
	name  string
	op    string
	value string
	a, b  int
	not   *simple
}

type compound struct {
	before string
	parts  []simple
}

type selector []compound

// parseSelector says false for a selector that is not of the core.
func parseSelector(t []token) (selector, bool) {
	var out selector
	comb := ""
	for t = trim(t); len(t) > 0; {
		c := compound{before: comb}
		for len(t) > 0 {
			s, n := parseSimple(t)
			if n == 0 {
				break
			}
			if (s.kind == 't' || s.kind == '*') && len(c.parts) > 0 {
				return nil, false
			}
			c.parts = append(c.parts, s)
			t = t[n:]
		}
		if len(c.parts) == 0 {
			return nil, false
		}
		out = append(out, c)
		if len(t) == 0 {
			return out, true
		}
		comb = " "
		spaced := t[0].kind == tSpace
		t = trim(t)
		if t[0].is(">") || t[0].is("+") || t[0].is("~") {
			comb = t[0].text
			t = trim(t[1:])
		} else if !spaced {
			return nil, false
		}
		if len(t) == 0 {
			return nil, false
		}
	}
	return out, len(out) > 0
}

func parseSimple(t []token) (simple, int) {
	none := simple{}
	switch {
	case t[0].kind == tIdent:
		return simple{kind: 't', name: strings.ToLower(t[0].text)}, 1
	case t[0].is("*"):
		return simple{kind: '*'}, 1
	case t[0].kind == tHash:
		return simple{kind: '#', value: t[0].text}, 1
	case t[0].is(".") && len(t) > 1 && t[1].kind == tIdent:
		return simple{kind: '.', value: t[1].text}, 2
	case t[0].is("["):
		return parseAttr(t)
	case !t[0].is(":") || len(t) < 2:
		return none, 0
	case t[1].word("first-child"):
		return simple{kind: 'n', b: 1}, 2
	case t[1].word("last-child"):
		return simple{kind: 'l'}, 2
	}
	end := blockEnd(t, 1)
	if t[1].kind != tFunc || !t[end-1].is(")") {
		return none, 0
	}
	arg := trim(t[2 : end-1])
	if t[1].fn("nth-child") {
		if a, b, ok := parseNth(arg); ok {
			return simple{kind: 'n', a: a, b: b}, end
		}
	}
	if t[1].fn("not") && len(arg) > 0 {
		if s, n := parseSimple(arg); n == len(arg) && s.kind != '!' {
			return simple{kind: '!', not: &s}, end
		}
	}
	return none, 0
}

func parseAttr(t []token) (simple, int) {
	end := blockEnd(t, 0)
	if !t[end-1].is("]") {
		return simple{}, 0
	}
	in := trim(t[1 : end-1])
	if len(in) == 0 || in[0].kind != tIdent {
		return simple{}, 0
	}
	s := simple{kind: '[', name: strings.ToLower(in[0].text)}
	if in = trim(in[1:]); len(in) == 0 {
		return s, end
	}
	for len(in) > 0 && in[0].kind == tDelim {
		s.op += in[0].text
		in = in[1:]
	}
	in = trim(in)
	if !inList("= *= ^= $= ~= |=", s.op) || len(in) != 1 || in[0].kind != tIdent && in[0].kind != tString {
		return simple{}, 0
	}
	s.value = in[0].text
	return s, end
}

func parseNth(t []token) (a, b int, ok bool) {
	var sb strings.Builder
	for _, x := range t {
		if x.kind != tSpace {
			sb.WriteString(strings.ToLower(x.text + x.unit))
		}
	}
	s := sb.String()
	switch s {
	case "odd":
		return 2, 1, true
	case "even":
		return 2, 0, true
	}
	left, right, hasN := strings.Cut(s, "n")
	if !hasN {
		b, err := strconv.Atoi(s)
		return 0, b, err == nil
	}
	if left == "" || left == "+" || left == "-" {
		left += "1"
	}
	a, err := strconv.Atoi(left)
	if err == nil && right != "" {
		b, err = strconv.Atoi(right)
	}
	return a, b, err == nil
}

type specificity [3]int

func (s selector) weight() (w specificity) {
	for _, c := range s {
		for _, p := range c.parts {
			if p.kind == '!' {
				p = *p.not
			}
			switch p.kind {
			case '#':
				w[0]++
			case 't':
				w[2]++
			case '*':
			default:
				w[1]++
			}
		}
	}
	return
}

func (s selector) matches(n *html.Node) bool {
	last := s[len(s)-1]
	for _, p := range last.parts {
		if !p.matches(n) {
			return false
		}
	}
	rest := s[:len(s)-1]
	if len(rest) == 0 {
		return true
	}
	step := parentElement
	if last.before == "+" || last.before == "~" {
		step = previousElement
	}
	once := last.before == "+" || last.before == ">"
	for m := step(n); m != nil; m = step(m) {
		if rest.matches(m) {
			return true
		}
		if once {
			return false
		}
	}
	return false
}

func (p simple) matches(n *html.Node) bool {
	switch p.kind {
	case '*':
		return true
	case 't':
		return strings.EqualFold(n.Data, p.name)
	case '!':
		return !p.not.matches(n)
	case '#':
		return attr(n, "id") == p.value
	case '.':
		return containsWord(attr(n, "class"), p.value)
	case 'l':
		for m := n.NextSibling; m != nil; m = m.NextSibling {
			if m.Type == html.ElementNode {
				return false
			}
		}
		return true
	case 'n':
		place := 1
		for m := previousElement(n); m != nil; m = previousElement(m) {
			place++
		}
		d := place - p.b
		if p.a == 0 {
			return d == 0
		}
		return d%p.a == 0 && d/p.a >= 0
	}
	v, ok := attrOK(n, p.name)
	want := p.value
	if inList("dir lang charset align type media", p.name) { // HTML compares these with no regard to case
		v, want = strings.ToLower(v), strings.ToLower(want)
	}
	switch p.op {
	case "":
		return ok
	case "=":
		return ok && v == want
	case "~=":
		return containsWord(v, want)
	case "|=":
		return ok && (v == want || strings.HasPrefix(v, want+"-"))
	}
	if want == "" {
		return false
	}
	switch p.op {
	case "*=":
		return strings.Contains(v, want)
	case "^=":
		return strings.HasPrefix(v, want)
	}
	return strings.HasSuffix(v, want)
}

func containsWord(list, word string) bool {
	for _, w := range strings.FieldsFunc(list, func(r rune) bool { return r < 0x80 && isSpace(byte(r)) }) {
		if w == word {
			return true
		}
	}
	return false
}

func parentElement(n *html.Node) *html.Node {
	if p := n.Parent; p != nil && p.Type == html.ElementNode {
		return p
	}
	return nil
}

func previousElement(n *html.Node) *html.Node {
	for n = n.PrevSibling; n != nil && n.Type != html.ElementNode; n = n.PrevSibling {
	}
	return n
}

// The first of two attributes of one name counts, as in HTML. The parser keeps both.
func attrOK(n *html.Node, name string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == name && a.Namespace == "" {
			return a.Val, true
		}
	}
	return "", false
}

func attr(n *html.Node, name string) string {
	v, _ := attrOK(n, name)
	return v
}

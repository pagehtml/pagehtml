package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/net/html"
)

const maxFile = 256 << 20 // bytes

// doc is a parsed file with its styles, and what was found wrong in it.
type doc struct {
	root, head, body *html.Node
	edition          string // digits, or "" when it is not known
	part             *html.Node
	rules            []styleRule
	ids              map[string]*html.Node
	blockNames       map[*html.Node]string // only those that count
	matched          map[*html.Node][]found
	seen             map[string]bool
	log              io.Writer
	reported         bool
}

type styleRule struct {
	selectors []selector
	decls     []decl
}

func (d *doc) report(rule, format string, args ...any) {
	line := rule + ": " + fmt.Sprintf(format, args...)
	d.reported = true
	if !d.seen[line] {
		d.seen[line] = true
		fmt.Fprintln(d.log, line)
	}
}

func readFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err == nil && len(b) > maxFile {
		err = fmt.Errorf("secure-limits: the file is larger than %d bytes", maxFile)
	}
	return b, err
}

func load(b []byte, log io.Writer) (*doc, error) {
	d := &doc{log: log, seen: map[string]bool{}, matched: map[*html.Node][]found{}}
	src := d.checkSource(d.decode(b))
	// Scripts are never run, so the text of a noscript is ordinary content.
	root, err := html.ParseWithOptions(strings.NewReader(src), html.ParseOptionEnableScripting(false))
	if err != nil {
		return nil, err
	}
	d.root = root
	for _, n := range elements(root) {
		switch {
		case n.Data == "head" && d.head == nil:
			d.head = n
		case n.Data == "body" && d.body == nil:
			d.body = n
		}
	}
	d.findEdition()
	d.findRendererPart()
	d.findNames()
	d.readStyles()
	d.checkTree()
	return d, nil
}

func (d *doc) decode(b []byte) string {
	var order binary.ByteOrder
	if strings.HasPrefix(string(b), "\xFF\xFE") {
		order = binary.LittleEndian
	} else if strings.HasPrefix(string(b), "\xFE\xFF") {
		order = binary.BigEndian
	}
	if order != nil {
		d.report("file-encoding", "the file is in UTF-16")
		var u []uint16
		for b = b[2:]; len(b) >= 2; b = b[2:] {
			u = append(u, order.Uint16(b))
		}
		return string(utf16.Decode(u))
	}
	if !utf8.Valid(b) {
		d.report("file-encoding", "the file has bytes that are not UTF-8")
	}
	return strings.TrimPrefix(strings.ToValidUTF8(string(b), "\uFFFD"), "\uFEFF")
}

// elements lists the elements under n in the order of the file. What is inside
// a template is not part of the document.
func elements(n *html.Node) []*html.Node {
	var out []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			out = append(out, c)
			if c.Data != "template" {
				out = append(out, elements(c)...)
			}
		}
	}
	return out
}

var editionNumber = regexp.MustCompile(`^[1-9][0-9]*$`)

func (d *doc) findEdition() {
	var numbers []string
	good := true
	for _, n := range elements(d.root) {
		if n.Data != "meta" || !strings.EqualFold(attr(n, "name"), "pagehtml") {
			continue
		}
		if !within(n, d.head) {
			d.report("edition-all", "a declaration of the edition outside the head")
			continue
		}
		v := attr(n, "content")
		numbers = append(numbers, v)
		if !editionNumber.MatchString(v) || v != numbers[0] {
			good = false
		}
	}
	switch {
	case len(numbers) == 0:
		d.report("edition-all", "no edition is declared: for reading only")
	case !good:
		d.report("edition-all", "the edition is unknown, the head says %q: for reading only", numbers)
	default:
		d.edition = numbers[0]
		if len(numbers) > 1 {
			d.report("edition-all", "the edition is declared %d times", len(numbers))
		}
		if d.edition != "1" {
			d.report("edition-all", "edition %s is newer than this reader, which knows 1", d.edition)
		}
	}
}

func within(n, top *html.Node) bool {
	for ; n != nil; n = n.Parent {
		if n == top {
			return true
		}
	}
	return false
}

const rendererAttr = "data-pagehtml-renderer"

func isBlankText(n *html.Node) bool {
	return n.Type == html.CommentNode || n.Type == html.TextNode && strings.Trim(n.Data, " \t\n\r\f") == ""
}

// findRendererPart sets d.part only when the part is whole. Any other element
// that says it is a renderer part is read as content.
func (d *doc) findRendererPart() {
	var parts []*html.Node
	for _, n := range elements(d.root) {
		if _, ok := attrOK(n, rendererAttr); ok {
			parts = append(parts, n)
		}
	}
	if len(parts) == 0 {
		return
	}
	p := parts[0]
	fault := ""
	_, hidden := attrOK(p, "hidden")
	switch {
	case len(parts) > 1:
		fault = "there is more than one"
	case p.Data != "div" || !hidden:
		fault = "it is not a div with hidden"
	case p.Parent != d.body:
		fault = "it is not a child of body"
	}
	scripts := 0
	for c := p.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "script" {
			scripts++
		} else if !isBlankText(c) {
			fault = "it holds something besides scripts"
		}
	}
	for c := p.NextSibling; c != nil && fault == ""; c = c.NextSibling {
		if !isBlankText(c) {
			fault = "content follows it"
		}
	}
	switch {
	case fault != "":
		d.report("renderer-damaged", "the renderer part is damaged: %s", fault)
	case scripts == 0:
		d.report("renderer-element", "the renderer part has no script")
	default:
		d.part = p
	}
}

var blockName = regexp.MustCompile(`^[0-7][0-9a-fA-F]{7}$`)

func (d *doc) findNames() {
	d.ids = map[string]*html.Node{}
	d.blockNames = map[*html.Node]string{}
	taken := map[string]bool{}
	for _, n := range elements(d.root) {
		if id, ok := attrOK(n, "id"); ok {
			if id == "" || strings.ContainsAny(id, " \t\n\r\f") {
				d.report("attr-id", "the id %q is empty or has white space", id)
			}
			if d.ids[id] != nil {
				d.report("attr-id", "the id %q is there twice", id)
			} else if id != "" {
				d.ids[id] = n
			}
		}
		v, ok := attrOK(n, "data-pagehtml-block")
		if !ok || !attributeOn("data-pagehtml-block", n.Data) {
			continue
		}
		key := strings.ToLower(v)
		switch {
		case !blockName.MatchString(v) || key == "00000000":
			d.report("block-id-value", "%q is not a name of a paragraph", v)
		case taken[key]:
			d.report("block-id-twice", "%q is there twice", v)
		default:
			taken[key] = true
			d.blockNames[n] = v
		}
	}
}

func (d *doc) readStyles() {
	for _, n := range elements(d.root) {
		if n.Data != "style" {
			continue
		}
		if n.Parent != d.head {
			d.report("file-style", "a style element outside the head")
		}
		for _, r := range parseRules(tokenize(textOf(n))) {
			switch r.at {
			case "":
				d.readRule(r)
			case "page":
				d.checkPage(r)
			case "font-face":
				d.checkDecls(r.body, inFace)
			default:
				d.report("list-unknown", "the at-rule @%s", r.at)
			}
		}
	}
}

func (d *doc) readRule(r rule) {
	if r.body == nil {
		d.report("css-selectors", "a rule with no block")
		return
	}
	s := styleRule{decls: d.checkDecls(r.body, onElement)}
	for _, part := range split(r.prelude, ",") {
		if sel, ok := parseSelector(part); ok {
			s.selectors = append(s.selectors, sel)
		} else {
			d.report("list-unknown", "the selector %q", source(part))
		}
	}
	d.rules = append(d.rules, s)
}

func source(t []token) string {
	s := ""
	for _, x := range t {
		switch x.kind {
		case tFunc:
			s += x.text + "("
		case tHash:
			s += "#" + x.text
		case tString:
			s += "'" + x.text + "'"
		default:
			s += x.text + x.unit
		}
	}
	if len(s) > 80 {
		s = s[:80] + "…"
	}
	return s
}

// checkDecls gives the declarations that the reader knows. The others are
// reported and dropped, as CSS drops what it cannot read.
func (d *doc) checkDecls(body []token, ctx string) []decl {
	decls, inner, bad := parseDecls(body)
	if bad > 0 {
		d.report("list-unknown", "something in a style that is not a declaration")
	}
	if ctx != onPage {
		for _, r := range inner {
			d.report("list-unknown", "a rule inside a rule: %s %s", r.at, source(r.prelude))
		}
	}
	var good []decl
	for _, x := range decls {
		switch name, value := judge(x, ctx); {
		case !name:
			d.report("list-unknown", "the property %s in %s", x.name, ctx)
		case !value:
			d.report("css-values", "the value %q of %s", source(x.value), x.name)
			if x.name == "display" && len(x.value) > 0 { // css-cascade: any value but none shows the text
				good = append(good, x)
			}
		default:
			good = append(good, x)
		}
	}
	return good
}

// The cascade.

type found struct {
	decl
	inline bool
	weight specificity
}

func (f found) beats(g found) bool { // f comes later in the file than g
	if f.important != g.important {
		return f.important
	}
	if f.inline != g.inline {
		return f.inline
	}
	for i := range f.weight {
		if f.weight[i] != g.weight[i] {
			return f.weight[i] > g.weight[i]
		}
	}
	return true
}

func (d *doc) found(n *html.Node) []found {
	if f, ok := d.matched[n]; ok {
		return f
	}
	var out []found
	for _, r := range d.rules {
		best, any := specificity{}, false
		for _, s := range r.selectors {
			if s.matches(n) {
				if w := s.weight(); !any || (found{weight: w}).beats(found{weight: best}) {
					best = w
				}
				any = true
			}
		}
		if any {
			for _, x := range r.decls {
				out = append(out, found{decl: x, weight: best})
			}
		}
	}
	if s, ok := attrOK(n, "style"); ok {
		for _, x := range d.checkDecls(tokenize(s), onElement) {
			out = append(out, found{decl: x, inline: true})
		}
	}
	d.matched[n] = out
	return out
}

// winner gives the declaration that decides, among those of the names listed.
func (d *doc) winner(n *html.Node, names string) *found {
	var best *found
	for _, f := range d.found(n) {
		if inList(names, f.name) && (best == nil || f.beats(*best)) {
			best = &f
		}
	}
	return best
}

// The part of the first style sheet of HTML that says what is a block.
var htmlDisplay = func() map[string]string {
	out := map[string]string{
		"li": "list-item", "summary": "block", "table": "table", "tr": "table-row", "td": "table-cell", "th": "table-cell",
		"thead": "table-header-group", "tbody": "table-row-group", "tfoot": "table-footer-group",
		"col": "table-column", "colgroup": "table-column-group", "caption": "block",
	}
	for _, n := range strings.Fields(`html body address blockquote center dialog div figure figcaption footer form header hr
		legend listing main p plaintext pre search xmp article aside h1 h2 h3 h4 h5 h6 hgroup nav section dir dd dl dt menu
		ol ul details fieldset option optgroup frameset frame`) {
		out[n] = "block"
	}
	for _, n := range strings.Fields("area base basefont datalist head link meta noembed noframes param rp style script template title") {
		out[n] = "none"
	}
	return out
}()

func (d *doc) display(n *html.Node) string {
	if w := d.winner(n, "display"); w != nil {
		v := strings.ToLower(w.value[0].text)
		if v != "inherit" {
			if !matches(properties["display"][onElement], w.value) { // shown, but how is not known
				return firstShown(n)
			}
			return v
		}
		if p := parentElement(n); p != nil {
			return d.display(p)
		}
	}
	if _, hidden := attrOK(n, "hidden"); hidden {
		return "none"
	}
	return firstDisplay(n)
}

func firstShown(n *html.Node) string {
	if v := firstDisplay(n); v != "none" {
		return v
	}
	return "inline"
}

func firstDisplay(n *html.Node) string {
	if n.Data == "dialog" {
		if _, open := attrOK(n, "open"); !open {
			return "none"
		}
	}
	if v := htmlDisplay[n.Data]; v != "" && n.Namespace == "" {
		return v
	}
	return "inline"
}

func textOf(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	s := ""
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		s += textOf(c)
	}
	return s
}

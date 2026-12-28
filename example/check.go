package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// What the reader reports about the file, besides what stands in its way.

var attributes = func() map[string][2]string { // name → elements, values
	out := map[string][2]string{}
	for _, line := range strings.Split(strings.TrimPrefix(attributeTable, "\n"), "\n") {
		if f := strings.Split(line, "\t"); len(f) == 3 {
			out[f[0]] = [2]string{f[1], f[2]}
		}
	}
	return out
}()

func attributeOn(name, element string) bool {
	on, ok := attributes[name]
	return ok && (on[0] == "any element" || inList(on[0], element))
}

var (
	extensionAttr = regexp.MustCompile(`^data-x-[a-z][a-z0-9]*-[a-z][a-z0-9-]*$`)
	digits        = regexp.MustCompile(`^[0-9]+$`)
	positive      = regexp.MustCompile(`^0*[1-9][0-9]*$`)
	integer       = regexp.MustCompile(`^[+-]?[0-9]+$`)
	pixels        = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)
)

func attributeValue(name, v string) bool {
	switch grammar := attributes[name][1]; grammar {
	case "":
		return true
	case "rtl | ltr":
		return strings.EqualFold(v, "rtl") || strings.EqualFold(v, "ltr")
	case "<link>":
		return !inList("javascript vbscript data", scheme(cleanAddress(v)))
	case "<pixels>":
		return pixels.MatchString(v)
	case "<count>":
		return digits.MatchString(v)
	case "<count [1,∞]>":
		return positive.MatchString(v)
	case "<integer>":
		return integer.MatchString(v)
	}
	return false
}

func (d *doc) checkTree() {
	if html := firstElement(d.root); html == nil || attr(html, "lang") == "" {
		d.report("file-lang", "html has no lang")
	}
	charset, said := false, map[string]bool{}
	for _, n := range elements(d.root) {
		if within(n, d.part) {
			continue
		}
		inHead := n != d.head && within(n, d.head)
		switch {
		case n.Data == "script":
			d.report("file-no-script", "a script in the content")
			continue
		case n.Data == "html" || n.Data == "head" || n.Data == "body":
		case inHead && !inList("meta title style", n.Data), !inHead && !(n.Namespace == "" && inList(bodyElements, n.Data)):
			d.report("list-unknown", "the element %s", n.Data)
		}
		d.checkAttributes(n, inHead)
		if n.Data == "meta" && inHead {
			_, isCharset := attrOK(n, "charset")
			charset = charset || strings.EqualFold(attr(n, "charset"), "utf-8")
			name := attr(n, "name")
			if !isCharset && !strings.EqualFold(name, "pagehtml") {
				if !inList("description keywords pagehtml-subject pagehtml-category", name) || said[name] {
					d.report("file-meta", "a meta named %q", name)
				}
				said[name] = true
			}
		}
		if within(n, d.body) {
			d.checkElement(n)
		}
	}
	if !charset {
		d.report("file-encoding", "the head has no meta with charset utf-8")
	}
}

func firstElement(n *html.Node) *html.Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			return c
		}
	}
	return nil
}

func (d *doc) checkAttributes(n *html.Node, inHead bool) {
	for _, a := range n.Attr {
		switch {
		case a.Key == rendererAttr && n.Data == "div", a.Key == "hidden" && attrHas(n, rendererAttr):
		case extensionAttr.MatchString(a.Key) && within(n, d.body):
		case strings.HasPrefix(a.Key, "on"):
			d.report("file-no-script", "the attribute %s", a.Key)
		case !attributeOn(a.Key, n.Data):
			d.report("list-unknown", "the attribute %s on %s", a.Key, n.Data)
		case a.Key == "role":
			if !(n.Data == "aside" && a.Val == "doc-footnote" || n.Data == "a" && a.Val == "doc-noteref") {
				d.report("attr-role", "the role %q on %s", a.Val, n.Data)
			}
		case a.Key == "href" && !attributeValue(a.Key, a.Val):
			d.report("link-target", "a link to an address that is not allowed")
		case !attributeValue(a.Key, a.Val):
			d.report("list-unknown", "the value %q of %s", a.Val, a.Key)
		}
	}
}

func attrHas(n *html.Node, name string) bool { _, ok := attrOK(n, name); return ok }

func (d *doc) checkElement(n *html.Node) {
	switch n.Data {
	case "li":
		if p := parentElement(n); p.Data != "ol" && p.Data != "ul" {
			d.report("element-li", "an li outside a list")
		}
	case "caption":
		if previousElement(n) != nil {
			d.report("table-caption", "a caption that is not first in its table")
		}
	case "aside":
		if isNote(n) && attr(n, "id") == "" {
			d.report("note-element", "a note with no id")
		}
	}
	d.checkPlaces(n)
	if w := d.winner(n, "content"); w != nil && n.Data == "a" && pageReference(w.value) {
		if d.target(cleanAddress(attr(n, "href"))) == nil {
			d.report("number-reference", "a reference to the page of a place that is not there")
		}
		if strings.TrimSpace(textOf(n)) == "" {
			d.report("number-reference", "a reference to a page with no text")
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode && !isBlankText(c) && d.lineHeight(n) == "" {
			d.report("css-line-height", "text that no line-height reaches")
		}
	}
}

// lineHeight is the value that reaches the text of n, or "" when none does.
func (d *doc) lineHeight(n *html.Node) string {
	for ; n != nil; n = parentElement(n) {
		w := d.winner(n, "line-height font")
		switch {
		case w == nil || w.value[0].word("inherit"):
		case w.name == "line-height":
			return source(w.value)
		default:
			if s := split(w.value, "/"); len(s) == 2 {
				return source(spaced(s[1])[0])
			}
			return ""
		}
	}
	return ""
}

// checkPlaces is css-place, as far as one element shows it.
func (d *doc) checkPlaces(n *html.Node) {
	wrong := func(f found) { d.report("css-place", "%s on %s", f.name, n.Data) }
	for _, f := range d.found(n) {
		cell := inList("td th", n.Data)
		switch name := f.name; {
		case name == "width":
			if !inList("img table col", n.Data) {
				wrong(f)
			}
		case name == "height":
			if !inList("img tr", n.Data) {
				wrong(f)
			}
		case name == "max-width" || name == "max-height":
			if n.Data != "img" {
				wrong(f)
			}
		case inList("table-layout border-spacing border-collapse", name):
			if n.Data != "table" {
				wrong(f)
			}
		case strings.HasPrefix(name, "border"):
			c := d.winner(n, "border-collapse")
			collapsed := n.Data == "table" && c != nil && c.value[0].word("collapse")
			if !collapsed && !cell && n.Data != "img" && (d.display(n) == "inline" || d.holdsBlocks(n)) {
				wrong(f)
			}
		case name == "background-color":
			if !cell && d.display(n) != "inline" && d.holdsBlocks(n) {
				wrong(f)
			}
		case name == "vertical-align":
			row := cell || inList("tr thead tbody tfoot", n.Data)
			middle := matches("top | middle | bottom", f.value)
			if row && !middle && !f.value[0].word("baseline") && !f.value[0].word("inherit") || !row && (middle || d.display(n) != "inline") {
				wrong(f)
			}
		}
	}
}

func (d *doc) holdsBlocks(n *html.Node) bool {
	for _, c := range elements(n) {
		if v := d.display(c); v != "inline" && v != "none" {
			return true
		}
	}
	return false
}

func (d *doc) checkPage(r rule) {
	bare := len(r.prelude) == 0
	for _, s := range split(r.prelude, ",") {
		first, side := 0, 0
		for i := 0; i+1 < len(s); i += 2 {
			switch {
			case s[i].is(":") && s[i+1].word("first"):
				first++
			case s[i].is(":") && (s[i+1].word("left") || s[i+1].word("right")):
				side++
			}
		}
		if (first+side)*2 != len(s) || first > 1 || side > 1 {
			d.report("page-selectors", "@page %s", source(s))
		}
	}
	for _, x := range d.checkDecls(r.body, onPage) {
		if x.name == "size" && !bare {
			d.report("page-selectors", "size in an @page with a selector")
		}
	}
	_, boxes, _ := parseDecls(r.body)
	for _, b := range boxes {
		if !inList("top-left top-center top-right bottom-left bottom-center bottom-right", b.at) {
			d.report("list-unknown", "@%s in @page", b.at)
			continue
		}
		d.checkDecls(b.body, inBox)
	}
}

// dataOf reads a data: URL.
func dataOf(address string) (mime string, b []byte, err error) {
	rest := cleanAddress(address)
	if !dataURL.MatchString(rest) {
		return "", nil, errors.New("it is not inside the file")
	}
	head, body, ok := strings.Cut(rest[len("data:"):], ",")
	if !ok {
		return "", nil, errors.New("its address is broken")
	}
	mime = strings.ToLower(strings.TrimSpace(strings.Split(head, ";")[0]))
	if body, err = url.PathUnescape(body); err != nil {
		return mime, nil, err
	}
	if !strings.HasSuffix(strings.ToLower(strings.TrimSpace(head)), ";base64") {
		return mime, []byte(body), nil
	}
	body = strings.TrimRight(strings.NewReplacer(" ", "", "\f", "").Replace(body), "=")
	b, err = base64.RawStdEncoding.DecodeString(body)
	return mime, b, err
}

const maxPixels = 100_000_000

func checkImage(src string) error {
	mime, b, err := dataOf(src)
	if err != nil {
		return err
	}
	if mime != "image/png" && mime != "image/jpeg" {
		return fmt.Errorf("its type is %q", mime)
	}
	c, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return err
	}
	if c.Width*c.Height > maxPixels {
		return fmt.Errorf("secure-limits, it has %d×%d pixels", c.Width, c.Height)
	}
	_, _, err = image.Decode(bytes.NewReader(b))
	return err
}

// The source. The parser of the package mends faults and does not name them,
// so the common ones are looked for here, on the tokens.

const (
	maxDepth = 400 // the parser stops at 512
	voids    = "area base br col embed hr img input link meta source track wbr param"
	optional = "p li dd dt option optgroup rb rp rt rtc tr td th thead tbody tfoot colgroup caption html head body"
	closesP  = `address article aside blockquote center details dialog dir div dl fieldset figcaption figure footer form
		h1 h2 h3 h4 h5 h6 header hgroup hr main menu nav ol p pre search section summary table ul li dd dt`
	headings  = "h1 h2 h3 h4 h5 h6"
	tableTags = "caption colgroup col tbody thead tfoot tr td th style script template"
	rawTags   = "script style title textarea iframe noembed noframes xmp"
)

type openTag struct {
	name    string
	dropped bool
}

type sourceCheck struct {
	d     *doc
	open  []openTag
	ended bool // after </body>
	head  int  // 1 inside the head, 2 after it, 3 in the body
}

func (c *sourceCheck) fault(format string, args ...any) { c.d.report("file-html", format, args...) }

func (c *sourceCheck) top() string {
	if len(c.open) == 0 {
		return ""
	}
	return c.open[len(c.open)-1].name
}

// find gives the place of the nearest open element of these names, with none of the walls above it.
func (c *sourceCheck) find(names, walls string) int {
	for i := len(c.open) - 1; i >= 0; i-- {
		if inList(names, c.open[i].name) {
			return i
		}
		if inList(walls, c.open[i].name) {
			return -1
		}
	}
	return -1
}

func (c *sourceCheck) closeTo(i int) {
	if i < 0 {
		return
	}
	for _, t := range c.open[i+1:] {
		if !inList(optional, t.name) {
			c.fault("%s is not closed before the end of %s", t.name, c.open[i].name)
		}
	}
	c.open = c.open[:i]
}

const walls = "table td th caption template button html"

func (c *sourceCheck) start(t html.Token) (dropped bool) {
	name := t.Data
	seen := map[string]bool{}
	for _, a := range t.Attr {
		if seen[a.Key] {
			c.fault("the attribute %s is there twice on %s", a.Key, name)
		}
		seen[a.Key] = true
	}
	foreign := c.find("svg math", "") >= 0
	if t.Type == html.SelfClosingTagToken {
		if foreign || name == "svg" || name == "math" {
			return false
		}
		if !inList(voids, name) {
			c.fault("%s is closed by a slash", name)
		}
	}
	if !foreign {
		c.place(name)
	}
	if inList(voids, name) && !foreign {
		return false
	}
	dropped = len(c.open) >= maxDepth
	if dropped {
		c.d.report("secure-limits", "elements are nested deeper than %d: the deeper tags are passed over", maxDepth)
	}
	c.open = append(c.open, openTag{name, dropped})
	return dropped
}

// place closes what the tag closes by itself, and reports a tag out of place.
func (c *sourceCheck) place(name string) {
	inHead := inList("meta title style script link base noscript template", name)
	switch {
	case name == "html":
		return
	case name == "head":
		c.head = 1
		return
	case name == "body":
		if c.head == 3 {
			c.fault("body is there twice")
		}
		c.closeTo(c.find("head", ""))
		c.head = 3
		return
	case c.head == 2 && inHead:
		c.fault("%s between the head and the body", name)
	case c.head < 3 && !inHead && c.find("noscript template", "") < 0:
		c.closeTo(c.find("head", ""))
		c.head = 3
	}
	if c.ended {
		c.fault("content after the end of body")
		c.ended = false
	}
	if inList(closesP, name) {
		c.closeTo(c.find("p", walls))
	}
	switch name {
	case "li":
		c.closeTo(c.find("li", walls+" ul ol"))
	case "dd", "dt":
		c.closeTo(c.find("dd dt", walls+" dl"))
	case "td", "th":
		c.closeTo(c.find("td th caption", "table template"))
		if c.top() != "tr" {
			c.fault("%s outside a row", name)
		}
	case "tr":
		c.closeTo(c.find("tr caption colgroup", "table template"))
	case "thead", "tbody", "tfoot", "colgroup", "caption":
		c.closeTo(c.find("thead tbody tfoot colgroup caption", "table template"))
	case "a":
		if c.find("a", walls) >= 0 {
			c.fault("a link inside a link")
		}
	}
	if inList(headings, name) && inList(headings, c.top()) {
		c.fault("a heading inside a heading")
	}
	inTable := inList("table thead tbody tfoot tr", c.top())
	if inTable != inList("caption colgroup col tbody thead tfoot tr td th", name) && !(name == "col" && c.top() == "colgroup") &&
		!(inTable && inList(tableTags, name)) {
		c.fault("%s is out of place in %s", name, c.top())
	}
}

func (c *sourceCheck) end(name string) (dropped bool) {
	i := c.find(name, "")
	switch {
	case inList("html head body", name):
		c.closeTo(i)
		if name == "head" {
			c.head = 2
		} else {
			c.ended = true
		}
		return false
	case i < 0:
		c.fault("an end of %s that was not opened", name)
		return false
	}
	dropped = c.open[i].dropped
	c.closeTo(i)
	return dropped
}

var charRef = regexp.MustCompile(`&(#[0-9]+|#[xX][0-9a-fA-F]+|[A-Za-z][A-Za-z0-9]*);?`)

func (c *sourceCheck) text(raw string) {
	if strings.Trim(raw, " \t\r\n\f") != "" {
		if inList("table thead tbody tfoot tr colgroup", c.top()) {
			c.fault("text directly in %s", c.top())
		}
		if c.ended {
			c.fault("text after the end of body")
		}
		if c.head < 3 {
			c.closeTo(c.find("head", ""))
			c.head = 3
		}
	}
	for _, m := range charRef.FindAllString(raw, -1) {
		known := html.UnescapeString(m) != m
		if strings.HasSuffix(m, ";") != known {
			c.fault("the character reference %s", m)
		}
	}
}

// checkSource reports faults of the syntax, and gives the source back with no
// more depth than the parser can take.
func (d *doc) checkSource(src string) string {
	c := &sourceCheck{d: d}
	const doctype = "<!DOCTYPE html>"
	if len(src) < len(doctype) || !strings.EqualFold(src[:len(doctype)], doctype) {
		c.fault("the file does not start with %s", doctype)
	}
	for _, r := range src {
		if r < ' ' && !strings.ContainsRune("\t\n\r\f", r) || r >= 0x7F && r <= 0x9F || r&0xFFFE == 0xFFFE || r >= 0xFDD0 && r <= 0xFDEF {
			c.fault("the character U+%04X", r)
		}
	}
	var out strings.Builder
	z := html.NewTokenizer(strings.NewReader(src))
	read := 0
	for {
		kind := z.Next()
		raw := string(z.Raw())
		read += len(raw)
		if kind == html.ErrorToken {
			if read < len(src) || raw != "" || z.Err() != io.EOF {
				c.fault("the file ends inside a tag")
			}
			break
		}
		dropped := false
		switch t := z.Token(); kind {
		case html.StartTagToken, html.SelfClosingTagToken:
			if t.Data == "noscript" {
				z.NextIsNotRawText()
			}
			dropped = c.start(t)
		case html.EndTagToken:
			dropped = c.end(t.Data)
		case html.TextToken:
			if !inList(rawTags, c.top()) {
				c.text(raw)
			}
		case html.CommentToken:
			if !strings.HasPrefix(raw, "<!--") || !strings.HasSuffix(raw, "-->") {
				c.fault("a comment that is not well formed")
			}
		}
		if !dropped {
			out.WriteString(raw)
		}
	}
	for _, t := range c.open {
		if !inList(optional, t.name) {
			c.fault("%s is not closed", t.name)
		}
	}
	return out.String()
}

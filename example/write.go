package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// The task, as it comes.

type task struct {
	Title, Language, Direction string
	Fonts                      []struct {
		Family, Style, File string
		Weight              int
	}
	TextFont string
	Page     struct {
		Width, Height, Margin string
		Number, NumberStyle   string
		NumberOnFirstPage     *bool
		Top                   string
	}
	Blocks []block
	Notes  map[string][]text
}

type block struct {
	Heading       int
	Text          text
	Paragraph     text
	Anchor        string
	Language      string
	Direction     string
	Justified     bool
	NewPageBefore bool
	list
	Quotation []text
	Picture   string
	Alt       *string
	Caption   text
	Width     string
	Table     *table
}

type list struct {
	List        string
	StartAt     *int
	NumberStyle string
	Items       []item
}

type item struct {
	Text  text
	Items *list
}

type table struct {
	Caption    text
	Columns    int
	Head, Rows [][]cell
}

type cell struct {
	Text                    text
	AcrossColumns, DownRows int
}

type text []run

type run struct {
	Text                string
	Bold, Italic        bool
	Underlined, Lowered bool
	Raised              bool
	Color, Font         string
	Language, Direction string
	Link                string
	Note, PageOf        string
	LineEnd             bool
}

func (r *run) UnmarshalJSON(b []byte) error {
	if b[0] == '"' {
		return json.Unmarshal(b, &r.Text)
	}
	type plain run
	return strictly(b, (*plain)(r))
}

func strictly(b []byte, v any) error { // what is asked and not known must not be lost in silence
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

// writer makes one file.
type writer struct {
	task
	dir      string
	out      strings.Builder
	faces    []*face
	families []string // those that may be used, the font of the text first
	classes  []string // families that a run asks for: the first is class font-1
	anchors  map[string]bool
	numbers  map[string]int // note → its number
	waiting  []string       // notes that were called and not written yet
	said     map[string]bool
	err      error
}

func (w *writer) say(format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	if !w.said[line] {
		w.said[line] = true
		fmt.Fprintln(os.Stderr, line)
	}
}

func (w *writer) fail(format string, args ...any) {
	w.err = errors.Join(w.err, fmt.Errorf(format, args...))
}

func (w *writer) put(format string, args ...any) { fmt.Fprintf(&w.out, format, args...) }

func writeCommand(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	w := &writer{dir: filepath.Dir(from), anchors: map[string]bool{}, numbers: map[string]int{}, said: map[string]bool{}}
	if err := strictly(b, &w.task); err != nil {
		return fmt.Errorf("%s: %w", from, err)
	}
	if !strings.HasSuffix(to, ".html") {
		w.say("file-name: the name of the file should end in .html")
	}
	file := w.file()
	if w.err != nil {
		return w.err
	}
	d, err := load([]byte(file), os.Stderr) // the reader looks at what came out
	if err != nil {
		return err
	}
	if read(d).Reported {
		w.say("the file has the faults above")
	}
	return os.WriteFile(to, []byte(file), 0o644)
}

func (w *writer) file() string {
	w.checkTask()
	w.loadFonts()
	for _, b := range w.Blocks {
		if b.Anchor != "" {
			if w.anchors[b.Anchor] || strings.IndexFunc(b.Anchor, unicode.IsSpace) >= 0 {
				w.fail("attr-id: the anchor %q is there twice, or has a space", b.Anchor)
			}
			w.anchors[b.Anchor] = true
		}
	}
	for _, b := range w.Blocks {
		w.block(b)
	}
	for id := range w.Notes {
		if w.numbers[id] == 0 {
			w.say("note-call: the note %q has no call, and is left out", id)
		}
	}
	body := w.out.String()
	w.out.Reset()
	style := w.style()
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="%s" dir="%s">
<head>
<meta charset="utf-8">
<meta name="pagehtml" content="1">
<title>%s</title>
<style>
%s</style>
</head>
<body>
%s</body>
</html>
`, esc(w.Language), w.Direction, w.clean(w.Title), style, body)
}

var languageTag = regexp.MustCompile(`^[A-Za-z]{2,8}(-[A-Za-z0-9]{1,8})*$`)

func (w *writer) checkTask() {
	if !languageTag.MatchString(w.Language) {
		w.fail("file-lang: the language of the document is %q", w.Language)
	}
	if w.Direction != "rtl" && w.Direction != "ltr" {
		w.fail("the direction of the document is %q", w.Direction)
	}
	if w.Title == "" {
		w.say("file-title: the document has no title")
	}
	for _, v := range []string{w.Page.Width, w.Page.Height, w.Page.Margin} {
		w.length(v)
	}
}

func (w *writer) length(v string) string {
	if !matches("<length [0,∞]>", tokenize(v)) {
		w.fail("css-units: %q is not a length", v)
	}
	return v
}

func (w *writer) loadFonts() {
	for _, f := range w.Fonts {
		b, err := os.ReadFile(filepath.Join(w.dir, f.File))
		if err != nil {
			w.fail("%w", err)
			continue
		}
		x := &face{family: f.Family, weight: f.Weight, italic: f.Style == "italic", data: b}
		if f.Weight%100 != 0 || f.Weight < 100 || f.Weight > 900 || f.Style != "italic" && f.Style != "normal" {
			w.fail("css-values: the weight %d or the style %q of %s", f.Weight, f.Style, f.Family)
		}
		mime, tables, err := fontTables(b)
		if err == nil {
			err = mayEmbed(tables["OS/2"])
		}
		if err == nil {
			x.mime = mime
			x.covers, err = coverage(tables["cmap"])
		}
		if err != nil {
			w.say("font-permission: %s (%s) is not embedded: %v", f.Family, filepath.Base(f.File), err)
			continue
		}
		w.faces = append(w.faces, x)
		if !slices.Contains(w.families, f.Family) {
			w.families = append(w.families, f.Family)
		}
	}
	if len(w.faces) == 0 {
		w.say("font-sealed: there is no font to embed, and so the file is not sealed")
	}
	w.families = w.familiesFor(w.TextFont)
	w.checkFamily(w.TextFont)
}

// familiesFor puts a family first, if it may be used, and the others after it.
func (w *writer) familiesFor(family string) []string {
	out := slices.Clone(w.families)
	if i := slices.Index(out, family); i > 0 {
		out = slices.Insert(slices.Delete(out, i, i+1), 0, family)
	}
	return out
}

func (w *writer) checkFamily(family string) {
	if len(w.families) > 0 && !slices.Contains(w.families, family) {
		w.say("font-substitute: %q cannot be in the file, and %q is in its place", family, w.families[0])
	}
}

// draw marks the fonts that a text needs, and says which characters have none.
func (w *writer) draw(l look, s string) {
	if len(w.faces) == 0 {
		return
	}
	families := w.familiesFor(l.family)
	for _, r := range s {
		if r == 0x00AD { // the hyphen that is drawn when a line ends here
			r = '-'
		}
		if r == '\n' || r == '\t' {
			r = ' '
		}
		if !isDrawn(r) {
			continue
		}
		if f := choose(w.faces, families, l, r); f != nil {
			f.used = true
		} else {
			w.say("font-sealed: no font for U+%04X %q, so the file is not sealed, and breaks font-coverage", r, r)
		}
	}
}

func esc(s string) string { return html.EscapeString(s) }

// clean drops what HTML does not allow in a text, and escapes the rest.
func (w *writer) clean(s string) string {
	kept := strings.Map(func(r rune) rune {
		if r < ' ' && r != '\n' && r != '\t' || r >= 0x7F && r <= 0x9F || r&0xFFFE == 0xFFFE || r >= 0xFDD0 && r <= 0xFDEF {
			return -1
		}
		return r
	}, s)
	if kept != s {
		w.say("file-html: control characters were left out of %q", s)
	}
	if strings.ContainsAny(kept, "\n\t") || strings.Contains(kept, "  ") {
		w.say("space-collapse: spaces and ends of lines in a row will show as one space in %q", s)
	}
	return esc(kept)
}

func (w *writer) base() look { return look{w.TextFont, 400, false} }

func bold(l look) look { l.weight = 700; return l }

// attrs writes the attributes that a block and a run share.
func (w *writer) attrs(id, language, direction string, styles ...string) string {
	s := ""
	if id != "" {
		s += fmt.Sprintf(` id="%s"`, esc(id))
	}
	if language != "" {
		if !languageTag.MatchString(language) {
			w.fail("attr-lang: the language %q", language)
		}
		s += fmt.Sprintf(` lang="%s"`, esc(language))
	}
	if direction != "" {
		if direction != "rtl" && direction != "ltr" {
			w.fail("the direction %q", direction)
		}
		s += fmt.Sprintf(` dir="%s"`, direction)
	}
	if len(styles) > 0 {
		s += fmt.Sprintf(` style="%s"`, esc(strings.Join(styles, "; ")))
	}
	return s
}

func (w *writer) block(b block) {
	var styles []string
	if b.Justified {
		styles = append(styles, "text-align: justify")
	}
	if b.NewPageBefore {
		styles = append(styles, "break-before: page")
	}
	if b.List != "" {
		w.list(b.list, b, styles...)
		return
	}
	attrs := w.attrs(b.Anchor, b.Language, b.Direction, styles...)
	switch {
	case b.Heading > 0:
		tag := fmt.Sprintf("h%d", b.Heading)
		if b.Heading > 6 {
			w.fail("element-heading: a heading of level %d", b.Heading)
		}
		w.element(tag, attrs, b.Text, bold(w.base()))
	case b.Paragraph != nil:
		w.element("p", attrs, b.Paragraph, w.base())
	case b.Quotation != nil:
		w.put("<blockquote%s>\n", attrs)
		for _, p := range b.Quotation {
			w.element("p", "", p, w.base())
		}
		w.put("</blockquote>\n")
	case b.Picture != "":
		w.picture(b, attrs)
	case b.Table != nil:
		w.table(b.Table, attrs)
	default:
		w.fail("a block of a kind that is not known")
	}
}

// element writes a block of text, and after it the notes that it calls.
func (w *writer) element(tag, attrs string, t text, l look) {
	w.put("<%s%s>", tag, attrs)
	w.text(t, l)
	w.put("</%s>\n", tag)
	w.writeNotes()
}

func (w *writer) writeNotes() {
	for len(w.waiting) > 0 {
		id := w.waiting[0]
		w.waiting = w.waiting[1:]
		n := w.numbers[id]
		w.put(`<aside role="doc-footnote" id="%s">`, esc(w.noteID(id)))
		for i, p := range w.Notes[id] {
			w.put("<p>")
			if i == 0 {
				w.put("<sup>%d</sup> ", n)
				w.draw(w.base(), fmt.Sprintf("%d ", n))
			}
			w.text(p, w.base())
			w.put("</p>")
		}
		w.put("</aside>\n")
	}
}

func (w *writer) noteID(id string) string {
	id = strings.Join(strings.Fields(id), "-")
	for id == "" || w.anchors[id] {
		id = "note-" + id
	}
	return id
}

func (w *writer) text(t text, l look) {
	for _, r := range t {
		switch {
		case r.LineEnd:
			w.put("<br>")
		case r.Note != "":
			w.call(r.Note, l)
		case r.PageOf != "":
			w.draw(l, "?0123456789")
			if !w.anchors[r.PageOf] {
				w.say("number-reference: there is no place %q, so its page is written as ?", r.PageOf)
				w.put("?")
				continue
			}
			w.say("number-reference: the number of the page of %q is not computed, and is written as ?", r.PageOf)
			w.put(`<a href="#%s" style="content: target-counter(attr(href url), page)">?</a>`, esc(r.PageOf))
		default:
			w.run(r, l)
		}
	}
}

func (w *writer) call(id string, l look) {
	if len(w.Notes[id]) == 0 {
		w.say("note-call: the note %q is not in the task, and its call is left out", id)
		return
	}
	if w.numbers[id] == 0 {
		w.numbers[id] = len(w.numbers) + 1
		w.waiting = append(w.waiting, id)
	}
	n := w.numbers[id]
	w.put(`<a href="#%s" role="doc-noteref"><sup>%d</sup></a>`, esc(w.noteID(id)), n)
	w.draw(l, fmt.Sprint(n))
}

func (w *writer) run(r run, l look) {
	var end []string
	open := func(tag, attrs string) {
		w.put("<%s%s>", tag, attrs)
		end = append(end, "</"+tag+">")
	}
	if href, ok := w.address(r.Link); ok {
		open("a", fmt.Sprintf(` href="%s"`, esc(href)))
	}
	var styles []string
	if r.Color != "" {
		if matches("<color>", tokenize(r.Color)) {
			styles = append(styles, "color: "+r.Color)
		} else {
			w.say("css-values: %q is not a color, and is left out", r.Color)
		}
	}
	class := ""
	if r.Font != "" && r.Font != l.family {
		w.checkFamily(r.Font)
		if slices.Contains(w.families, r.Font) {
			l.family = r.Font
			if !slices.Contains(w.classes, r.Font) {
				w.classes = append(w.classes, r.Font)
			}
			class = fmt.Sprintf(` class="font-%d"`, slices.Index(w.classes, r.Font)+1)
		}
	}
	if attrs := class + w.attrs("", r.Language, r.Direction, styles...); attrs != "" {
		open("span", attrs)
	}
	if r.Bold {
		l = bold(l)
		open("b", "")
	}
	if r.Italic {
		l.italic = true
		open("i", "")
	}
	for _, x := range []struct {
		on  bool
		tag string
	}{{r.Underlined, "u"}, {r.Lowered, "sub"}, {r.Raised, "sup"}} {
		if x.on {
			open(x.tag, "")
		}
	}
	w.put("%s", w.clean(r.Text))
	w.draw(l, r.Text)
	slices.Reverse(end)
	w.put("%s", strings.Join(end, ""))
}

// address says false when the text is to be written with no link.
func (w *writer) address(link string) (string, bool) {
	href := cleanAddress(link)
	id, inside := strings.CutPrefix(href, "#")
	switch {
	case href == "":
		return "", false
	case !attributeValue("href", href):
		w.say("link-target: a link to %q is not allowed, and only its text is written", href)
		return "", false
	case inside && !w.anchors[id]:
		w.say("link-target: there is no place %q, and only the text of the link is written", id)
		return "", false
	case !inside && !opensOutside(href):
		w.say("link-open: readers will show the link to %q as plain text", href)
	}
	return href, true
}

// Number styles, in the words of a task, with the signs that each can write.
var numberStyles = map[string]struct{ css, signs string }{
	"":                {"decimal", "0123456789"},
	"digits":          {"decimal", "0123456789"},
	"Hebrew letters":  {"hebrew", "אבגדהוזחטיכלמנסעפצקרשת"},
	"small letters":   {"lower-alpha", "abcdefghijklmnopqrstuvwxyz"},
	"capital letters": {"upper-alpha", "ABCDEFGHIJKLMNOPQRSTUVWXYZ"},
	"small Roman":     {"lower-roman", "ivxlcdm"},
	"capital Roman":   {"upper-roman", "IVXLCDM"},
}

func (w *writer) numberStyle(name string) (css, signs string) {
	s, ok := numberStyles[name]
	if !ok {
		w.say("css-values: the number style %q is not known, and digits are used", name)
		s = numberStyles[""]
	}
	return s.css, s.signs
}

// numbersOf gives the signs that the numbers of a list reach. For letters and
// Roman numbers it gives all that the style has.
func numbersOf(css, signs string, first, last int) string {
	if first < 1 || css != "hebrew" && css != "decimal" {
		return signs + "-0123456789"
	}
	s := ""
	for n := first; n <= last; n++ {
		if css == "decimal" || n > 10999 {
			s += fmt.Sprint(n)
		} else {
			s += hebrewNumber(n)
		}
	}
	return s
}

// hebrewNumber is the style hebrew of CSS Counter Styles 3.
func hebrewNumber(n int) string {
	if n >= 1000 {
		return hebrewNumber(n/1000) + "׳" + hebrewNumber(n%1000)
	}
	s := strings.Repeat("ת", n/400)
	signs := []rune("אבגדהוזחטיכלמנסעפצקרש")
	if h := n % 400 / 100; h > 0 {
		s += string(signs[17+h])
	}
	n %= 100
	if n == 15 || n == 16 { // and not the letters of the Name
		return s + "ט" + string(signs[n-10])
	}
	if n >= 10 {
		s += string(signs[8+n/10])
	}
	if n%10 > 0 {
		s += string(signs[n%10-1])
	}
	return s
}

// list writes a list. The block gives its attributes, and is empty for a list inside a list.
func (w *writer) list(l list, b block, styles ...string) {
	tag, start := "ul", ""
	switch l.List {
	case "bullets":
		w.draw(w.base(), "• ")
	case "numbered":
		tag = "ol"
		css, signs := w.numberStyle(l.NumberStyle)
		first := 1
		if l.StartAt != nil {
			first = *l.StartAt
			start = fmt.Sprintf(` start="%d"`, first)
		}
		if css != "decimal" {
			styles = append(styles, "list-style-type: "+css)
		}
		w.draw(w.base(), numbersOf(css, signs, first, first+len(l.Items)-1)+". ")
	default:
		w.fail("a list of a kind that is not known: %q", l.List)
	}
	w.put("<%s%s%s>\n", tag, start, w.attrs(b.Anchor, b.Language, b.Direction, styles...))
	for _, i := range l.Items {
		w.put("<li>")
		w.text(i.Text, w.base())
		w.writeNotes()
		if i.Items != nil {
			w.put("\n")
			w.list(*i.Items, block{})
		}
		w.put("</li>\n")
	}
	w.put("</%s>\n", tag)
}

func (w *writer) picture(b block, attrs string) {
	data, err := os.ReadFile(filepath.Join(w.dir, b.Picture))
	if err != nil {
		w.fail("%w", err)
		return
	}
	src := "data:" + http.DetectContentType(data) + ";base64," + base64.StdEncoding.EncodeToString(data)
	if err := checkImage(src); err != nil {
		w.fail("image-type: the picture %s: %w", b.Picture, err)
		return
	}
	alt := ""
	if b.Alt == nil {
		w.say("attr-alt: the picture %s has no text in its place", b.Picture)
	} else {
		alt = w.clean(*b.Alt)
	}
	size := ""
	if b.Width != "" {
		size = fmt.Sprintf(` style="width: %s"`, w.length(b.Width))
	}
	w.put("<figure%s>\n<img src=\"%s\" alt=\"%s\"%s>\n", attrs, src, alt, size)
	if b.Caption != nil {
		w.element("figcaption", "", b.Caption, w.base())
	}
	w.put("</figure>\n")
}

func (w *writer) table(t *table, attrs string) {
	w.put("<table%s>\n", attrs)
	if t.Caption != nil {
		w.put("<caption>")
		w.text(t.Caption, w.base())
		w.put("</caption>\n")
	}
	calls := w.waiting // of the caption: they stand after the table
	w.waiting = nil
	w.rows("thead", "th", t.Head, bold(w.base()))
	w.rows("tbody", "td", t.Rows, w.base())
	w.put("</table>\n")
	w.waiting = calls
	w.writeNotes()
}

func (w *writer) rows(group, tag string, rows [][]cell, l look) {
	if len(rows) == 0 {
		return
	}
	w.put("<%s>\n", group)
	for _, row := range rows {
		w.put("<tr>")
		for _, c := range row {
			w.put("<%s", tag)
			if c.AcrossColumns > 1 {
				w.put(` colspan="%d"`, c.AcrossColumns)
			}
			if c.DownRows > 1 {
				w.put(` rowspan="%d"`, c.DownRows)
			}
			w.put(">")
			w.text(c.Text, l)
			w.writeNotes()
			w.put("</%s>", tag)
		}
		w.put("</tr>\n")
	}
	w.put("</%s>\n", group)
}

func cssString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", " ", "<", `\3C `).Replace(s) + `"`
}

// style is written last, when it is known which fonts are used.
func (w *writer) style() string {
	page := w.pages() // draws too
	for _, f := range w.faces {
		if !f.used {
			continue
		}
		style := "normal"
		if f.italic {
			style = "italic"
		}
		w.put("@font-face { font-family: %s; font-weight: %d; font-style: %s; src: url(\"data:%s;base64,%s\"); }\n",
			cssString(f.family), f.weight, style, f.mime, base64.StdEncoding.EncodeToString(f.data))
	}
	w.put("html { %sline-height: 1.4; font-kerning: none; }\n", w.familyRule(w.TextFont))
	w.put("body { margin: 0; }\nimg { max-width: 100%%; }\n")
	w.put("h1, h2, h3, h4, h5, h6 { break-after: avoid; }\n")
	w.put("sub, sup { line-height: 0; }\n")
	w.put("a[role=\"doc-noteref\"] { color: inherit; text-decoration: none; }\n")
	for i, f := range w.classes {
		w.put(".font-%d { %s}\n", i+1, w.familyRule(f))
	}
	return w.out.String() + page
}

func (w *writer) familyRule(family string) string {
	var names []string
	for _, f := range w.familiesFor(family) {
		if slices.ContainsFunc(w.faces, func(x *face) bool { return x.used && x.family == f }) {
			names = append(names, cssString(f))
		}
	}
	if len(names) == 0 {
		return ""
	}
	return "font-family: " + strings.Join(names, ", ") + "; "
}

func (w *writer) pages() string {
	p := w.Page
	s := fmt.Sprintf("@page { size: %s %s; margin: %s;", p.Width, p.Height, p.Margin)
	number := strings.ReplaceAll(p.Number, " ", "-")
	if p.Top != "" {
		w.clean(p.Top)
		w.draw(w.base(), p.Top)
		s += fmt.Sprintf(" @top-center { content: %s; }", cssString(p.Top))
	}
	if number == "" {
		return s + " }\n"
	}
	if !inList("top-left top-center top-right bottom-left bottom-center bottom-right", number) || p.Top != "" && number == "top-center" {
		w.fail("box-names: the number of the page cannot be at %q", p.Number)
	}
	css, signs := w.numberStyle(p.NumberStyle)
	counter := "counter(page)"
	if css != "decimal" {
		counter = "counter(page, " + css + ")"
	}
	w.draw(w.base(), signs)
	s += fmt.Sprintf(" @%s { content: %s; } }\n", number, counter)
	if p.NumberOnFirstPage != nil && !*p.NumberOnFirstPage {
		s += fmt.Sprintf("@page :first { @%s { content: none; } }\n", number)
	}
	return s
}

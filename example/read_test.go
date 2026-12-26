package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const good = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><meta name="pagehtml" content="1"><title>t</title><style>html{line-height:1.2}CSS</style></head><body>BODY</body></html>`

func file(css, body string) string {
	return strings.NewReplacer("CSS", css, "BODY", body).Replace(good)
}

// Each case: css, body, the result as JSON with "names" left out when all are
// null, and the rules reported, in order and once each.
func TestRead(t *testing.T) {
	const (
		part = `<div hidden data-pagehtml-renderer><script>x</script></div>`
		png  = `data:image/png;base64,AAAA`
	)
	for _, c := range []struct{ name, css, body, text, hidden, notes, links, rules string }{
		{"space", "", "<p> a \n\t <b> b</b>&nbsp; c </p>", `["a b\u00a0 c"]`, "", "", "", ""},
		{"br", "", "<p>a <br> b<br></p><p>c<br><br></p><p><br></p>", `["a\nb","c\n"]`, "", "", "", ""},
		{"anonymous", "", "<div>a<p>b</p>c <i>d</i></div>", `["a","b","c d"]`, "", "", "", ""},
		{"inline p", "p{display:inline}", "<div><p>a</p><p>b</p></div>", `["ab"]`, "", "", "", ""},
		{"span block", "span{display:block}", "<p>a<span>b</span>c</p>", `["a","b","c"]`, "", "", "", ""},
		{"hidden", ".x{display:none}", `<p>a <span class="x">b</span> c</p><div class=x><p>d</p><p>e</p></div>`, `["a c"]`, `["b","d","e"]`, "", "", ""},
		{"cascade", "p{display:none!important}#a{display:block}.b{display:none}p.b{display:inline}", `<p id=a style="display:block">a</p>`, "", `["a"]`, "", "", ""},
		{"unknown selector in a list", "p:hover,.x{display:none}", `<p class=x>a</p><p>b</p>`, `["b"]`, `["a"]`, "", "", "list-unknown"},
		{"media", "@media print{p{display:none}}", "<p>a</p>", `["a"]`, "", "", "", "list-unknown"},
		{"unknown value", "p{display:none;display:flex}", "<p>a</p>", `["a"]`, "", "", "", "css-values"},
		{"selectors", "li:nth-child(2n+1):not(:first-child),p[lang|=en]>i+b,p~div:last-child{display:none}",
			`<ul><li>1</li><li>2</li><li>3</li></ul><p lang="en-GB"><i>a</i><b>b</b></p><div>z</div>`, `["1","2","a"]`, `["3","b","z"]`, "", "", ""},
		{"unknown element", "", "<p>a<blink>b</blink></p><script>s</script><template>t</template>", `["ab"]`, "", "", "", "list-unknown file-no-script"},
		{"hidden attribute", "", "<p hidden>a</p><x-y hidden>b</x-y>", "", `["a","b"]`, "", "", "list-unknown"},
		{"hidden and shown", "p{display:block}", "<p hidden>a</p>", `["a"]`, "", "", "", "list-unknown"},
		{"extension", "p{--x-acme-tone:warm}", `<p data-x-acme-tone="warm">a</p>`, `["a"]`, "", "", "", ""},
		{"bad extension", "", `<p data-x-acme>a</p>`, `["a"]`, "", "", "", "list-unknown"},
		{"part", "", "<p>a</p>" + part + " ", `["a"]`, "", "", "", ""},
		{"part with text", "", "<p>a</p><div hidden data-pagehtml-renderer><script>x</script><p>b</p></div>", `["a","b"]`, "", "", "", "renderer-damaged file-no-script"},
		{"part not last", "", part + "<p>a</p>", `["a"]`, "", "", "", "renderer-damaged file-no-script"},
		{"note", "", `<p>a<a href="#n" role="doc-noteref">1</a></p><aside role="doc-footnote" id="n"><p>1 x</p><p>y</p></aside>`,
			`["a1"]`, "", `[{"id":"n","text":"1 x\ny","call":"1"}]`, "", ""},
		{"note in the middle", "", `<div>a<a href="#n">*</a><aside role="doc-footnote" id="n">* x</aside>b</div>`,
			`["a*","b"]`, "", `[{"id":"n","text":"* x","call":"*"}]`, "", ""},
		{"note with no call", "", `<aside role="doc-footnote" id="n">x</aside><p><a href="#m" role="doc-noteref">2</a></p>`,
			`["2"]`, "", `[{"id":"n","text":"x","call":null}]`, `[{"text":"2","opens":null}]`, "note-reader"},
		{"links", "", `<p id="p"><a href=" ht&#10;tps://a.b/ ">a</a><a href="#p">b</a><a href="#q">c</a><a href="ftp://x">d</a><a id="z">e</a></p>`,
			`["abcde"]`, "", "", `[{"text":"a","opens":"https://a.b/"},{"text":"b","opens":"#p"},{"text":"c","opens":null},{"text":"d","opens":null}]`, ""},
		{"script link", "", `<p><a href="java&#9;script:x">a</a></p>`, `["a"]`, "", "", `[{"text":"a","opens":null}]`, "link-target"},
		{"bad image", "", `<p>a <img src="` + png + `" alt="plan"> b</p>`, `["a plan b"]`, "", "", "", "image-bad"},
		{"page reference", "", `<p id="p">a <a href="#p" style="content: target-counter(attr(href url), page)">12</a></p>`,
			`["a 12"]`, "", "", `[{"text":"12","opens":"#p"}]`, ""},
		{"unclosed", "", "<div><p>a<b>b</p></div>", `["ab"]`, "", "", "", "file-html"},
		{"places", "div{border:1px solid red}td{width:3px}", "<div><p>a</p></div><table><tr><td>b</td></tr></table>", `["a","b"]`, "", "", "", "css-place"},
		{"page", "@page{size:A5 landscape;margin:1cm 2cm;@top-left{content:'x' counter(page,hebrew)}}@page :first:left{margin-top:0}@font-face{font-family:a;src:url(data:font/woff;base64,AA==);unicode-range:U+0590-05FF,U+5E3}",
			"<p>a</p>", `["a"]`, "", "", "", ""},
		{"bad page", "@page :first{size:A4}@page{@left-top{content:'x'}}@page x{margin:1em}", "<p>a</p>", `["a"]`, "", "", "", "page-selectors list-unknown"},
		{"values", "p{font:italic 700 12pt/1.3 'A',serif;margin:1em auto;border:1px solid #fff;color:RED;list-style:none;width:auto;letter-spacing:-.5px}", "<p>a</p>", `["a"]`, "", "", "", "css-place"},
		{"deep", "", strings.Repeat("<div>", 900) + "a" + strings.Repeat("</div>", 900), `["a"]`, "", "", "", "secure-limits"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, log := readString(t, file(c.css, c.body))
			for _, x := range [][2]string{{js(got.Text), c.text}, {js(got.Hidden), c.hidden}, {js(got.Notes), c.notes}, {js(got.Links), c.links}} {
				if x[1] == "" {
					x[1] = "[]"
				}
				if x[0] != x[1] {
					t.Errorf("got %s, want %s", x[0], x[1])
				}
			}
			if rules(log) != c.rules {
				t.Errorf("reported %q, want %q\n%s", rules(log), c.rules, log)
			}
		})
	}
}

func js(v any) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.Encode(v)
	return strings.ReplaceAll(strings.TrimSpace(b.String()), "\u00a0", `\u00a0`)
}

func rules(log string) string {
	out := []string{}
	for _, l := range strings.Split(log, "\n") {
		if r, _, ok := strings.Cut(l, ":"); ok && !strings.Contains(strings.Join(out, " "), r) {
			out = append(out, r)
		}
	}
	return strings.Join(out, " ")
}

func readString(t *testing.T, src string) (*result, string) {
	t.Helper()
	var log bytes.Buffer
	d, err := load([]byte(src), &log)
	if err != nil {
		t.Fatal(err)
	}
	return read(d), log.String()
}

func TestEdition(t *testing.T) {
	const one = `<meta name="pagehtml" content="1">`
	for in, want := range map[string]string{
		one: "1", one + one: "1", `<META NAME="PageHTML" CONTENT="7">`: "7", "": "null",
		`<meta name="pagehtml" content="01">`: "null", one + `<meta name="pagehtml" content="2">`: "null",
		one + `<meta name="pagehtml" content=" 1">`: "null",
	} {
		got, _ := readString(t, strings.Replace(file("", "<p>a</p>"), one, in, 1))
		if js(got.Edition) != want || got.Reported != (in != one) || len(got.Text) != 1 {
			t.Errorf("%s: got %s, reported %v", in, js(got.Edition), got.Reported)
		}
	}
}

func TestNames(t *testing.T) {
	got, _ := readString(t, file("", `<div data-pagehtml-block="0000000a">x<p data-pagehtml-block="0000000A">y</p>z</div><p data-pagehtml-block="80000000">w</p><p data-pagehtml-block="0000000b">v</p>`))
	if want := `["0000000a",null,null,null,"0000000b"]`; js(got.Names) != want {
		t.Errorf("got %s, want %s", js(got.Names), want)
	}
}

func TestFirstDocument(t *testing.T) { // section 1.2 of the standard
	got, log := readString(t, `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="pagehtml" content="1">
  <title>A first document</title>
  <style>
    html { line-height: 1.4; font-kerning: none; }
    body { margin: 0; }
    img { max-width: 100%; }
    @page { size: A5; margin: 18mm; @bottom-center { content: counter(page); } }
    h1 { break-after: avoid; }
  </style>
</head>
<body>
  <h1 id="start">A first document</h1>
  <p>Text with a note.<a href="#n1" role="doc-noteref"><sup>1</sup></a></p>
  <aside role="doc-footnote" id="n1"><p><sup>1</sup> The note, at the bottom of its page.</p></aside>
</body>
</html>
`)
	if got.Reported || js(got.Text) != `["A first document","Text with a note.1"]` || len(got.Notes) != 1 {
		t.Errorf("%s\n%s", js(got), log)
	}
}

func TestPermission(t *testing.T) {
	for _, c := range []struct {
		version, bits uint16
		ok            bool
	}{{4, 0, true}, {4, 8, true}, {4, 2, false}, {4, 4, false}, {4, 0x100, true}, {4, 0x102, false}, {4, 0x208, false}, {4, 0xC, false}, {2, 0xC, true}, {1, 0x208, true}, {2, 6, false}} {
		os2 := []byte{byte(c.version >> 8), byte(c.version), 0, 0, 0, 0, 0, 0, byte(c.bits >> 8), byte(c.bits)}
		if (mayEmbed(os2) == nil) != c.ok {
			t.Errorf("version %d, fsType %04X: want %v", c.version, c.bits, c.ok)
		}
	}
}

// No file may bring the reader down.
func FuzzRead(f *testing.F) {
	f.Add(file("a[b]>c:not(.d):nth-child(2n+1){display:none}@page :first{margin:1cm}", `<p hidden>a<br><img src="data:,"><a href="#x">b</a></p>`))
	f.Add("<frameset><style>[")
	f.Add(file("[{} a[{} :not({} @page :first(", ""))
	f.Fuzz(func(t *testing.T, s string) { readString(t, s) })
}

func TestHebrewNumber(t *testing.T) {
	for n, want := range map[int]string{1: "א", 10: "י", 15: "טו", 16: "טז", 27: "כז", 90: "צ", 100: "ק", 316: "שטז", 999: "תתקצט"} {
		if got := hebrewNumber(n); got != want {
			t.Errorf("%d: got %s, want %s", n, got, want)
		}
	}
}

func TestWrite(t *testing.T) {
	for task, parts := range map[string][]string{
		"1-guide":         {`<p style="break-before: page"><span lang="en" dir="ltr">Page 2.</span>`, `size: 148mm 210mm; margin: 16mm`},
		"2-article":       {`<ol start="3">`, `<th colspan="2">`, `<td rowspan="2">`, `@page :first { @bottom-center { content: none; } }`},
		"3-two-languages": {`<ol style="list-style-type: hebrew">`, `counter(page, hebrew)`, `text-align: justify`},
		"4-closed-font":   {`html { font-family: "Arimo"; `},
	} {
		out := filepath.Join(t.TempDir(), "x.html")
		if err := writeCommand("tasks/"+task+".json", out); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(out)
		for _, p := range parts {
			if !strings.Contains(string(b), p) {
				t.Errorf("%s: no %s", task, p)
			}
		}
		if got, log := readString(t, string(b)); got.Reported {
			t.Errorf("%s: %s", task, log)
		}
	}
}

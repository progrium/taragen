package taragen

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	paragraph  = regexp.MustCompile(`(?s)<p>(.*?)</p>`)
	whitespace = regexp.MustCompile(`\s+`)
	lineBreak  = regexp.MustCompile(` ?<br/?> ?`)
)

// paragraphText returns the content of the first <p> in html as a browser
// lays it out: runs of whitespace collapsed, and none at either end or
// around a line break.
func paragraphText(t *testing.T, html string) string {
	t.Helper()
	m := paragraph.FindStringSubmatch(html)
	if m == nil {
		t.Fatalf("no <p> in:\n%s", html)
	}
	text := strings.TrimSpace(whitespace.ReplaceAllString(m[1], " "))
	return lineBreak.ReplaceAllString(text, "<br>")
}

const longHref = "https://example.com/a/link/with/a/long/address/that/used/to/be/moved/to/its/own/line"

// Formatting may only change whitespace a browser doesn't render, so the
// content of a paragraph reads the same before and after it.
func TestFormatHTMLKeepsParagraphText(t *testing.T) {
	voids := []string{"embed", "img", "input", "wbr"}
	var cases []string
	for _, tag := range inlineTags {
		open := fmt.Sprintf(`<%s title="%s">`, tag, longHref)
		el := open + "x</" + tag + ">"
		if slices.Contains(voids, tag) {
			el = fmt.Sprintf(`<%s title="%s"/>`, tag, longHref)
			// Markdown writes void elements without the slash
			cases = append(cases, "<p>before"+open+", after.</p>")
		}
		cases = append(cases,
			"<p>before"+el+", after.</p>",
			"<p>(see "+el+").</p>",
			"<p>"+el+el+"</p>",
			"<p>"+el+" "+el+"\n"+el+"</p>",
			"<p><span>"+el+" </span> <em> "+el+"</em></p>",
		)
	}
	cases = append(cases,
		// a paragraph long enough to have been wrapped
		"<p>"+strings.Repeat("word ", 80)+`(or perhaps the original <a href="`+longHref+`">localtunnel</a>), you know.</p>`,
		`<p>nested <a href="`+longHref+`"><em>emphasis <code>and code</code></em></a>.</p>`,
		"<p>a line break<br/>then <a href=\""+longHref+"\">a link</a>.</p>",
		"<p>a Markdown line break<br>\nthen <a href=\""+longHref+"\">a link</a>.</p>",
		"<p>text over\nseveral lines <a href=\""+longHref+"\">with a link</a>,\nand more.</p>",
		// a space is all that separates these
		"<p>Press <kbd>Ctrl</kbd> <kbd>C</kbd></p>",
		`<p><a href="/one">one</a> <a href="/two">two</a> <img src="/a.png" alt="a"> <img src="/b.png" alt="b"></p>`,
	)
	for _, src := range cases {
		wrapped := "<html><body><main><div>" + src + "</div></main></body></html>"
		out := string(formatHTML([]byte(wrapped)))
		if got, want := paragraphText(t, out), paragraphText(t, wrapped); got != want {
			t.Errorf("formatting changed the paragraph:\n got: %s\nwant: %s", got, want)
		}
	}
}

func TestFormatHTMLIndentsBlocks(t *testing.T) {
	src := `<html><body><main><h1>Title</h1><p>Some <a href="/x">text</a>.</p><ul><li>one</li><li><img src="/a.png" alt=""/> two</li></ul></main></body></html>`
	want := `<html>
  <body>
    <main>
      <h1>Title</h1>
      <p>Some <a href="/x">text</a>.</p>
      <ul>
        <li>one</li>
        <li><img src="/a.png" alt=""/> two</li>
      </ul>
    </main>
  </body>
</html>`
	if got := string(formatHTML([]byte(src))); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatHTMLInlineSpaces(t *testing.T) {
	for src, want := range map[string]string{
		// whitespace between blocks is still dropped, with no blank lines
		"<div>\n<p>one</p>\n\n<p>two</p>\n</div>": "<div>\n  <p>one</p>\n  <p>two</p>\n</div>",
		// and kept as one space between inline elements
		"<p><em>a</em>\n  <strong>b</strong></p>":                     "<p><em>a</em> <strong>b</strong></p>",
		"<ul><li><a href=\"/a\">a</a> <a href=\"/b\">b</a></li></ul>": "<ul>\n  <li><a href=\"/a\">a</a> <a href=\"/b\">b</a></li>\n</ul>",
		// between an inline element and a block it doesn't render
		"<div><em>a</em> <p>b</p> <em>c</em></div>": "<div>\n  <em>a</em>\n  <p>b</p>\n  <em>c</em>\n</div>",
		// preformatted text is untouched
		"<pre><span>a</span>\n  <span>b</span> <span>c</span></pre>": "<pre><span>a</span>\n  <span>b</span> <span>c</span></pre>",
	} {
		got := string(formatHTML([]byte(src)))
		if got != want {
			t.Errorf("%q:\n got: %q\nwant: %q", src, got, want)
		}
		if strings.Contains(got, inlineSpace) {
			t.Errorf("%q: the placeholder was left in the output", src)
		}
	}
}

func TestLinksKeepTheirPunctuation(t *testing.T) {
	text := strings.Repeat("Running a local development server is common. ", 6)
	dir := writeSite(t, map[string]string{
		"_layout.jsx":      `(content) => <html><body><main><div>{content}</div></main></body></html>`,
		"_outputs/htm.jsx": `() => <div><p>See <a href="` + longHref + `">the page</a>.</p></div>`,
		"post.md":          "---\ntitle: x\n---\n\n" + text + "If you've used [Ngrok](https://ngrok.com/) (or perhaps the original [localtunnel](https://github.com/progrium/localtunnel)), you know.\n",
		"page.jsx":         `<p>` + text + `Read <a href="` + longHref + `">the manual</a>.</p>`,
	})
	mustBuild(t, dir)
	assertContains(t, readOut(t, dir, "post/index.html"),
		`(or perhaps the original <a href="https://github.com/progrium/localtunnel">localtunnel</a>), you know.`)
	assertContains(t, readOut(t, dir, "page/index.html"), `">the manual</a>.</p>`)
	assertContains(t, readOut(t, dir, "page.htm"), `">the page</a>.</p>`)
}

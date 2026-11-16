package content

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/mrmxf/nabu/internal/source"
)

// pgCtx is a leaf-bundle slide with two playgrounds: play/ (offline-clean) and
// remote/ (loads from a CDN), plus a page in the bundle root and a script.
func pgCtx(sink AssetSink) RenderContext {
	tree := fstest.MapFS{
		"c/l/s/index.md":          {Data: []byte("x")},
		"c/l/s/root.html":         {Data: []byte("<p>root</p>")},
		"c/l/s/play/index.html":   {Data: []byte(`<script src="app.js"></script><a href="#x">x</a>`)},
		"c/l/s/play/app.js":       {Data: []byte(`fetch("data.json")`)},
		"c/l/s/play/my page.html": {Data: []byte("<p>spaced</p>")},
		"c/l/s/remote/index.html": {Data: []byte(`<script src="https://cdn.nabu.example/x.js"></script>`)},
		"c/l/s/remote/style.css":  {Data: []byte(`@import url("https://fonts.nabu.example/f.css");`)},
		"c/l/s/remote/mod.mjs":    {Data: []byte(`import { a } from "https://esm.nabu.example/a.js";`)},
		"c/l/s/remote/notes.txt":  {Data: []byte(`https://not.scanned.example`)},
	}
	return RenderContext{
		Source: source.Embed(tree, "content"), BundleDir: "c/l/s", LessonDir: "c/l",
		PublicRel: "content/c/l/s", Assets: sink,
	}
}

func TestRenderPlayground(t *testing.T) {
	for _, tc := range []struct {
		name, sc string
		status   ContentStatus
		want     []string // substrings of the HTML
		msg      string   // substring of an issue
		empty    bool     // renders nothing
	}{
		{name: "good src", sc: `{{< LMS t="playground" src="play/index.html" >}}`, status: StatusOK,
			want: []string{
				`<div class="lms-playground" style="--lms-pg-h:28rem">`,
				`<iframe src="/content/c/l/s/play/index.html#theme=light" title="Playground" sandbox="allow-scripts" loading="lazy" referrerpolicy="no-referrer"></iframe>`,
				`<button type="button" class="lms-pg-full" aria-label="Full screen" hidden>`,
			}},
		{name: "ratio wins over height", sc: `{{< LMS t="playground" src="play/index.html" ratio="16:9" height="10rem" >}}`,
			status: StatusOK, want: []string{`style="--lms-pg-ratio:16/9"`}},
		{name: "height", sc: `{{< LMS t="playground" src="play/index.html" height="400px" fullscreen="false" >}}`,
			status: StatusOK, want: []string{`style="--lms-pg-h:400px"`}},
		{name: "bad height", sc: `{{< LMS t="playground" src="play/index.html" height="1px;color:red" >}}`,
			status: StatusWarnings, want: []string{`style="--lms-pg-h:28rem"`}, msg: "not a CSS length"},
		{name: "url-escaped path", sc: `{{< LMS t="playground" src="play/my page.html" >}}`,
			status: StatusOK, want: []string{`src="/content/c/l/s/play/my%20page.html#theme=light"`}},
		{name: "missing src", sc: `{{< LMS t="playground" >}}`, status: StatusErrors, msg: "missing required", empty: true},
		{name: ".js src", sc: `{{< LMS t="playground" src="play/app.js" >}}`, status: StatusErrors, msg: "must be an .html page", empty: true},
		{name: "escape", sc: `{{< LMS t="playground" src="../x/index.html" >}}`, status: StatusErrors, msg: "inside the slide's bundle", empty: true},
		{name: "absolute", sc: `{{< LMS t="playground" src="/etc/index.html" >}}`, status: StatusErrors, msg: "inside the slide's bundle", empty: true},
		{name: "remote url", sc: `{{< LMS t="playground" src="https://evil.nabu.example/index.html" >}}`, status: StatusErrors, msg: "inside the slide's bundle", empty: true},
		{name: "bundle root", sc: `{{< LMS t="playground" src="root.html" >}}`, status: StatusErrors, msg: "its own folder", empty: true},
		{name: "page not in folder", sc: `{{< LMS t="playground" src="play/nope.html" >}}`, status: StatusErrors, msg: "page not found", empty: true},
		{name: "folder missing", sc: `{{< LMS t="playground" src="gone/index.html" >}}`, status: StatusErrors, msg: "folder not found", empty: true},
		{name: "remote loads", sc: `{{< LMS t="playground" src="remote/index.html" >}}`, status: StatusWarnings,
			want: []string{`<iframe src="/content/c/l/s/remote/index.html#theme=light"`},
			msg:  "remote content (remote/index.html, remote/mod.mjs, remote/style.css); it will fail offline"},
		{name: "attribute escaping", sc: `{{< LMS t="playground" src="play/index.html" title="a&lt;b> &quot;q" >}}`,
			status: StatusOK, want: []string{`title="a&amp;lt;b&gt; &amp;quot;q"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sink := &recSink{}
			out, issues, err := NewGoldmarkRenderer().Render(tc.sc, pgCtx(sink))
			if err != nil {
				t.Fatal(err)
			}
			if got := worstOf(issues); got != tc.status {
				t.Errorf("status %s, want %s; issues %+v", got, tc.status, issues)
			}
			if tc.msg != "" {
				hit := false
				for _, is := range issues {
					hit = hit || strings.Contains(is.Msg, tc.msg)
				}
				if !hit {
					t.Errorf("no issue containing %q in %+v", tc.msg, issues)
				}
			}
			for _, w := range tc.want {
				if !strings.Contains(out, w) {
					t.Errorf("missing %s in:\n%s", w, out)
				}
			}
			if tc.empty && (strings.Contains(out, "lms-playground") || strings.Contains(out, "<lms ")) {
				t.Errorf("want nothing rendered, got:\n%s", out)
			}
			if strings.Contains(out, "allow-same-origin") {
				t.Errorf("playground must never be same-origin:\n%s", out)
			}
		})
	}
}

// The whole folder is copied, and nothing outside it.
func TestRenderPlaygroundCopiesFolder(t *testing.T) {
	sink := &recSink{}
	if _, _, err := NewGoldmarkRenderer().Render(`{{< LMS t="playground" src="play/index.html" >}}`, pgCtx(sink)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"content/c/l/s/play/index.html", "content/c/l/s/play/app.js", "content/c/l/s/play/my page.html"} {
		if _, ok := sink.copied[want]; !ok {
			t.Errorf("not copied: %s (got %v)", want, sink.copied)
		}
	}
	if len(sink.copied) != 3 {
		t.Errorf("copied %d files, want 3: %v", len(sink.copied), sink.copied)
	}
}

// A shortcode inside a code span is documentation: no copy, no iframe.
func TestRenderPlaygroundInCodeIsLiteral(t *testing.T) {
	sink := &recSink{}
	out, issues, _ := NewGoldmarkRenderer().Render("`{{< LMS t=\"playground\" src=\"play/index.html\" >}}`", pgCtx(sink))
	if strings.Contains(out, "<iframe") || len(sink.copied) != 0 || len(issues) != 0 {
		t.Errorf("code span rendered a playground: %s %v %+v", out, sink.copied, issues)
	}
}

package content

import (
	"fmt"
	"mime"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/mrmxf/nabu/internal/source"
)

// playTree is a leaf bundle with a playground folder, a dot-folder and a dot-file
// that must not be copied, and a sibling file outside the folder.
func playTree() fstest.MapFS {
	return fstest.MapFS{
		"c/l/s/index.md":               {Data: []byte("x")},
		"c/l/s/notes.txt":              {Data: []byte("not in play/")},
		"c/l/s/play/index.html":        {Data: []byte("<p>hi</p>")},
		"c/l/s/play/app.js":            {Data: []byte("1")},
		"c/l/s/play/css/site.css":      {Data: []byte("a{}")},
		"c/l/s/play/fonts/f.woff2":     {Data: []byte("w")},
		"c/l/s/play/.DS_Store":         {Data: []byte("junk")},
		"c/l/s/play/.git/config":       {Data: []byte("junk")},
		"c/l/s/play/deep/er/data.json": {Data: []byte("{}")},
	}
}

func TestCopyBundleDirCopiesFolder(t *testing.T) {
	sink := &recSink{}
	refs, issues := copyBundleDir(source.Embed(playTree(), "content"), "c/l/s", "content/c/l/s", "play", sink)
	if len(issues) != 0 {
		t.Fatalf("issues = %+v", issues)
	}
	var got []string
	for k := range sink.copied {
		got = append(got, k)
	}
	sort.Strings(got)
	want := []string{
		"content/c/l/s/play/app.js",
		"content/c/l/s/play/css/site.css",
		"content/c/l/s/play/deep/er/data.json",
		"content/c/l/s/play/fonts/f.woff2",
		"content/c/l/s/play/index.html",
	}
	if len(refs) != len(want) || strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("copied %d:\n%s\nwant:\n%s", len(refs), strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestCopyBundleDirRejects(t *testing.T) {
	tree := source.Embed(playTree(), "content")
	for _, tc := range []struct{ dir, msg string }{
		{"..", "must be a sub-folder"},
		{"../other", "must be a sub-folder"},
		{"play/../../x", "must be a sub-folder"},
		{"/etc", "must be a sub-folder"},
		{".", "must be a sub-folder"}, // the bundle root holds the slide itself
		{"nope", "folder not found"},
		{"notes.txt", "folder not found"}, // a file, not a folder
	} {
		sink := &recSink{}
		refs, issues := copyBundleDir(tree, "c/l/s", "content/c/l/s", tc.dir, sink)
		if n := len(refs); n != 0 || len(sink.copied) != 0 {
			t.Errorf("%q: copied %d files, want none", tc.dir, len(refs))
		}
		if len(issues) != 1 || issues[0].Level != StatusErrors || !strings.Contains(issues[0].Msg, tc.msg) {
			t.Errorf("%q: issues = %+v, want one ERROR containing %q", tc.dir, issues, tc.msg)
		}
	}
}

func TestCopyBundleDirCaps(t *testing.T) {
	many := fstest.MapFS{}
	for i := 0; i <= bundleDirMaxFiles; i++ {
		many[fmt.Sprintf("s/play/f%03d.js", i)] = &fstest.MapFile{Data: []byte("1")}
	}
	big := fstest.MapFS{
		"s/play/index.html": {Data: []byte("x")},
		"s/play/huge.wasm":  {Data: make([]byte, bundleDirMaxBytes)},
	}
	atCap := fstest.MapFS{}
	for i := 0; i < bundleDirMaxFiles; i++ {
		atCap[fmt.Sprintf("s/play/f%03d.js", i)] = &fstest.MapFile{Data: []byte("1")}
	}
	for name, tc := range map[string]struct {
		fs      fstest.MapFS
		wantErr bool
	}{
		"too many files": {many, true},
		"too many bytes": {big, true},
		"at the cap":     {atCap, false},
	} {
		sink := &recSink{}
		refs, issues := copyBundleDir(source.Embed(tc.fs, "content"), "s", "content/s", "play", sink)
		n := len(refs)
		if tc.wantErr {
			if n != 0 || len(sink.copied) != 0 || len(issues) != 1 || !strings.Contains(issues[0].Msg, "too big") {
				t.Errorf("%s: n=%d copied=%d issues=%+v, want nothing copied and one 'too big' ERROR",
					name, n, len(sink.copied), issues)
			}
			continue
		}
		if n != bundleDirMaxFiles || len(issues) != 0 {
			t.Errorf("%s: n=%d issues=%+v, want %d and none", name, n, issues, bundleDirMaxFiles)
		}
	}
}

// A nil sink lists and validates without copying (no panic, no issues).
func TestCopyBundleDirNilSink(t *testing.T) {
	if refs, issues := copyBundleDir(source.Embed(playTree(), "content"), "c/l/s", "content/c/l/s", "play", nil); len(refs) != 5 || len(issues) != 0 {
		t.Errorf("nil sink: refs=%v issues=%+v", refs, issues)
	}
}

// nabu serve types files by extension; the deployed container has no
// /etc/mime.types, so the playground types must come from our own table.
func TestBundleContentTypes(t *testing.T) {
	for ext, want := range map[string]string{
		".html": "text/html", ".js": "text/javascript", ".mjs": "text/javascript",
		".css": "text/css", ".json": "application/json", ".wasm": "application/wasm",
		".svg": "image/svg+xml", ".png": "image/png", ".webp": "image/webp",
		".woff2": "font/woff2",
	} {
		if got := mime.TypeByExtension(ext); !strings.HasPrefix(got, want) {
			t.Errorf("%s served as %q, want %s", ext, got, want)
		}
	}
}

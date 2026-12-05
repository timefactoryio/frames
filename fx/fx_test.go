package fx

import (
	"mime"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/timefactoryio/frames/zero"
	"github.com/timefactoryio/pathless"
)

func TestTemplatesRegisterFramesAndAssets(t *testing.T) {
	dir := t.TempDir()
	logo := filepath.Join(dir, "logo.png")
	if err := os.WriteFile(logo, []byte("image data"), 0600); err != nil {
		t.Fatal(err)
	}
	text := filepath.Join(dir, "text.md")
	if err := os.WriteFile(text, []byte("# Heading"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	p := pathless.NewPathless()
	f := NewFx(p)
	if err := f.Home(logo, "Welcome <em>home</em>"); err != nil {
		t.Fatal(err)
	}
	if err := f.Text(text); err != nil {
		t.Fatal(err)
	}
	if err := f.Slides(dir); err != nil {
		t.Fatal(err)
	}
	if err := f.Keyboard(); err != nil {
		t.Fatal(err)
	}
	frames := p.Frames()
	if len(frames) != 4 {
		t.Fatalf("expected four frames, got %d", len(frames))
	}
	for i, name := range []string{"home.html", "text.html", "slides.html", "keyboard.html"} {
		tag := "frame"
		if name == "keyboard.html" {
			tag = "panel"
		}
		typ, _, err := mime.ParseMediaType(frames[i].Meta["type"])
		if err != nil || typ != "text/html" || frames[i].Meta["name"] != name ||
			frames[i].Meta["tag"] != tag || len(frames[i].Data) == 0 {
			t.Errorf("frame %d: unexpected metadata or empty HTML", i)
		}
		if strings.Contains(string(frames[i].Data), "{{") {
			t.Errorf("frame %d: template was not fully rendered", i)
		}
		for key := range frames[i].Meta {
			if strings.HasPrefix(key, ".") {
				t.Errorf("frame %d: render-only metadata %q was retained", i, key)
			}
		}
	}
	if !strings.Contains(string(frames[0].Data), "<h1>Welcome <em>home</em></h1>") ||
		!strings.Contains(string(frames[0].Data), `<img data-src="logo.png" alt="logo">`) {
		t.Error("home heading or logo was not rendered correctly")
	}
	if !strings.Contains(string(frames[1].Data), `<h1 id="heading">Heading</h1>`) {
		t.Errorf("markdown was not rendered: %.200s", frames[1].Data)
	}
	output := p.Output()
	if len(output) != 2 {
		t.Fatalf("expected logo and slides collections, got %d", len(output))
	}
	if output[0][0].Meta["name"] != "logo.png" || string(output[0][0].Data) != "image data" {
		t.Error("local logo was not published")
	}
	if output[1][0].Meta["name"] != filepath.Base(dir) ||
		!strings.Contains(string(frames[2].Data), `prefix = `+strconv.Quote(filepath.Base(dir))+`;`) {
		t.Error("slides must reference the published collection name")
	}

	keyboard, err := zero.Templates.ReadFile("panel/keyboard.html")
	if err != nil {
		t.Fatal(err)
	}
	if string(frames[3].Data) != string(keyboard) {
		t.Error("keyboard HTML was changed")
	}
}

func TestBuildersReturnInputErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	for _, name := range []string{"home", "text", "slides"} {
		t.Run(name, func(t *testing.T) {
			p := pathless.NewPathless()
			f := NewFx(p)
			var err error
			switch name {
			case "home":
				err = f.Home(missing, "Welcome")
			case "text":
				err = f.Text(missing)
			case "slides":
				err = f.Slides(missing)
			}
			if err == nil {
				t.Fatal("expected input error")
			}
			if len(p.Frames()) != 0 || len(p.Output()) != 0 {
				t.Fatal("failed builders must not register frames or output")
			}
		})
	}
}

func TestHomeEmbedsSVG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logo.svg")
	const svg = `<svg xmlns="http://www.w3.org/2000/svg"><circle r="1"/></svg>`
	if err := os.WriteFile(path, []byte(svg), 0600); err != nil {
		t.Fatal(err)
	}
	p := pathless.NewPathless()
	if err := NewFx(p).Home(path, "Welcome"); err != nil {
		t.Fatal(err)
	}
	frames := p.Frames()
	if !strings.Contains(string(frames[0].Data), `<div class="logo">`+svg+`</div>`) {
		t.Fatal("SVG must be embedded verbatim")
	}
	if len(p.Output()) != 0 {
		t.Fatal("inline SVG does not need a public collection")
	}
}

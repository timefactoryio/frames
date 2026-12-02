package fx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	p := pathless.NewPathless()
	f := NewFx(p)
	f.Home(logo, "Welcome")
	f.Text(text)
	f.Slides(dir)
	f.Keyboard()

	frames := p.Frames()
	if len(frames) != 4 {
		t.Fatalf("expected four frames, got %d", len(frames))
	}
	for i, tag := range []string{"frame", "frame", "frame", "panel"} {
		if frames[i].Meta["tag"] != tag || frames[i].Meta["type"] != "text/html" || len(frames[i].Data) == 0 {
			t.Errorf("frame %d: unexpected metadata or empty HTML", i)
		}
	}
	if !strings.Contains(string(frames[0].Data), "<h1>Welcome</h1>") {
		t.Error("home heading was not rendered")
	}
	if !strings.Contains(string(frames[1].Data), "<h1>Heading</h1>") {
		t.Error("markdown was not rendered")
	}
	output := p.Output()
	if len(output) != 2 {
		t.Fatalf("expected logo and slides collections, got %d", len(output))
	}
	if output[0][0].Meta["name"] != "logo.png" || string(output[0][0].Data) != "image data" {
		t.Error("local logo was not published")
	}
	if output[1][0].Meta["name"] != filepath.Base(dir) ||
		!strings.Contains(string(frames[2].Data), filepath.Base(dir)) {
		t.Error("slides must reference the published collection name")
	}
}

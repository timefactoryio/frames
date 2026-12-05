package fx

import (
	"bytes"
	"fmt"
	"html"
	"mime"
	"path/filepath"
	"strconv"
	"strings"

	templates "github.com/timefactoryio/frames/zero"
	"github.com/timefactoryio/markdown"
	"github.com/timefactoryio/pathless"
)

type Fx struct {
	pathless *pathless.Pathless
}

func NewFx(p *pathless.Pathless) *Fx {
	return &Fx{pathless: p}
}

func (f *Fx) Home(logo, heading string) error {
	frame, err := templates.Frame("frame/home.html")
	if err != nil {
		return err
	}
	markup, err := f.logo(logo)
	if err != nil {
		return err
	}
	frame.Meta[".logo"] = markup
	frame.Meta[".heading"] = heading
	f.pathless.Frames(frame)
	return nil
}

func (f *Fx) logo(path string) (string, error) {
	remote := strings.HasPrefix(path, "http://") ||
		strings.HasPrefix(path, "https://")
	ext := filepath.Ext(path)
	alt := strings.TrimSuffix(filepath.Base(path), ext)

	if remote && !strings.EqualFold(ext, ".svg") {
		return fmt.Sprintf(
			`<img src="%s" alt="%s">`,
			html.EscapeString(path),
			html.EscapeString(alt),
		), nil
	}
	entries, err := f.pathless.Input(path)
	if err != nil {
		return "", err
	}
	if len(entries) != 1 {
		return "", fmt.Errorf("logo %q: expected one entry, got %d", path, len(entries))
	}
	if typ, _, err := mime.ParseMediaType(entries[0].Meta["type"]); err == nil && typ == "image/svg+xml" {
		return string(entries[0].Data), nil
	}
	if !remote {
		f.pathless.Output(entries)
		return fmt.Sprintf(
			`<img data-src="%s" alt="%s">`,
			html.EscapeString(entries[0].Meta["name"]),
			html.EscapeString(alt),
		), nil
	}

	return fmt.Sprintf(
		`<img src="%s" alt="%s">`,
		html.EscapeString(path),
		html.EscapeString(alt),
	), nil
}

func (f *Fx) Text(path string) error {
	frame, err := templates.Frame("frame/text.html")
	if err != nil {
		return err
	}
	text, err := f.pathless.Input(path)
	if err != nil {
		return err
	}
	if len(text) != 1 {
		return fmt.Errorf("text %q: expected one entry, got %d", path, len(text))
	}
	var md bytes.Buffer
	if err := markdown.New("").Convert(text[0].Data, &md); err != nil {
		return err
	}
	frame.Meta[".markdown"] = md.String()
	f.pathless.Frames(frame)
	return nil
}

func (f *Fx) Slides(dir string) error {
	frame, err := templates.Frame("frame/slides.html")
	if err != nil {
		return err
	}
	entries, err := f.pathless.Input(dir)
	if err != nil {
		return err
	}
	f.pathless.Output(entries)
	frame.Meta[".prefix"] = strconv.Quote(entries[0].Meta["name"])
	f.pathless.Frames(frame)
	return nil
}

// Keyboard builds the default keyboard panel frame from Zero's embedded panel HTML.
func (f *Fx) Keyboard() error {
	frame, err := templates.Frame("panel/keyboard.html")
	if err != nil {
		return err
	}
	frame.Meta["tag"] = "panel"
	f.pathless.Frames(frame)
	return nil
}

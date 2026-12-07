package fx

import (
	"bytes"
	"fmt"
	"html"
	"mime"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/timefactoryio/frames/zero"
	"github.com/timefactoryio/markdown"
	"github.com/timefactoryio/pathless"
)

type Fx struct {
	*pathless.Pathless
}

func NewFx(p *pathless.Pathless) *Fx {
	return &Fx{Pathless: p}
}

func (f *Fx) Home(logo, heading string) error {
	frame, err := zero.Frame("frame/home.html")
	if err != nil {
		return err
	}
	markup, err := f.logo(logo)
	if err != nil {
		return err
	}
	frame.Meta[".logo"] = markup
	frame.Meta[".heading"] = heading
	f.Frames(frame)
	return nil
}

func (f *Fx) logo(path string) (string, error) {
	remote := strings.HasPrefix(path, "http://") ||
		strings.HasPrefix(path, "https://")
	ext := filepath.Ext(path)
	alt := strings.TrimSuffix(filepath.Base(path), ext)
	attr := "src"

	if !remote || strings.EqualFold(ext, ".svg") {
		entries, err := f.Input(path)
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
			f.Output(entries)
			attr, path = "data-src", entries[0].Meta["name"]
		}
	}

	return fmt.Sprintf(
		`<img %s="%s" alt="%s">`,
		attr,
		html.EscapeString(path),
		html.EscapeString(alt),
	), nil
}

func (f *Fx) Text(path string) error {
	frame, err := zero.Frame("frame/text.html")
	if err != nil {
		return err
	}
	text, err := f.Input(path)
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
	f.Frames(frame)
	return nil
}

func (f *Fx) Slides(dir string) error {
	frame, err := zero.Frame("frame/slides.html")
	if err != nil {
		return err
	}
	entries, err := f.Input(dir)
	if err != nil {
		return err
	}
	f.Output(entries)
	frame.Meta[".prefix"] = strconv.Quote(entries[0].Meta["name"])
	f.Frames(frame)
	return nil
}

// Keyboard builds the default keyboard panel frame from Zero's embedded panel HTML.
func (f *Fx) Keyboard() error {
	frame, err := zero.Frame("panel/keyboard.html")
	if err != nil {
		return err
	}
	frame.Meta["tag"] = "panel"
	f.Frames(frame)
	return nil
}

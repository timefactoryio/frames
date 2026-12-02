package fx

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"path/filepath"
	"strings"

	"github.com/timefactoryio/frames/zero/frame"
	"github.com/timefactoryio/frames/zero/panel"
	"github.com/timefactoryio/markdown"
	"github.com/timefactoryio/pathless"
	"github.com/timefactoryio/pathless/zero"
)

type Fx struct {
	pathless *pathless.Pathless
	frame    *frame.Frames
	panel    *panel.Panels
}

func NewFx(p *pathless.Pathless) *Fx {
	return &Fx{
		pathless: p,
		frame:    frame.NewFrames(),
		panel:    panel.NewPanels(),
	}
}

func (f *Fx) Home(logo, heading string) {
	tmpl := template.Must(template.New("home").Parse(f.frame.Home))
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, map[string]any{
		"LOGO":    f.logo(logo),
		"HEADING": heading,
	}); err != nil {
		panic(err)
	}
	f.pathless.Frames(&zero.One{Meta: map[string]string{"type": "text/html", "tag": "frame"}, Data: buf.Bytes()})
}

func (f *Fx) logo(path string) template.HTML {
	remote := strings.HasPrefix(path, "http://") ||
		strings.HasPrefix(path, "https://")
	ext := filepath.Ext(path)
	alt := strings.TrimSuffix(filepath.Base(path), ext)

	if strings.EqualFold(ext, ".svg") {
		if entries, err := f.pathless.Input(path); err == nil && len(entries) == 1 &&
			entries[0].Meta["type"] == "image/svg+xml" {
			return template.HTML(string(entries[0].Data))
		}
	}

	if !remote {
		if entries, err := f.pathless.Input(path); err == nil && len(entries) == 1 {
			f.pathless.Output(entries)
			name := entries[0].Meta["name"]
			return template.HTML(fmt.Sprintf(
				`<img data-src="%s" alt="%s">`,
				html.EscapeString(name),
				html.EscapeString(alt),
			))
		}
	}

	return template.HTML(fmt.Sprintf(
		`<img src="%s" alt="%s">`,
		html.EscapeString(path),
		html.EscapeString(alt),
	))
}

func (f *Fx) Text(path string) {
	text, err := f.pathless.Input(path)
	if err != nil {
		panic(err)
	}
	if len(text) != 1 {
		panic(fmt.Errorf("text %q: expected one entry, got %d", path, len(text)))
	}
	var md bytes.Buffer
	if err := markdown.New("").Convert(text[0].Data, &md); err != nil {
		panic(err)
	}
	tmpl := template.Must(template.New("text").Parse(f.frame.Text))
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, map[string]any{
		"MARKDOWN": template.HTML(md.String()),
	}); err != nil {
		panic(err)
	}
	f.pathless.Frames(&zero.One{Meta: map[string]string{"type": "text/html", "tag": "frame"}, Data: buf.Bytes()})
}

func (f *Fx) Slides(dir string) {
	entries, err := f.pathless.Input(dir)
	if err != nil {
		panic(err)
	}
	f.pathless.Output(entries)
	base := entries[0].Meta["name"]
	tmpl := template.Must(template.New("slides").Parse(f.frame.Slides))
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, map[string]string{"PREFIX": base}); err != nil {
		panic(err)
	}
	f.pathless.Frames(&zero.One{Meta: map[string]string{"type": "text/html", "tag": "frame"}, Data: buf.Bytes()})
}

// Keyboard builds the default keyboard panel frame from Zero's embedded panel HTML.
func (f *Fx) Keyboard() {
	f.pathless.Frames(&zero.One{Meta: map[string]string{"type": "text/html", "tag": "panel"}, Data: []byte(f.panel.Keyboard)})
}

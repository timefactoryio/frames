package text

import (
	"bytes"
	_ "embed"
	"html/template"
	"log"
	"strings"

	"github.com/timefactoryio/fx"
	"github.com/timefactoryio/markdown"
)

//go:embed text.html
var textHTML string

func Register(f fx.Fx, path string) {
	entries := f.Input(path)
	if len(entries) != 1 {
		log.Fatalf("text %q: expected one entry, got %d", path, len(entries))
	}
	var md bytes.Buffer
	if err := markdown.New("").Convert(entries[0].Data, &md); err != nil {
		log.Fatalf("convert markdown %q: %v", path, err)
	}
	tmpl, err := template.New("text.html").Parse(textHTML)
	if err != nil {
		log.Fatalf("parse text.html: %v", err)
	}
	var html strings.Builder
	if err := tmpl.Execute(&html, template.HTML(md.String())); err != nil {
		log.Fatalf("render text.html: %v", err)
	}
	f.Frame(html.String())
}

package home

import (
	_ "embed"
	"fmt"
	"html"
	"html/template"
	"log"
	"mime"
	"path/filepath"
	"strings"

	"github.com/timefactoryio/fx"
)

//go:embed home.html
var homeHTML string

func Register(f fx.Fx, logo, heading string) {
	markup := logoMarkup(f, logo)
	tmpl, err := template.New("home.html").Parse(homeHTML)
	if err != nil {
		log.Fatalf("parse home.html: %v", err)
	}
	data := struct {
		Logo    template.HTML
		Heading string
	}{Logo: template.HTML(markup), Heading: heading}
	var html strings.Builder
	if err := tmpl.Execute(&html, data); err != nil {
		log.Fatalf("render home.html: %v", err)
	}
	f.Frame(html.String())
}

func logoMarkup(f fx.Fx, path string) string {
	remote := strings.HasPrefix(path, "http://") ||
		strings.HasPrefix(path, "https://")
	ext := filepath.Ext(path)
	alt := strings.TrimSuffix(filepath.Base(path), ext)
	attr := "src"

	if !remote || strings.EqualFold(ext, ".svg") {
		entries := f.Input(path)
		if len(entries) != 1 {
			log.Fatalf("home logo %q: expected one entry, got %d", path, len(entries))
		}
		if typ, _, err := mime.ParseMediaType(entries[0].Meta["type"]); err == nil && typ == "image/svg+xml" {
			return string(entries[0].Data)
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
	)
}

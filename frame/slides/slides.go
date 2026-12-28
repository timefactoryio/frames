package slides

import (
	_ "embed"
	"html/template"
	"log"
	"strings"

	"github.com/timefactoryio/fx"
)

//go:embed slides.html
var slidesHTML string

func Register(f fx.Fx, source string) {
	deck := f.Input(source)
	if len(deck) == 0 || deck[0] == nil || deck[0].Meta["name"] == "" {
		log.Fatalf("slides %q: expected a named collection", source)
	}

	tmpl, err := template.New("slides.html").Parse(slidesHTML)
	if err != nil {
		log.Fatalf("parse slides.html: %v", err)
	}
	var html strings.Builder
	if err := tmpl.Execute(&html, deck[0].Meta["name"]); err != nil {
		log.Fatalf("render slides.html: %v", err)
	}
	f.Output(deck)
	f.Frame(html.String())
}

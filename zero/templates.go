package zero

import (
	"embed"
	"fmt"
	"path"

	"github.com/timefactoryio/pathless/zero"
)

//go:embed frame/home.html frame/text.html frame/slides.html panel/keyboard.html
var Templates embed.FS

func Frame(name string) (*zero.One, error) {
	data, err := Templates.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("frame %q: %w", name, err)
	}
	return &zero.One{
		Meta: map[string]string{
			"name": path.Base(name),
			"type": "text/html",
			"tag":  "frame",
		},
		Data: data,
	}, nil
}

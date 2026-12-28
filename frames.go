// Package frames provides ready-to-register HTML templates for Pathless.
package frames

import (
	"github.com/timefactoryio/frames/frame/home"
	"github.com/timefactoryio/frames/frame/slides"
	"github.com/timefactoryio/frames/frame/text"
	"github.com/timefactoryio/frames/panel/keyboard"
	"github.com/timefactoryio/fx"
)

// Frames registers templates on a bound FX fx. Calls determine navigation
// order within frames and panels. Registration failures are logged and exit the
// process.
type Frames interface {
	// Home registers a landing frame with a logo from a file or URL and a heading.
	Home(logo, heading string)

	// Text registers a frame rendered from a Markdown file or URL.
	Text(path string)

	// Slides publishes a deck from a local directory or a saved FX payload URL.
	Slides(source string)

	// Keyboard registers the keyboard controls as a panel.
	Keyboard()
}

type frames struct {
	fx *fx.Fx
}

// New binds the template catalog to fx without registering any entries.
func New(fx *fx.Fx) Frames {
	return &frames{fx: fx}
}

func (f *frames) Home(logo, heading string) {
	home.Register(*f.fx, logo, heading)
}

func (f *frames) Text(path string) {
	text.Register(*f.fx, path)
}

func (f *frames) Slides(source string) {
	slides.Register(*f.fx, source)
}

func (f *frames) Keyboard() {
	keyboard.Register(*f.fx)
}

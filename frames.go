package frames

import (
	"github.com/timefactoryio/frames/fx"
	"github.com/timefactoryio/pathless"
)

type Frames struct {
	*pathless.Pathless
	*fx.Fx
}

func NewFrames(p *pathless.Pathless) *Frames {
	return &Frames{
		Pathless: p,
		Fx:       fx.NewFx(p),
	}
}

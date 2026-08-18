package frames

import (
	"github.com/timefactoryio/frames/fx"
	"github.com/timefactoryio/pathless"
)

type Frames struct {
	*fx.Fx
}

func NewFrames(p *pathless.Pathless) *Frames {
	return &Frames{
		Fx: fx.NewFx(p),
	}
}

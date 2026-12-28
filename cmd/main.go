package main

import (
	"github.com/timefactoryio/frames"
	"github.com/timefactoryio/fx"
)

func main() {
	zero := fx.NewFx("https://pathless.trex-kardashev.ts.net")
	one := frames.New(zero)
	one.Home("https://zero.s3.timefactory.io/timefactory.svg", "the point of origin")
	one.Text("https://raw.githubusercontent.com/timefactoryio/pathless/refs/heads/main/README.md")
	one.Slides("https://zero.s3.timefactory.io/slides")
	one.Keyboard()
	zero.Start()
}

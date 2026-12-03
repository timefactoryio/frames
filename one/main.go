package main

import (
	"github.com/timefactoryio/frames"
	"github.com/timefactoryio/pathless"
)

func main() {
	pathless := pathless.NewPathless()
	f := frames.NewFrames(pathless)
	f.Home("https://zero.s3.timefactory.io/timefactory.svg", "the point of origin")
	f.Text("../../pathless/README.md")
	f.Text("../../pathless/define.md")
	f.Text("../../pathless/mechanics.md")
	f.Slides("../../origin/slides")
	// f.Slides("https://zero.s3.timefactory.io/slides")
	// f.Keyboard()
	f.Start()
}

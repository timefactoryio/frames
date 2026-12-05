package main

import (
	"log"

	"github.com/timefactoryio/frames"
	"github.com/timefactoryio/pathless"
)

func main() {
	pathless := pathless.NewPathless()
	f := frames.NewFrames(pathless)
	if err := f.Home("https://zero.s3.timefactory.io/timefactory.svg", "the point of origin"); err != nil {
		log.Fatal(err)
	}
	for _, path := range []string{"../../pathless/README.md", "../../pathless/define.md", "../../pathless/mechanics.md"} {
		if err := f.Text(path); err != nil {
			log.Fatal(err)
		}
	}
	if err := f.Slides("../../origin/slides"); err != nil {
		log.Fatal(err)
	}
	// f.Slides("https://zero.s3.timefactory.io/slides")
	// f.Keyboard()
	f.Start()
}

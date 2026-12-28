package keyboard

import (
	_ "embed"

	"github.com/timefactoryio/fx"
)

//go:embed keyboard.html
var keyboardHTML string

func Register(f fx.Fx) {
	f.Panel(keyboardHTML)
}

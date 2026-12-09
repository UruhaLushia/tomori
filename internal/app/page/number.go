package page

import (
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
)

type numberSetting struct{}

func (n *numberSetting) input(value *ui.Signal[int], lo, hi, step int, save func()) {
	kit.NumberField(value, lo, hi, step, "", "", save)
}

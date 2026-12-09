package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/locales"
)

func DialogHeader(title string, close func(), leading ...func()) ui.Element {
	var button ui.Element
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		for _, build := range leading {
			if build != nil {
				build()
			}
		}
		Line(title, Heading).Style(s.Grow(1)).ContentTransition(ValueMotion)
		button = IconButton(Close, false, close).Style(s.Width(28), s.Height(28)).Label(locales.Close()).Tooltip(locales.Close())
	})
	return button
}

func DialogFooter(build func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Justify(s.End), s.NoShrink(true)).Children(build)
}

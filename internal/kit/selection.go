package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func SelectionBox[S, M ui.BoolValue](selected S, mixed M, label string, change func()) ui.Element {
	box := ui.ButtonBase().Group().
		Style(s.Width(24), s.Height(24), s.Radius(RadiusS)).
		Role(ui.RoleCheckBox).Checked(selected).AccessMixed(mixed).Label(label).OnClick(change)
	isSelected, selReactive := boolReader(selected)
	isMixed, mixReactive := boolReader(mixed)
	onStyle := s.Of(
		s.Background(Accent),
		s.BorderColor(s.Transparent),
		s.GroupHover(s.BorderColor(s.Transparent)),
	)
	var onAttr s.Attr
	if selReactive || mixReactive {
		onAttr = s.When(func() bool { return isSelected() || isMixed() }, onStyle)
	} else if isSelected() || isMixed() {
		onAttr = onStyle
	}
	box.Children(func() {
		ui.Box().Style(
			s.Width(16), s.Height(16), s.Radius(RadiusS), s.Align(s.Center), s.Justify(s.Center),
			s.Background(Surface), s.BorderWidth(1),
			s.BorderColor(func() s.Color {
				t := ui.Current().Theme()
				return t.Resolve(LineColor).Mix(t.Resolve(Muted), .35)
			}),
			s.GroupHover(s.BorderColor(Accent)),
			onAttr,
		).Children(func() {
			ui.Show(mixed, func() {
				ui.Icon(Minus).Style(s.FontSize(IconPx(12)), s.TextColor(AccentInk))
			}, func() {
				ui.Show(selected, func() {
					ui.Icon(Check).Style(s.FontSize(IconPx(12)), s.TextColor(AccentInk))
				})
			})
		})
	})
	return box
}

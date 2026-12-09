package kit

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var AccentPresets = []string{"#397ef5", "#9959df", "#dc6a9c", "#d18c42", "#4d9a79"}

func ColorSwatch[B ui.BoolValue](color style.Color, selected B, click func()) ui.Element {
	el := ui.ButtonBase().FocusRing(false).
		Style(style.Width(20), style.Height(20), style.NoShrink(true), style.Radius(RadiusFull), style.Background(color)).
		OnClick(click).Label(HexColor(color))
	var isSelected bool
	if read, reactive := boolReader(selected); reactive {
		ui.Effect(func() {
			isSelected = read()
			el.Repaint()
		})
	} else {
		isSelected = read()
	}
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if isSelected || el.FocusVisible() {
			p.Border(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}, Surface, 2, RadiusFull)
			p.Border(ui.Rect{X: r.X - 4, Y: r.Y - 4, W: r.W + 8, H: r.H + 8}, color, 2, RadiusFull)
		}
	})
	return el
}

func HexColor(c style.Color) string {
	if c.Themed() {
		c = PeekTheme().Resolve(c)
	}
	if c.A != 255 {
		return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
	}
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// APCA-W3 0.1.9.
func apcaY(c style.Color) float64 {
	linear := func(v uint8) float64 { return math.Pow(float64(v)/255, 2.4) }
	y := 0.2126729*linear(c.R) + 0.7151522*linear(c.G) + 0.0721750*linear(c.B)
	if y < 0.022 {
		y += math.Pow(0.022-y, 1.414)
	}
	return y
}

func apcaLc(text, background style.Color) float64 {
	yt, yb := apcaY(text), apcaY(background)
	if math.Abs(yb-yt) < 0.0005 {
		return 0
	}
	if yb > yt {
		s := (math.Pow(yb, 0.56) - math.Pow(yt, 0.57)) * 1.14
		if s < 0.1 {
			return 0
		}
		return (s - 0.027) * 100
	}
	s := (math.Pow(yb, 0.65) - math.Pow(yt, 0.62)) * 1.14
	if s > -0.1 {
		return 0
	}
	return (s + 0.027) * 100
}

var inkWhite, inkDark = style.Hex("#ffffff"), style.Hex("#211c16")

func accentInk(background style.Color) style.Color {
	if math.Abs(apcaLc(inkWhite, background)) >= math.Abs(apcaLc(inkDark, background)) {
		return inkWhite
	}
	return inkDark
}

func accentText(accent, surface, text style.Color) style.Color {
	for i := 0; i <= 10; i++ {
		color := accent.Mix(text, float32(i)/10)
		if math.Abs(apcaLc(color, surface)) >= 50 {
			return color
		}
	}
	return text
}

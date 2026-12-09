package kit

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
)

var (
	ScaleVersion  = ui.NewSignal(0)
	fontScale     = float32(1)
	scaleOverride float32
	scaleReflow   bool
)

func SetFontScale(percent int) {
	if percent == 0 {
		percent = 100
	}
	s := float32(max(75, min(config.MaxFontScale, percent))) / 100
	if fontScale != s {
		fontScale = s
		ScaleVersion.Update(func(v int) int { return v + 1 })
		refreshTheme()
	}
}

func WithFontScale(percent int, build func()) {
	if percent == 0 {
		percent = 100
	}
	previous := scaleOverride
	scaleOverride = float32(max(75, min(config.MaxFontScale, percent))) / 100
	defer func() { scaleOverride = previous }()
	build()
}

func activeFontScale() float32 {
	if scaleOverride > 0 {
		return scaleOverride
	}
	return fontScale
}

func LayoutAnimation(animation ui.Animation) ui.Animation {
	return animation
}

func round(v float32) float32                         { return float32(math.Round(float64(v))) }
func textSize(base float32) float32                   { return max(9, base*activeFontScale()) }
func FontPx(style TextStyle) float32                  { return textSize(styleSize(style)) }
func fontPxAt(style TextStyle, scale float32) float32 { return max(9, styleSize(style)*scale) }
func baseLine(style TextStyle) float32 {
	switch style {
	case Caption, SectionText:
		return 16
	case Heading:
		return 24
	default:
		return 20
	}
}
func LinePx(style TextStyle) float32 {
	return round(max(baseLine(style), FontPx(style)*1.2))
}
func linePxAt(style TextStyle, scale float32) float32 {
	return round(max(baseLine(style), fontPxAt(style, scale)*1.2))
}
func H(base float32, styles ...TextStyle) float32 {
	height := base
	for _, style := range styles {
		height += max(0, LinePx(style)-baseLine(style))
	}
	return round(height)
}
func scaledHeight(base float32, styles ...TextStyle) s.Attr {
	if scaleOverride > 0 {
		return s.Height(H(base, styles...))
	}
	return s.Height(func() s.Length {
		ScaleVersion.Get()
		return s.Px(H(base, styles...))
	})
}
func W(base float32) float32 { return base }

// Deprecated: icons no longer follow font size (T-F-6); remove next version.
func IconPx(base float32) float32 { return base }
func ControlH() float32           { return H(32, Body) }
func TabH() float32               { return H(28, Body) }
func RowSingleH() float32         { return H(40, Strong) }
func RowDoubleH() float32         { return H(48, Strong, Caption) }
func CellH() float32              { return H(120, Strong, Caption) }

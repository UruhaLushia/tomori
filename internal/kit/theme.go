package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
)

var (
	Window        = s.LightDark(s.Hex("#f1ede6"), s.Hex("#15110f"))
	Canvas        = s.Palette.Background
	Surface       = s.Palette.Surface
	SurfaceHi     = s.Palette.SurfaceHover
	LineColor     = s.Palette.Border
	Text          = s.Palette.Text
	Muted         = s.Palette.TextMuted
	Accent        = s.Palette.Accent
	AccentHi      = s.Palette.AccentHover
	Green         = s.Palette.Success
	Red           = s.Palette.Danger
	Warning       = s.Palette.Warning
	AccentInk     = s.Palette.AccentText
	AccentText    = s.Palette.BorderStrong
	WarningSoft   = s.Palette.Warning.Alpha(.16)
	ChartMuted    = s.LightDark(s.Hex("#8b8177").Alpha(.35), s.Hex("#9b8d7f").Alpha(.35))
	ProgressMuted = s.LightDark(s.Hex("#8b8177").Alpha(.65), s.Hex("#9b8d7f").Alpha(.65))
	// Deprecated: use Accent for progress indicators.
	LaunchProgress = s.Palette.AccentText.Alpha(.35)

	LineSoft               = s.LightDark(s.RGBA(0, 0, 0, 0.06), s.RGBA(255, 255, 255, 0.07))
	Shadow                 = s.LightDark(s.RGBA(64, 45, 26, 0.12), s.RGBA(0, 0, 0, 0.35))
	AccentSoft             = s.Palette.Selection
	AccentLine             = s.Palette.Accent.Alpha(.30)
	AccentDeep             = s.Palette.AccentPressed
	Faint                  = s.LightDark(s.Hex("#8b8177").Alpha(.5), s.Hex("#9b8d7f").Alpha(.5))
	Hover                  = s.LightDark(s.RGBA(33, 28, 22, .045), s.RGBA(255, 255, 255, .05))
	Press                  = s.LightDark(s.RGBA(33, 28, 22, .08), s.RGBA(255, 255, 255, .09))
	InsetColor             = s.LightDark(s.Hex("#f4f1ec"), s.Hex("#0d0b0a"))
	BackdropStrong         = s.RGBA(0, 0, 0, .56)
	ImageInk               = s.RGB(255, 255, 255)
	RedSoft                = s.Palette.Danger.Alpha(.16)
	GreenSoft              = s.Palette.Success.Alpha(.16)
	RadiusS        float32 = 6
	RadiusM        float32 = 10
	RadiusL        float32 = 14
	RadiusFull     float32 = 999
	Backdrop               = s.RGBA(0, 0, 0, .35)

	DarkSig  = ui.NewSignal(false)
	ThemeSig = ui.NewSignal[*ui.Theme](nil)

	current Design
)

type Palette struct {
	Window, Canvas, InsetColor, Surface, SurfaceHi, Line, LineSoft  s.Color
	Text, Muted, Hover, Press, Faint                                s.Color
	Accent, AccentHi, AccentInk, AccentText, AccentSoft             s.Color
	AccentLine, AccentDeep, Green, Red, Warning                     s.Color
	WarningSoft, ChartMuted, ProgressMuted, LaunchProgress          s.Color
	RedSoft, GreenSoft, Shadow, Backdrop, BackdropStrong, Scrollbar s.Color
}

type Metrics struct {
	Radius, Spacing float32
}

type Design struct {
	Dark    bool
	Palette Palette
	Metrics Metrics
}

func init() {
	Apply(false, s.Hex(config.DefaultAccent))
}

func Apply(isDark bool, accent s.Color) {
	if ThemeSig.Peek() != nil && current.Dark == isDark && current.Palette.Accent == accent {
		return
	}
	ApplyDesign(DefaultDesign(isDark, accent))
}

func ApplyDesign(design Design) {
	if design.Metrics.Radius <= 0 {
		design.Metrics.Radius = 10
	}
	if design.Metrics.Spacing <= 0 {
		design.Metrics.Spacing = 4
	}
	if ThemeSig.Peek() != nil && current == design {
		return
	}
	current = design
	RadiusS, RadiusM, RadiusL, RadiusFull = design.Metrics.Radius*.6, design.Metrics.Radius, design.Metrics.Radius*1.4, 999
	DarkSig.Set(design.Dark)
	refreshTheme()
}

func Current() Design { return current }

func ParseColor(value string) s.Color { return s.Hex(value) }

func DefaultDesign(isDark bool, accent s.Color) Design {
	p := Palette{
		Window: s.Hex("#f1ede6"), Canvas: s.Hex("#fbfaf7"), InsetColor: s.Hex("#f4f1ec"),
		Accent: accent, AccentHi: accent.Mix(s.Hex("#ffffff"), .16),
		AccentSoft: accent.Alpha(.14), AccentLine: accent.Alpha(.30),
		AccentDeep: accent.Mix(s.Hex("#211c16"), .20), Faint: s.RGBA(0, 0, 0, .07),
		Hover: s.RGBA(33, 28, 22, .045), Press: s.RGBA(33, 28, 22, .08),
		Backdrop: s.RGBA(0, 0, 0, .35), BackdropStrong: s.RGBA(0, 0, 0, .56), Scrollbar: s.RGBA(0, 0, 0, .14),
	}
	if isDark {
		p.Window = s.Hex("#15110f")
		p.Canvas = s.Hex("#0f0c0b")
		p.InsetColor = s.Hex("#0d0b0a")
		p.Surface = s.Hex("#1a1512")
		p.SurfaceHi = s.Hex("#221b16")
		p.Line = s.Hex("#2b221c")
		p.Text = s.Hex("#f5efe6")
		p.Muted = s.Hex("#9b8d7f")
		p.Green = s.Hex("#79c07d")
		p.Red = s.Hex("#e2665a")
		p.Warning = s.Hex("#e4b665")
		p.LineSoft = s.RGBA(255, 255, 255, 0.07)
		p.Shadow = s.RGBA(0, 0, 0, 0.35)
		p.Hover = s.RGBA(255, 255, 255, .05)
		p.Press = s.RGBA(255, 255, 255, .09)
		p.Faint = p.Muted.Alpha(.5)
		p.Scrollbar = s.RGBA(255, 255, 255, .14)
	} else {
		p.Surface = s.Hex("#ffffff")
		p.SurfaceHi = s.Hex("#efe9e0")
		p.Line = s.Hex("#e6dfd5")
		p.Text = s.Hex("#211c16")
		p.Muted = s.Hex("#8b8177")
		p.Green = s.Hex("#4d9a5b")
		p.Red = s.Hex("#cf5346")
		p.Warning = s.Hex("#96601e")
		p.LineSoft = s.RGBA(0, 0, 0, 0.06)
		p.Shadow = s.RGBA(64, 45, 26, 0.12)
	}
	p.AccentHi.A, p.AccentDeep.A = accent.A, accent.A
	surfaceAccent := accent.Over(p.Surface)
	p.AccentInk = accentInk(surfaceAccent)
	p.Faint = p.Muted.Alpha(.5)
	p.RedSoft, p.GreenSoft = p.Red.Alpha(.16), p.Green.Alpha(.16)
	p.WarningSoft = p.Warning.Alpha(.16)
	p.ChartMuted = p.Muted.Alpha(.35)
	p.ProgressMuted = p.Muted.Alpha(.65)
	p.LaunchProgress = p.AccentInk.Alpha(.35)
	p.AccentText = accentText(surfaceAccent, p.Surface, p.Text)
	return Design{Dark: isDark, Palette: p, Metrics: Metrics{Radius: 10, Spacing: 4}}
}

func Dark() bool { return DarkSig.Peek() }

func Theme() *ui.Theme { return ThemeSig.Get() }

func PeekTheme() *ui.Theme { return ThemeSig.Peek() }

func refreshTheme() {
	var t *ui.Theme
	if current.Dark {
		t = ui.DarkTheme()
	} else {
		t = ui.LightTheme()
	}
	p := current.Palette
	t.Background = p.Canvas
	t.Surface = p.Surface
	t.SurfaceHover = p.SurfaceHi
	t.SurfacePressed = p.SurfaceHi
	t.Border = p.Line
	t.Text = p.Text
	t.TextMuted = p.Muted
	t.Accent = p.Accent
	t.AccentHover = p.AccentHi
	t.AccentPressed = p.AccentDeep
	t.AccentText = p.AccentInk
	// Tomori renders no built-in checkboxes, so BorderStrong maps AccentText safely.
	t.BorderStrong = p.AccentText
	t.Danger = p.Red
	t.Success = p.Green
	t.Warning = p.Warning
	t.Selection = p.Accent.Alpha(.14)
	t.Focus = p.Accent
	t.Scrollbar = p.Scrollbar
	t.Radius = current.Metrics.Radius
	t.Spacing = current.Metrics.Spacing
	t.FontSize = FontPx(Body)
	t.Font = interfaceFont
	ThemeSig.Set(t)
}

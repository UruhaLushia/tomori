package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/locales"
)

type Tone int

const (
	Plain Tone = iota
	Dim
	AccentTone
	DangerTone
	SuccessTone
	WarningTone
)

func Pill[V ui.StringValue](text V, tone Tone) ui.Element {
	return Badge(text, tone)
}

func Badge[V ui.StringValue](text V, tone Tone) ui.Element {
	bg := InsetColor
	fg := Muted
	switch tone {
	case AccentTone:
		bg, fg = AccentSoft, AccentText
	case DangerTone:
		bg, fg = RedSoft, Red
	case SuccessTone:
		bg, fg = GreenSoft, Green
	case WarningTone:
		bg, fg = WarningSoft, Warning
	case Dim:
		bg, fg = InsetColor, Muted
	}
	return ui.Box().Style(scaledHeight(20, Caption), s.NoShrink(true), s.Padding(0, 6), s.Align(s.Center), s.Radius(RadiusS), s.Background(bg)).Children(func() {
		Label(text, Caption).Style(s.TextColor(fg), s.SingleLine(true), s.NoShrink(true))
	})
}

func PlayerAvatar(bitmap *ui.Bitmap, initial string, size float32) ui.Element {
	if bitmap == nil {
		return imageIcon(nil, nil, size, User, locales.PlayerAvatar())
	}
	return imageIcon(bitmap, nil, size, User, locales.PlayerAvatar())
}

func InstanceIcon(bitmap *ui.Bitmap, size float32) ui.Element {
	return imageIcon(bitmap, nil, size, Cube, locales.InstanceIcon())
}

func ProjectIcon(bitmap *ui.Bitmap, size float32, video ...*ui.VideoPlayer) ui.Element {
	var player *ui.VideoPlayer
	if len(video) > 0 {
		player = video[0]
	}
	return imageIcon(bitmap, player, size, Cube, locales.ProjectIcon())
}

func imageIcon(bitmap *ui.Bitmap, video *ui.VideoPlayer, size float32, icon *ui.SVG, label string) ui.Element {
	radius := RadiusM
	if size <= 32 {
		radius = RadiusS
	}
	if size <= 16 {
		radius = 3
	}
	box := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(radius), s.Overflow(s.Clip), s.Background(InsetColor)).Label(label)
	box.Children(func() {
		if video != nil {
			ui.Video(video).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
		} else if bitmap != nil {
			w, h := bitmap.Size()
			if max(w, h) <= 64 {
				bitmap.Pixelated()
			}
			ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).ContentTransition(ImageMotion)
		} else {
			fontSize := float32(20)
			if size <= 32 {
				fontSize = 16
			}
			if size <= 16 {
				fontSize = 12
			}
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Icon(icon).Style(s.FontSize(fontSize), s.TextColor(Muted)) })
		}
		color := LineSoft
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) { p.Border(r, color, 1, radius) })
	})
	return box
}

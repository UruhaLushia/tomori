package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
)

type TextStyle int

const (
	Heading     TextStyle = iota // 20
	Strong                       // 13
	Body                         // 13
	BodyMuted                    // 13, muted
	Caption                      // 11, muted
	SectionText                  // 11, muted
	Mono                         // 12, log font
)

var (
	WeightVersion  = ui.NewSignal(0)
	fontWeight     = config.DefaultFontWeight
	textStyleMemos [7]*ui.Memo[s.Attr]
)

func init() {
	for i := range textStyleMemos {
		st := TextStyle(i)
		textStyleMemos[i] = ui.NewMemo(func() s.Attr {
			ScaleVersion.Get()
			WeightVersion.Get()
			if st == Mono {
				FontsVersion.Get()
			}
			return textAttrAt(st, fontScale)
		})
	}
}

func SetFontWeight(value int) {
	if value == 0 {
		value = config.DefaultFontWeight
	}
	if value < 100 || value > 900 || value%100 != 0 {
		value = config.DefaultFontWeight
	}
	if fontWeight != value {
		fontWeight = value
		WeightVersion.Update(func(v int) int { return v + 1 })
	}
}

func weight(style TextStyle) int {
	offset := 0
	switch style {
	case Strong, SectionText:
		offset = 200
	case Heading:
		offset = 300
	}
	return min(900, fontWeight+offset)
}

func textAttrAt(style TextStyle, scale float32) s.Attr {
	size := fontPxAt(style, scale)
	w := s.Weight(weight(style))
	lh := linePxAt(style, scale)
	switch style {
	case BodyMuted, Caption:
		return s.Of(s.FontSize(size), s.FontWeight(w), s.FixedLineHeight(lh), s.TextColor(Muted))
	case Heading:
		return s.Of(s.FontSize(size), s.FontWeight(w), s.FixedLineHeight(lh), s.LetterSpacing(-.2))
	case SectionText:
		return s.Of(s.FontSize(size), s.FontWeight(w), s.FixedLineHeight(lh), s.TextColor(Muted), s.LetterSpacing(.4))
	case Mono:
		return s.Of(s.FontSize(size), s.FontWeight(w), s.FixedLineHeight(lh), s.Font(LogFont()))
	default:
		return s.Of(s.FontSize(size), s.FontWeight(w), s.FixedLineHeight(lh))
	}
}

func (style TextStyle) Attr() s.Attr {
	if scaleOverride > 0 {
		return textAttrAt(style, scaleOverride)
	}
	if int(style) >= 0 && int(style) < len(textStyleMemos) {
		return s.Dynamic(textStyleMemos[style])
	}
	return s.Dynamic(func() s.Attr {
		ScaleVersion.Get()
		WeightVersion.Get()
		return textAttrAt(style, fontScale)
	})
}

func (style TextStyle) Apply(el ui.Element) ui.Element {
	return el.Style(style.Attr())
}

func TextWidth(text string, style TextStyle) float32 {
	return ui.Current().ShapeText(text, textAttrAt(style, activeFontScale()), 0).Width
}

func Label[V ui.StringValue](text V, style TextStyle) ui.Element {
	return ui.Text(text).Style(style.Attr())
}

func Line[V ui.StringValue](text V, style TextStyle) ui.Element {
	return Label(text, style).Style(s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
}

func TextLine[V ui.StringValue](text V, style TextStyle) ui.Element {
	return Line(text, style)
}

func Preheat[V ui.StringValue](text V, size float32, log, strong bool) ui.Element {
	wStyle := Body
	if strong {
		wStyle = Strong
	}
	var fontAttr s.Attr
	if log {
		fontAttr = s.Font(func() string {
			FontsVersion.Get()
			return LogFont()
		})
	}
	if scaleOverride > 0 {
		return ui.Text(text).Style(s.FontSize(textSize(size)), s.FontWeight(s.Weight(weight(wStyle))), s.MaxLines(1), fontAttr)
	}
	return ui.Text(text).Style(
		s.FontSize(func() float32 {
			ScaleVersion.Get()
			return textSize(size)
		}),
		s.FontWeight(func() s.Weight {
			WeightVersion.Get()
			return s.Weight(weight(wStyle))
		}),
		s.MaxLines(1),
		fontAttr,
	)
}

func TextArea(value *ui.Signal[string], style TextStyle) *ui.TextAreaElement {
	el := ui.TextArea(value)
	el.Style(style.Attr())
	return el
}

func styleSize(style TextStyle) float32 {
	switch style {
	case Body, BodyMuted, Strong:
		return 13
	case Caption, SectionText:
		return 11
	case Mono:
		return 12
	case Heading:
		return 20
	default:
		return 13
	}
}

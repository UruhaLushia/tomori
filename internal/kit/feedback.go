package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/locales"
)

type FeedbackKind string

const (
	FeedbackInfo    FeedbackKind = "info"
	FeedbackSuccess FeedbackKind = "success"
	FeedbackError   FeedbackKind = "error"
)

type StatusRow struct {
	Label, Value string
	Kind         FeedbackKind
}

type StatusData struct {
	Loading, Hint, Error string
	Rows                 []StatusRow
}

type ToastConfirmation struct {
	Deadline  time.Time
	OnConfirm func()
}

func feedbackColor(kind FeedbackKind) s.Color {
	switch kind {
	case FeedbackError:
		return Red
	case FeedbackSuccess:
		return Green
	default:
		return Accent
	}
}

func StatusSummary(data StatusData) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		if data.Loading != "" {
			Label(data.Loading, Caption)
			return
		}
		for _, item := range data.Rows {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				if item.Label != "" {
					Line(item.Label, Caption).Style(s.Grow(1))
				}
				color := Muted
				if item.Kind != "" {
					color = feedbackColor(item.Kind)
				}
				Label(item.Value, Caption).Style(s.TextColor(color), s.NoShrink(true))
			})
		}
		if data.Hint != "" {
			Label(data.Hint, Caption).Style(s.NoWrap(false))
		}
		if data.Error != "" {
			ErrorText(data.Error).Style(s.NoWrap(false))
		}
	})
}

func ToastViewport(bottom float32) {
	ui.ToastViewportBase(func(v ui.Element) {
		pad := Pad()
		v.Style(s.Position(s.Absolute), s.Right(pad+12), s.Bottom(bottom), s.MaxWidth(s.Percent(92)), s.Gap(8), s.Align(s.End))
	}, func(p ui.ToastParts) {
		PopupMotion(p.Root).Style(
			s.Width(W(360)), s.MaxWidth(s.Percent(100)), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12),
			s.Padding(12, 12, 12, 16), s.Radius(RadiusL), s.Background(Surface),
			s.BorderWidth(1), s.BorderColor(LineColor),
			s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: Shadow}),
		)
		icon := Check
		if FeedbackKind(p.Type) == FeedbackError {
			icon = Close
		}
		ui.Icon(icon).Style(s.FontSize(IconPx(16)), s.TextColor(feedbackColor(FeedbackKind(p.Type))), s.NoShrink(true))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			Line(p.Title, Strong)
			if p.Description != "" {
				Label(p.Description, Caption).Style(s.NoWrap(false), s.MaxLines(2), s.Ellipsis("…"))
			}
		})
		if p.Action != "" {
			p.ActionButton().Style(
				s.Height(TabH()), s.NoShrink(true), s.Padding(0, 8), s.Radius(RadiusS),
				s.Hover(s.Background(Hover)), s.FocusVisible(s.Background(Hover)),
			).Children(func() {
				Label(p.Action, Body).Style(s.TextColor(AccentText), s.SingleLine(true))
			})
		}
		p.CloseButton().Label(locales.Close()).Style(
			s.Size(24, 24), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(Close).Style(s.FontSize(IconPx(12)), s.TextColor(Muted))
		})
	})
}

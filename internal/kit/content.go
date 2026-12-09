package kit

import (
	"fmt"
	"math"
	"reflect"
	"time"

	"github.com/UruhaLushia/tomori/locales"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func readAnyBool(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case func() bool:
		return x()
	case *ui.Signal[bool]:
		return x.Get()
	case *ui.Memo[bool]:
		return x.Get()
	case *ui.Async[bool]:
		return x.Get()
	default:
		if v == nil {
			return false
		}
		rv := reflect.ValueOf(v)
		if rv.Kind() == reflect.Bool {
			return rv.Bool()
		}
		return false
	}
}

func readBool[B ui.BoolValue](v B) bool {
	return readAnyBool(v)
}

func readAnyString(v any) (string, func() string) {
	switch x := v.(type) {
	case nil:
		return "", nil
	case string:
		return x, nil
	case func() string:
		return "", x
	case *ui.Signal[string]:
		return "", x.Get
	case *ui.Memo[string]:
		return "", x.Get
	case *ui.Async[string]:
		return "", x.Get
	default:
		if rv := reflect.ValueOf(v); rv.Kind() == reflect.String {
			return rv.String(), nil
		}
		return "", nil
	}
}

func installProgressGetter(v any) (InstallProgress, func() InstallProgress) {
	switch x := v.(type) {
	case InstallProgress:
		return x, nil
	case func() InstallProgress:
		return InstallProgress{}, x
	default:
		return InstallProgress{}, nil
	}
}

func readFloat[F ui.FloatValue](v F) float64 {
	switch x := any(v).(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case func() float64:
		return x()
	case *ui.Signal[float64]:
		return x.Get()
	case *ui.Memo[float64]:
		return x.Get()
	case *ui.Async[float64]:
		return x.Get()
	default:
		rv := reflect.ValueOf(v)
		if rv.CanInt() {
			return float64(rv.Int())
		}
		return rv.Float()
	}
}

func TaskIndicator[F ui.FloatValue, A, Fail ui.BoolValue](fraction F, active A, failure Fail, onClick func()) ui.Element {
	el := PresenceMotion(ui.ButtonBase().Style(
		s.Width(28), s.Height(28), s.NoShrink(true), s.Radius(RadiusS),
		s.Align(s.Center), s.Justify(s.Center),
		s.Hover(s.Background(Hover)),
	).OnClick(onClick))
	el.Children(func() {
		ui.Icon(func() *ui.SVG {
			if readBool(active) || readBool(failure) {
				return Download
			}
			return Check
		}).Style(
			s.FontSize(IconPx(16)),
			s.TextColor(func() s.Color {
				if readBool(active) || readBool(failure) {
					return AccentText
				}
				return Green
			}),
		)
		ui.Show(failure, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Top(1), s.Right(1), s.Width(6), s.Height(6), s.Radius(RadiusFull), s.Background(Red))
		})
	})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if !ui.Untrack(func() bool { return readBool(active) }) {
			return
		}
		frac := max(0, min(1, ui.Untrack(func() float64 { return readFloat(fraction) })))
		p.Border(ui.Rect{X: r.X + 2, Y: r.Y + 2, W: r.W - 4, H: r.H - 4}, LineSoft, 2, RadiusFull)
		var path ui.Path
		for i := 0; i <= 48; i++ {
			a := -math.Pi/2 + 2*math.Pi*frac*float64(i)/48
			x, y := r.X+r.W/2+float32(math.Cos(a))*(r.W/2-2), r.Y+r.H/2+float32(math.Sin(a))*(r.H/2-2)
			if i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		p.StrokePath(&path, 2, Accent)
	})
	ui.Effect(func() {
		_ = readBool(active)
		_ = readFloat(fraction)
		el.Repaint()
	})
	return el
}

type Identity struct {
	Icon         *ui.Bitmap
	Video        *ui.VideoPlayer
	Name, Meta   string
	Switch, Open bool
}

func IdentityHeader(id Identity, onToggle func(), actions func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Height(H(44, Heading, Caption)), s.NoShrink(true), s.Gap(12), s.Align(s.Center)).Children(func() {
		var trigger ui.Element
		if id.Switch {
			trigger = ui.ButtonBase().Group().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(12), s.Align(s.Center), s.Radius(RadiusM)).
				OnClick(onToggle).Label(locales.SwitchInstance()).Expanded(id.Open)
			FocusRing(trigger)
		} else {
			trigger = ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(12), s.Align(s.Center))
		}
		trigger.Children(func() {
			imageIcon(id.Icon, id.Video, 44, Cube, locales.InstanceIcon())
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4), s.Align(s.Center)).Children(func() {
					Line(id.Name, Heading).Style(s.Shrink(1)).Tooltip(id.Name).ContentTransition(ValueMotion)
					if id.Switch {
						ui.Box().Style(
							s.Width(24), s.Height(24), s.NoShrink(true), s.Radius(RadiusS), s.Align(s.Center), s.Justify(s.Center),
							s.Background(s.Transparent),
							s.When(!id.Open,
								s.GroupFocusWithin(s.Background(Hover)),
								s.GroupHover(s.Background(Hover)),
								s.GroupPressed(s.Background(Press)),
							),
							s.When(id.Open, s.Background(AccentSoft)),
							ui.Animate(&ui.Transition{Animation: MotionFast, Colors: true}),
						).Children(func() {
							ui.Icon(ChevronDown).Style(
								s.FontSize(IconPx(16)),
								s.TextColor(Muted),
								s.When(!id.Open,
									s.GroupFocusWithin(s.TextColor(Text)),
									s.GroupHover(s.TextColor(Text)),
									s.GroupPressed(s.TextColor(Text)),
								),
								s.When(id.Open, s.TextColor(AccentText), s.Rotate(180)),
								ui.Animate(&ui.Transition{Animation: MotionFast, Colors: true, Pose: true}),
							)
						})
					}
				})
				Line(id.Meta, Caption).Tooltip(id.Meta).ContentTransition(ValueMotion)
			})
		})
		if actions != nil {
			ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(actions)
		}
	})
}

type Row struct {
	Key             any
	Lead            func()
	Title           string
	Subtitle, Tags  any
	Badge           func()
	Selected, Muted bool
	OnClick         func()
}

func ListRow(data Row, trailing func(bool)) ui.Element {
	subStatic, subGet := readAnyString(data.Subtitle)
	tagsStatic, tagsGet := readAnyString(data.Tags)
	hasSub := subGet != nil || subStatic != ""
	hasTags := tagsGet != nil || tagsStatic != ""
	height := RowDoubleH()
	if !hasSub {
		height = RowSingleH()
	}
	var el ui.Element
	if data.OnClick != nil {
		el = RowButton(data.Title, data.Selected, data.OnClick).Style(s.Height(height), s.Padding(0, 8), s.Gap(12), s.Radius(RadiusM))
	} else {
		el = ui.Row().Style(s.Width(s.Fill), s.Height(height), s.Padding(0, 8), s.Gap(12), s.Radius(RadiusM), s.Align(s.Center), s.Justify(s.Start))
	}
	if data.Key != nil {
		el.Key(data.Key)
	}
	el.Group()
	return el.Children(func() {
		if data.Lead != nil {
			data.Lead()
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				color := Text
				if data.Muted {
					color = Muted
				}
				if data.Selected {
					color = AccentText
				}
				title := Line(data.Title, Strong).Style(s.Shrink(1), s.TextColor(color))
				if !hasSub && hasTags {
					title.Style(s.NoShrink(true))
				}
				if data.Badge != nil {
					data.Badge()
				}
				if tagsGet != nil {
					Line(tagsGet, Caption).Style(s.MinWidth(0), s.Shrink(100))
				} else if tagsStatic != "" {
					Line(tagsStatic, Caption).Style(s.MinWidth(0), s.Shrink(100))
				}
			})
			if subGet != nil {
				Line(subGet, Caption)
			} else if subStatic != "" {
				Line(subStatic, Caption)
			}
		})
		if trailing != nil {
			trailing(false)
		}
	})
}

type TileData struct {
	Icon                               *ui.Bitmap
	Title, Subtitle                    string
	Running, Current, Target, Disabled bool
}

func Tile(data TileData, onClick, onLaunch func()) ui.Element {
	el := RowButton(data.Title, data.Current, onClick).Group().Style(
		s.Height(H(56, Strong, Caption)), s.Padding(0, 8), s.Gap(12), s.Radius(RadiusM),
		s.When(data.Target && !data.Current, s.Background(Hover)),
	)
	FocusRing(el)
	hovered := ui.NewSignal(false)
	el.OnHover(hovered.Set)
	return el.Children(func() {
		ui.Box().Style(s.Width(40), s.Height(40), s.NoShrink(true)).Children(func() {
			InstanceIcon(data.Icon, 40)
			if data.Running {
				ui.Box().Style(s.Position(s.Absolute), s.Right(-1), s.Bottom(-1), s.Width(10), s.Height(10), s.Radius(RadiusFull), s.Background(Surface), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(RadiusFull), s.Background(Green))
				})
			}
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			color := Text
			if data.Current {
				color = AccentText
			}
			Line(data.Title, Strong).Style(s.TextColor(color))
			Line(data.Subtitle, Caption)
		})
		ui.Box().Style(s.Width(28), s.NoShrink(true)).Children(func() {
			if !data.Current && onLaunch != nil {
				ui.Show(func() bool { return hovered.Get() || el.FocusVisible() }, func() {
					QuickAction(false, locales.LaunchGame(), onLaunch).Disabled(data.Disabled)
				})
			}
		})
	})
}

func paintFocusRing(p *ui.Painter, r ui.Rect, radius float32) {
	p.Border(ui.Rect{X: r.X - 4, Y: r.Y - 4, W: r.W + 8, H: r.H + 8}, Accent, 2, radius+4)
}

func FocusRing(el ui.Element, radii ...float32) ui.Element {
	radius := RadiusM
	if len(radii) > 0 {
		radius = radii[0]
	}
	ui.Effect(func() {
		_ = el.FocusVisible()
		el.Repaint()
	})
	return el.FocusRing(false).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if el.FocusVisible() {
			paintFocusRing(p, r, radius)
		}
	})
}

type CellData struct {
	Icon                   *ui.Bitmap
	Title, Subtitle, Stats string
	Running                bool
}

func InstanceCell(cell func() CellData, onClick func()) ui.Element {
	el := ui.ButtonBase().Style(
		s.Direction(s.Vertical), s.Height(CellH()), s.Width(s.Fill),
		s.Padding(16, 8, 12, 8), s.Gap(8), s.Align(s.Center), s.Radius(RadiusM),
		s.Background(s.Transparent),
		s.Hover(s.Background(Hover)),
		s.FocusVisible(s.Background(Hover)),
		s.Pressed(s.Background(Press)),
		ui.Animate(&ui.Transition{Animation: MotionFast, Colors: true}),
	).OnClick(onClick).Label(func() string { return cell().Title })
	FocusRing(el)
	showCellHint(el, func() string { return cell().Stats })
	return LayoutMotion(el).Children(func() {
		ui.Box().Style(s.Width(48), s.Height(48), s.NoShrink(true)).Children(func() {
			ui.DynamicOn(func() *ui.Bitmap { return cell().Icon }, func(icon *ui.Bitmap) {
				InstanceIcon(icon, 48)
			})
			ui.Show(func() bool { return cell().Running }, func() {
				ui.Box().Style(s.Position(s.Absolute), s.Right(-1), s.Bottom(-1), s.Width(10), s.Height(10), s.Radius(RadiusFull), s.Background(Surface), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(RadiusFull), s.Background(Green))
				})
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			Line(func() string { return cell().Title }, Strong).Style(s.TextAlign(s.Center))
			Line(func() string { return cell().Subtitle }, Caption).Style(s.TextAlign(s.Center))
		})
	})
}

func showCellHint[V ui.StringValue](el ui.Element, text V) {
	c := ui.Current()
	show := ui.NewSignal(false)
	var cancel func()
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	el.OnHover(func(in bool) {
		stop()
		if !in {
			show.Set(false)
			return
		}
		cancel = c.After(500*time.Millisecond, func() {
			cancel = nil
			show.Set(true)
		})
	})
	el.OnPress(func(down bool) {
		if down {
			stop()
			show.Set(false)
		}
	})
	ui.OnCleanup(stop)
	ui.Show(func() bool { return show.Get() && ReadString(text) != "" }, func() {
		ui.AttachTo(el, ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: 4}, func(panel ui.Element) {
			panel.Style(
				s.Padding(8, 12), s.Radius(RadiusM), s.Background(Surface),
				s.BorderWidth(1), s.BorderColor(LineColor),
				s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Color: Shadow}),
			).PassThrough(true).Role(ui.RoleTooltip)
			Line(text, Caption).Style(s.MaxWidth(W(320)))
		})
	})
}

func InsertionPlaceholder(_ ui.Element, width, height float32) ui.Element {
	return LayoutMotion(ui.Box().Style(s.Width(width), s.Height(height), s.Radius(RadiusM), s.Background(AccentSoft)).PassThrough(true).Label(locales.InstanceInsertionPoint()))
}

func MeterBar(game, other float64) ui.Element {
	game = max(0, min(1, game))
	other = max(0, min(1-game, other))
	return ui.Row().Style(s.Width(s.Fill), s.Height(6), s.Radius(RadiusFull), s.Background(LineSoft), s.Overflow(s.Clip)).Children(func() {
		if game > 0 {
			ui.Box().Style(s.Width(s.Percent(float32(game)*100)), s.Height(6), s.Radius(RadiusFull), s.Background(Accent), ui.Animate(&ui.Transition{Animation: MotionFast, Size: !scaleReflow}))
		}
		if game > 0 && other > 0 {
			ui.Box().Style(s.Width(2), s.Height(6), s.NoShrink(true))
		}
		if other > 0 {
			ui.Box().Style(s.Width(s.Percent(float32(other)*100)), s.Height(6), s.Radius(RadiusFull), s.Background(ProgressMuted), s.Shrink(1), ui.Animate(&ui.Transition{Animation: MotionFast, Size: !scaleReflow}))
		}
	})
}

func Meter(label string, game, other float64, value, tooltip string, valueWidth float32) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Height(H(24, Caption)), s.Gap(8), s.Align(s.Center)).Tooltip(tooltip).Children(func() {
		Label(label, Caption).Style(s.Width(W(40)), s.NoShrink(true), s.SingleLine(true))
		ui.Box().Style(s.Grow(1), s.MinWidth(16)).Children(func() { MeterBar(game, other) })
		Label(value, Caption).Style(s.TextColor(Text), s.Width(valueWidth), s.NoShrink(true), s.SingleLine(true), s.TextAlign(s.End)).ContentTransition(NumberMotion)
	})
}

func MeterLegend(game, other string) ui.Element {
	return ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		for i, text := range []string{game, other} {
			color := Accent
			if i == 1 {
				color = ProgressMuted
			}
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				StatusDot(color)
				Label(text, Caption).Style(s.SingleLine(true), s.NoShrink(true))
			})
		}
	})
}

func ChartBar(value, peak float64, height float32, today bool) ui.Element {
	return ui.Box().Style(s.Width(s.Fill), s.Height(height)).Children(func() {
		barHeight, color := float32(2), LineColor
		if value > 0 && peak > 0 {
			barHeight, color = max(4, height*float32(value/peak)), ChartMuted
			if today {
				color = Accent
			}
		}
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(barHeight), s.Background(color), ui.Animate(&ui.Transition{Animation: MotionFast, Size: !scaleReflow, Colors: true}), s.Radius(3, 3, 0, 0))
	})
}

func Input(value *ui.Signal[string], unit ...string) *ui.TextInputElement {
	el := ui.TextInputBase(value)
	el.Style(
		s.Height(ControlH()), s.MinWidth(0), s.Radius(RadiusS),
		s.Background(InsetColor), s.TextColor(Text),
		s.FontSize(FontPx(Body)), s.FontWeight(s.Weight(weight(Body))),
		s.BorderWidth(0), s.BorderColor(s.Transparent), s.Padding(0, 10),
	)
	FocusRing(el.Element, RadiusS)
	if len(unit) > 0 && unit[0] != "" {
		u := unit[0]
		width := TextWidth(u, Caption)
		el.Style(s.PaddingEnd(width + 16))
		layout := ui.ShapeText(u, s.Of(s.FontSize(FontPx(Caption)), s.FontWeight(s.Weight(weight(Caption)))), 0)
		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Text(layout, r.X+r.W-width-8, r.Y+(r.H-LinePx(Caption))/2, Muted)
			if el.FocusVisible() {
				paintFocusRing(p, r, RadiusS)
			}
		})
	}
	return el
}

func SearchInput(query *ui.Signal[string], label string, loading ...any) *ui.TextInputElement {
	el := Input(query)
	clear := func() {
		el.ReplaceText(0, math.MaxInt, "")
		el.Focus()
	}
	el.Placeholder(label).Search().OnTextKey(func(k ui.TextKey) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || query.Peek() == "" {
			return false
		}
		clear()
		return true
	})
	el.Style(s.Padding(0, 32)).Label(label).Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(8), s.Top(0), s.Bottom(0), s.Justify(s.Center)).PassThrough(true).Children(func() {
			ui.Icon(Search).Style(s.FontSize(IconPx(16)), s.TextColor(Muted))
		})
		if len(loading) > 0 {
			busy := loading[0]
			isBusy := func() bool { return readAnyBool(busy) }
			ui.Show(isBusy, func() {
				ui.Box().Key("search-loading").Style(s.Position(s.Absolute), s.Right(8), s.Top(0), s.Bottom(0), s.Justify(s.Center)).PassThrough(true).Children(func() {
					ui.Spinner().Style(s.Width(16), s.Height(16))
				})
			})
			ui.Show(func() bool { return !isBusy() && query.Get() != "" }, func() {
				ui.Box().Key("search-clear").Style(s.Position(s.Absolute), s.Right(4), s.Top(0), s.Bottom(0), s.Justify(s.Center)).Children(func() {
					IconButton(Close, false, clear).Style(s.Width(24), s.Height(24)).KeepFocus().Label(locales.ClearSearch())
				})
			})
		} else {
			ui.Show(func() bool { return query.Get() != "" }, func() {
				ui.Box().Key("search-clear").Style(s.Position(s.Absolute), s.Right(4), s.Top(0), s.Bottom(0), s.Justify(s.Center)).Children(func() {
					IconButton(Close, false, clear).Style(s.Width(24), s.Height(24)).KeepFocus().Label(locales.ClearSearch())
				})
			})
		}
	})
	return el
}

// ListEnd is part of the scroll content, so loading more never shifts the list.
func ListEnd(count int, loading bool, failure string, more bool, retry func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Height(H(40, Strong)), s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		switch {
		case loading:
			ui.Spinner().Key("more-spinner").Style(s.Width(16), s.Height(16))
			Label(locales.LoadingMore(), Caption)
		case failure != "":
			Line(failure, Caption).Style(s.MaxWidth(320))
			Ghost(locales.Retry(), retry).Style(s.Height(TabH()))
		case !more:
			Label(fmt.Sprintf(locales.ShowingAll(), count), Caption)
		}
	})
}

func NearListEnd[T any, K comparable](list *ui.ListElement[T, K]) bool {
	return list != nil && list.AtEnd()
}

type VersionRowData struct {
	Title, Channel, Compatibility, Detail string
	Subtitle, Badge, Action               any
	Tone                                  Tone
	Disabled                              any
	Installing                            any
}

type InstallProgress struct {
	Active, Canceling bool
	Name, Status      string
	Fraction          float64
	Cancel            func()
}

func InstallTail(data any, width float32) ui.Element {
	static, get := installProgressGetter(data)
	widthAttr := s.Width(s.Fill)
	if width > 0 {
		widthAttr = s.Width(W(width))
	}
	return ui.Row().Style(widthAttr, s.NoShrink(true), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
		if get != nil {
			Progress(func() float64 { return get().Fraction }).Style(s.Width(W(80)), s.Height(4), s.Shrink(1), s.MinWidth(16))
			Label(func() string { return fmt.Sprintf("%.0f%%", max(0, get().Fraction)*100) }, Caption).Style(s.TextColor(Text), s.Width(W(32)), s.NoShrink(true), s.TextAlign(s.End))
			IconButton(Close, false, func() {
				if fn := get().Cancel; fn != nil {
					fn()
				}
			}).Style(s.Width(28), s.Height(28)).Label(locales.CancelInstallation()).Tooltip(locales.CancelInstallation()).Disabled(func() bool { return get().Canceling })
			return
		}
		Progress(static.Fraction).Style(s.Width(W(80)), s.Height(4), s.Shrink(1), s.MinWidth(16))
		Label(fmt.Sprintf("%.0f%%", max(0, static.Fraction)*100), Caption).Style(s.TextColor(Text), s.Width(W(32)), s.NoShrink(true), s.TextAlign(s.End))
		IconButton(Close, false, static.Cancel).Style(s.Width(28), s.Height(28)).Label(locales.CancelInstallation()).Tooltip(locales.CancelInstallation()).Disabled(static.Canceling)
	})
}

func VersionRow(data VersionRowData, action func()) ui.Element {
	subStatic, subGet := readAnyString(data.Subtitle)
	badgeStatic, badgeGet := readAnyString(data.Badge)
	actStatic, actGet := readAnyString(data.Action)
	instStatic, instGet := installProgressGetter(data.Installing)

	subtitle := data.Subtitle
	if instGet != nil || subGet != nil {
		subtitle = func() string {
			p := instStatic
			if instGet != nil {
				p = instGet()
			}
			if p.Active {
				return locales.Installing2() + " " + p.Name + " · " + p.Status
			}
			if subGet != nil {
				return subGet()
			}
			return subStatic
		}
	} else if instStatic.Active {
		subtitle = locales.Installing2() + " " + instStatic.Name + " · " + instStatic.Status
	}

	buildSpinner := func() {
		ui.Spinner().Key("install-spinner").Style(s.Width(16), s.Height(16))
	}
	lead := func() {
		ui.Box().Style(s.Width(W(48)), s.NoShrink(true)).Children(func() {
			if instGet != nil {
				ui.DynamicOn(func() bool { return instGet().Active }, func(active bool) {
					if active {
						buildSpinner()
					} else {
						Badge(data.Channel, data.Tone)
					}
				})
				return
			}
			if instStatic.Active {
				buildSpinner()
			} else {
				Badge(data.Channel, data.Tone)
			}
		})
	}
	badge := func() {
		if badgeGet != nil {
			ui.DynamicOn(badgeGet, func(b string) {
				if b != "" {
					Badge(b, AccentTone)
				}
			})
			return
		}
		if badgeStatic != "" {
			Badge(badgeStatic, AccentTone)
		}
	}
	buildInactive := func() {
		ui.Show(func() bool { return !Compact() }, func() {
			ui.Column().Style(s.Width(W(160)), s.NoShrink(true), s.Align(s.End)).Children(func() {
				Line(data.Compatibility, Caption)
				Line(data.Detail, Caption)
			})
		})
		var btn ui.Element
		if actGet != nil {
			btn = Button(actGet, action)
		} else {
			btn = Button(actStatic, action)
		}
		btn.Style(s.Height(TabH()), s.Width(W(80)), s.Padding(0, 8))
		if disabled, ok := data.Disabled.(bool); ok {
			btn.Disabled(disabled)
		} else {
			btn.Disabled(func() bool { return readAnyBool(data.Disabled) })
		}
	}

	return ListRow(Row{Title: data.Title, Subtitle: subtitle, OnClick: action, Lead: lead, Badge: badge}, func(bool) {
		tail := func() float32 {
			if !Compact() {
				return 248
			}
			return 160
		}
		ui.Row().Style(s.Width(func() s.Length { return s.Px(W(tail())) }), s.NoShrink(true), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
			if instGet != nil {
				ui.DynamicOn(func() bool { return instGet().Active }, func(active bool) {
					if active {
						InstallTail(instGet, 0)
						return
					}
					buildInactive()
				})
				return
			}
			if instStatic.Active {
				InstallTail(instStatic, 0)
				return
			}
			buildInactive()
		})
	})
}

package page

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

type Statistics struct {
	selectedDay *ui.Signal[int]
	chartMode   *ui.Signal[int]
}

type StatisticsData struct {
	Statistics HomeStatistics
	Icons      map[string]*ui.Bitmap
}

func (p *Statistics) init() {
	if p.selectedDay == nil {
		p.selectedDay = ui.NewSignal(6)
		p.chartMode = ui.NewSignal(0)
	}
}

func (p *Statistics) View(data func() StatisticsData) {
	p.init()
	ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Gap(16)).Children(func() {
		kit.Line(locales.StatisticsSubtitle(), kit.Caption).Style(style.TextColor(kit.Muted))
		p.overview(data)
	})
}

func (p *Statistics) overview(data func() StatisticsData) {
	summary := ui.NewMemo(func() struct {
		days       [7]float64
		launchDays [7]int
		launches   int
		activeDays int
		total      float64
		average    float64
	} {
		days, launchDays, launches := playSummary(data().Statistics)
		total := float64(0)
		activeDays := 0
		for _, value := range days {
			total += value
			if value > 0 {
				activeDays++
			}
		}
		average := float64(0)
		if launches > 0 {
			average = total / float64(launches)
		}
		return struct {
			days       [7]float64
			launchDays [7]int
			launches   int
			activeDays int
			total      float64
			average    float64
		}{days: days, launchDays: launchDays, launches: launches, activeDays: activeDays, total: total, average: average}
	})

	ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(12)).Children(func() {
		statisticsMetric(locales.PlayTime(), func() string { return playDuration(summary.Get().total) }, locales.Last7Days())
		statisticsMetric(locales.LaunchCount(), func() string { return fmt.Sprintf("%d", summary.Get().launches) }, locales.Last7Days())
		statisticsMetric(locales.ActiveDays(), func() string { return fmt.Sprintf("%d", summary.Get().activeDays) }, locales.Last7Days())
		statisticsMetric(locales.AverageSession(), func() string { return playDuration(summary.Get().average) }, locales.Last7Days())
	})
	ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(16), style.Align(style.Start)).Children(func() {
		ui.Column().Style(style.Grow(2), style.Basis(480), style.MinWidth(0), style.Shrink(1), style.Gap(16)).Children(func() {
			statisticsPanel(locales.TimeTrend(), func() {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
					kit.Line(func() string {
						if p.chartMode.Get() == 1 {
							return locales.LaunchCount()
						}
						return locales.DailyPlayTime()
					}, kit.Caption).Style(style.Grow(1))
					kit.Segmented(p.chartMode, locales.PlayTime(), locales.LaunchCount())
				})
				chartValues := func() [7]float64 {
					sm := summary.Get()
					if p.chartMode.Get() == 1 {
						var values [7]float64
						for i, value := range sm.launchDays {
							values[i] = float64(value)
						}
						return values
					}
					return sm.days
				}
				statisticsBars(chartValues, p.chartMode, 148, p.selectedDay)
			})
			statisticsPanel(locales.DayDetail(), func() {
				ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center)).Children(func() {
					kit.Label(func() string { return playDuration(summary.Get().days[p.selectedDay.Get()]) }, kit.Strong)
					ui.Box().Style(style.Grow(1), style.MinWidth(0))
					kit.Label(func() string { return fmt.Sprintf(locales.Launches(), summary.Get().launchDays[p.selectedDay.Get()]) }, kit.Caption)
				})
				ui.Column().Style(style.Width(style.Fill), style.Gap(6), style.Margin(0, 8)).Children(func() {
					ui.For(func() []HomePackStatistics {
						day := p.selectedDay.Get()
						packs := data().Statistics.Packs
						var active []HomePackStatistics
						for _, pack := range packs {
							if pack.Days[day] > 0 || pack.LaunchesByDay[day] > 0 {
								active = append(active, pack)
							}
						}
						return active
					}, func(pack HomePackStatistics) string { return pack.Key }, func(pack HomePackStatistics) {
						ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center)).Children(func() {
							ui.DynamicOn(func() *ui.Bitmap { return data().Icons[pack.Key] }, func(bmp *ui.Bitmap) {
								kit.InstanceIcon(bmp, 20)
							})
							kit.Label(pack.Name, kit.Caption).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
							kit.Label(func() string { return playDuration(pack.Days[p.selectedDay.Get()]) }, kit.Caption).Style(style.NoShrink(true), style.TextColor(kit.Muted))
						})
					})
				})
			})
		})
		ui.Column().Style(style.Grow(1), style.Basis(280), style.MinWidth(240), style.Shrink(1), style.Gap(16)).Children(func() {
			statisticsPanel(locales.GameDistribution(), func() {
				ui.Show(func() bool { return len(data().Statistics.Packs) == 0 }, func() {
					kit.EmptyState(kit.Cube, locales.NoPlayHistory(), "", nil)
				}, func() {
					ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
						ui.For(func() []HomePackStatistics { return data().Statistics.Packs }, func(pack HomePackStatistics) string { return pack.Key }, func(pack HomePackStatistics) {
							fraction := func() float64 {
								total := summary.Get().total
								if total <= 0 {
									return 0
								}
								return max(0, min(1, pack.Total/total))
							}
							ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
								ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center)).Children(func() {
									ui.DynamicOn(func() *ui.Bitmap { return data().Icons[pack.Key] }, func(bmp *ui.Bitmap) {
										kit.InstanceIcon(bmp, 28)
									})
									ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
										kit.Label(pack.Name, kit.Strong).Style(style.SingleLine(true), style.Ellipsis("…"))
										kit.Label(kit.MetaLine(playDuration(pack.Total), fmt.Sprintf(locales.Launches(), pack.Launches)), kit.Caption).Style(style.SingleLine(true), style.Ellipsis("…"))
									})
									kit.Label(func() string { return fmt.Sprintf("%.0f%%", fraction()*100) }, kit.Caption).Style(style.TextColor(kit.AccentText), style.NoShrink(true))
								})
								ui.Row().Style(style.Width(style.Fill), style.Height(6), style.Radius(kit.RadiusFull), style.Background(kit.LineSoft), style.Overflow(style.Clip)).Children(func() {
									ui.Show(func() bool { return fraction() > 0 }, func() {
										ui.Box().Style(
											style.Width(func() style.Length { return style.Percent(float32(fraction()) * 100) }),
											style.Height(6), style.Radius(kit.RadiusFull), style.Background(kit.Accent),
											ui.Animate(&ui.Transition{Animation: kit.MotionFast, Width: true}),
										)
									})
								})
							})
						})
					})
				})
			})
			statisticsPanel(locales.ActivityPattern(), func() { statisticsActivity(func() [24]float64 { return data().Statistics.Activity }) })
		})
	})
}

func statisticsMetric(label string, value func() string, hint string) {
	ui.Column().Style(style.Grow(1), style.Basis(180), style.MinWidth(160), style.Padding(16), style.Gap(6), style.Radius(kit.RadiusL), style.Background(kit.Surface), style.BorderWidth(1), style.BorderColor(kit.LineSoft)).Children(func() {
		kit.Label(label, kit.Caption).Style(style.TextColor(kit.Muted))
		kit.Label(value, kit.Heading).Style(style.SingleLine(true), style.NoShrink(true)).ContentTransition(kit.NumberMotion)
		kit.Label(hint, kit.Caption).Style(style.TextColor(kit.Muted), style.SingleLine(true))
	})
}

func statisticsPanel(title string, build func()) {
	ui.Column().Style(style.Width(style.Fill), style.Padding(16), style.Gap(8), style.Radius(kit.RadiusL), style.Background(kit.Surface), style.BorderWidth(1), style.BorderColor(kit.LineSoft)).Children(func() {
		kit.Label(title, kit.Strong)
		build()
	})
}

func statisticsBars(days func() [7]float64, mode *ui.Signal[int], height float32, selected *ui.Signal[int]) {
	axis := ui.NewMemo(func() struct {
		peak      float64
		labels    [4]string
		axisWidth float32
	} {
		peak := float64(0)
		for _, value := range days() {
			peak = max(peak, value)
		}
		unit, suffix := float64(1), ""
		if mode.Get() == 0 {
			unit, suffix = 3600, "h"
		}
		step := max(1, math.Ceil(peak/unit/3))
		peak = step * unit * 3
		var labels [4]string
		var axisWidth float32
		for i := range labels {
			labels[i] = fmt.Sprintf("%.0f%s", float64(3-i)*step, suffix)
			axisWidth = max(axisWidth, kit.TextWidth(labels[i], kit.Caption))
		}
		return struct {
			peak      float64
			labels    [4]string
			axisWidth float32
		}{peak: peak, labels: labels, axisWidth: axisWidth}
	})
	today := time.Now()
	ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Start), style.Padding(8, 8, 8, 0)).Children(func() {
		ui.Box().Style(style.Width(func() style.Length { return style.Px(axis.Get().axisWidth) }), style.Height(height), style.NoShrink(true)).Children(func() {
			for i := range 4 {
				kit.Label(func() string { return axis.Get().labels[i] }, kit.Caption).Style(
					style.Position(style.Absolute), style.Right(0),
					style.Top(float32(i)*height/3-kit.LinePx(kit.Caption)/2),
					style.SingleLine(true),
				)
			}
		})
		ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
			for i := range 4 {
				ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(float32(i)*height/3), style.Height(1), style.Background(kit.LineSoft)).PassThrough(true)
			}
			ui.Row().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
				for i := range 7 {
					button := ui.ButtonBase().Key(i).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Padding(0), style.Radius(kit.RadiusS)).OnClick(func() { selected.Set(i) })
					button.Tooltip(func() string {
						value := days()[i]
						if mode.Get() == 1 {
							return fmt.Sprintf(locales.Launches(), int(value))
						}
						return playDuration(value)
					})
					button.Children(func() {
						ui.Column().Style(style.Width(style.Fill), style.Gap(4), style.Align(style.Center)).Children(func() {
							reactiveChartBar(func() float64 { return days()[i] }, func() float64 { return axis.Get().peak }, height, func() bool { return selected.Get() == i })
							day := today.AddDate(0, 0, i-6).Weekday()
							label := []func() string{locales.Sun, locales.Mon, locales.Tue, locales.Wed, locales.Thu, locales.Fri, locales.Sat}[day]
							if i == 6 {
								label = locales.TodayCompact
							}
							kit.Label(label(), kit.Caption).Style(
								style.SingleLine(true), style.NoShrink(true),
								style.TextColor(func() style.Color {
									if selected.Get() == i {
										return kit.AccentText
									}
									return kit.Muted
								}),
							)
						})
					})
				}
			})
		})
	})
}

func statisticsActivity(activity func() [24]float64) {
	binsMemo := ui.NewMemo(func() struct {
		bins [12]float64
		peak float64
	} {
		var bins [12]float64
		var peak float64
		for hour, value := range activity() {
			bins[hour/2] += value
		}
		for _, value := range bins {
			peak = max(peak, value)
		}
		return struct {
			bins [12]float64
			peak float64
		}{bins: bins, peak: peak}
	})
	ui.Row().Style(style.Width(style.Fill), style.Gap(6), style.Padding(8, 8, 0, 8)).Children(func() {
		for i := range 12 {
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(4), style.Align(style.Center)).Children(func() {
				reactiveChartBar(func() float64 { return binsMemo.Get().bins[i] }, func() float64 { return binsMemo.Get().peak }, 72, func() bool { return false }).Tooltip(func() string {
					return fmt.Sprintf("%02d:00", i*2) + " · " + playDuration(binsMemo.Get().bins[i])
				})
				kit.Label(fmt.Sprintf("%02d", i*2), kit.Caption).Style(style.SingleLine(true), style.NoShrink(true), style.TextColor(kit.Muted))
			})
		}
	})
}

func reactiveChartBar(value, peak func() float64, height float32, active func() bool) ui.Element {
	return ui.Box().Style(style.Width(style.Fill), style.Height(height)).Children(func() {
		ui.Box().Style(
			style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(0),
			style.Height(func() style.Length {
				v, p := value(), peak()
				if v > 0 && p > 0 {
					return style.Px(max(4, height*float32(v/p)))
				}
				return style.Px(2)
			}),
			style.Background(func() style.Color {
				if value() > 0 && peak() > 0 {
					if active() {
						return kit.Accent
					}
					return kit.ChartMuted
				}
				return kit.LineColor
			}),
			ui.Animate(&ui.Transition{Animation: kit.MotionFast, Height: true, Colors: true}),
			style.Radius(3, 3, 0, 0),
		)
	})
}

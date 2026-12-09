package page

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

func homeUsage(usage func() HomeUsage) {
	kit.SectionHeader(locales.ResourceUsage(), func() { kit.MeterLegend(locales.Game(), locales.Other()) })
	metrics := ui.NewMemo(func() struct {
		cpuValue, cpuTip, memValue, memTip string
		cpuGame, cpuOther                  float64
		memGame, memOther                  float64
		valueWidth                         float32
		launcherCPU, launcherMemory        string
	} {
		s := usage()
		cpuValue, memValue := "—", "—"
		cpuTip, memTip := "", ""
		var cpuGame, cpuOther, memGame, memOther float64
		if s.Ready {
			cpuValue = fmt.Sprintf("%.0f / %.0f%%", s.CPUGame, s.CPUTotal)
			cpuGame, cpuOther = s.CPUGame/100, max(0, s.CPUTotal-s.CPUGame)/100
			cpuTip = fmt.Sprintf(locales.GameUsed(), s.CPUGame, s.CPUTotal)
		}
		if s.MemTotalMiB > 0 {
			memValue = fmt.Sprintf("%.1f / %.1f / %.0f GB", float64(s.MemGameMiB)/1024, float64(s.MemUsedMiB)/1024, float64(s.MemTotalMiB)/1024)
			memGame = float64(s.MemGameMiB) / float64(s.MemTotalMiB)
			memOther = float64(max(0, s.MemUsedMiB-s.MemGameMiB)) / float64(s.MemTotalMiB)
			memTip = fmt.Sprintf(locales.GameGbUsedGbTotalGb(), float64(s.MemGameMiB)/1024, float64(s.MemUsedMiB)/1024, float64(s.MemTotalMiB)/1024)
		}
		totalGB := float64(max(0, s.MemTotalMiB)) / 1024
		valueWidth := max(kit.W(80), kit.TextWidth("100 / 100%", kit.Caption), kit.TextWidth(fmt.Sprintf("%.1f / %.1f / %.0f GB", totalGB, totalGB, totalGB), kit.Caption))
		launcherCPU, launcherMemory := "CPU —", "—"
		if s.LauncherMiB > 0 {
			launcherCPU = fmt.Sprintf("CPU %.1f%%", max(0, s.CPULauncher))
			launcherMemory = fmt.Sprintf("%d MB", s.LauncherMiB)
		}
		return struct {
			cpuValue, cpuTip, memValue, memTip string
			cpuGame, cpuOther                  float64
			memGame, memOther                  float64
			valueWidth                         float32
			launcherCPU, launcherMemory        string
		}{
			cpuValue: cpuValue, cpuTip: cpuTip, memValue: memValue, memTip: memTip,
			cpuGame: cpuGame, cpuOther: cpuOther, memGame: memGame, memOther: memOther,
			valueWidth: valueWidth, launcherCPU: launcherCPU, launcherMemory: launcherMemory,
		}
	})
	valueWidth := func() float32 { return metrics.Get().valueWidth }
	homeUsageMeter("CPU",
		func() float64 { return metrics.Get().cpuGame },
		func() float64 { return metrics.Get().cpuOther },
		func() string { return metrics.Get().cpuValue },
		func() string { return metrics.Get().cpuTip },
		valueWidth,
	)
	homeUsageMeter(locales.MemoryLabel(),
		func() float64 { return metrics.Get().memGame },
		func() float64 { return metrics.Get().memOther },
		func() string { return metrics.Get().memValue },
		func() string { return metrics.Get().memTip },
		valueWidth,
	)
	launcherLabel := locales.Launcher()
	launcherLabelWidth := max(kit.W(40), kit.TextWidth(launcherLabel, kit.Caption)+kit.W(4))
	ui.Row().Style(style.Width(style.Fill), style.Height(kit.H(28, kit.Caption)), style.Margin(4, 0, 0, 0), style.Gap(8), style.Align(style.Center)).Children(func() {
		kit.Line(launcherLabel, kit.Caption).Style(style.Width(launcherLabelWidth), style.NoShrink(true))
		kit.Label(func() string { return metrics.Get().launcherCPU }, kit.Caption).Style(style.Grow(1), style.MinWidth(16), style.SingleLine(true), style.TextColor(kit.Text)).ContentTransition(kit.NumberMotion)
		kit.Label(func() string { return metrics.Get().launcherMemory }, kit.Caption).Style(style.Width(kit.W(80)), style.NoShrink(true), style.SingleLine(true), style.TextAlign(style.End), style.TextColor(kit.Text)).ContentTransition(kit.NumberMotion)
	})
}

func homeUsageMeter(label string, game, other func() float64, value, tooltip func() string, valueWidth func() float32) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Tooltip(tooltip).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(kit.H(18, kit.Caption)), style.Align(style.Center)).Children(func() {
			kit.Label(label, kit.Caption).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true))
			kit.Label(value, kit.Caption).Style(
				style.TextColor(kit.Text),
				style.Width(func() style.Length { return style.Px(valueWidth()) }),
				style.NoShrink(true), style.SingleLine(true), style.TextAlign(style.End),
			).ContentTransition(kit.NumberMotion)
		})
		g := func() float64 { return max(0, min(1, game())) }
		o := func() float64 { return max(0, min(1-g(), other())) }
		ui.Row().Style(style.Width(style.Fill), style.Height(6), style.Radius(kit.RadiusFull), style.Background(kit.LineSoft), style.Overflow(style.Clip)).Children(func() {
			ui.Show(func() bool { return g() > 0 }, func() {
				ui.Box().Style(
					style.Width(func() style.Length { return style.Percent(float32(g()) * 100) }),
					style.Height(6), style.Radius(kit.RadiusFull), style.Background(kit.Accent),
					ui.Animate(&ui.Transition{Animation: kit.MotionFast, Width: true}),
				)
			})
			ui.Show(func() bool { return g() > 0 && o() > 0 }, func() {
				ui.Box().Style(style.Width(2), style.Height(6), style.NoShrink(true))
			})
			ui.Show(func() bool { return o() > 0 }, func() {
				ui.Box().Style(
					style.Width(func() style.Length { return style.Percent(float32(o()) * 100) }),
					style.Height(6), style.Radius(kit.RadiusFull), style.Background(kit.ProgressMuted), style.Shrink(1),
					ui.Animate(&ui.Transition{Animation: kit.MotionFast, Width: true}),
				)
			})
		})
	})
}

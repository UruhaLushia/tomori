package app

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

const (
	fpsSampleInterval = 250 * time.Millisecond
	fpsChartDuration  = 10 * time.Second
	fpsSampleLimit    = int(fpsChartDuration / fpsSampleInterval)
)

type fpsSample struct {
	fps   float64
	frame float64
}

func (a *app) fpsChanged() {
	a.saveConfig()
	if a.cfg.Appearance.ShowFPS {
		a.openFPSWindow()
	} else {
		a.closeFPSWindow()
	}
}

func (a *app) openFPSWindow() {
	if a.win == nil || a.fpsWindow != nil {
		return
	}
	a.resetFPS()
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:           locales.FpsDebug(),
		Width:           230,
		Height:          150,
		MinWidth:        200,
		MinHeight:       135,
		Frameless:       true,
		CornerRadius:    8,
		DisableResize:   true,
		Parent:          a.win,
		AlwaysOnTop:     true,
		SkipTaskbar:     true,
		BackgroundColor: kit.HexColor(kit.Window),
		Content:         ui.View(a.fpsDebugView),
	})
	a.fpsWindow = w
	w.OnClosed(func() {
		if a.fpsWindow == w {
			a.fpsWindow = nil
		}
		if a.fpsCancel != nil {
			a.fpsCancel()
			a.fpsCancel = nil
		}
		closing := a.fpsWindowClosing
		a.fpsWindowClosing = false
		if !closing && a.cfg != nil && a.cfg.Appearance.ShowFPS {
			a.cfg.Appearance.ShowFPS = false
			a.saveConfig()
		}
	})
}

func (a *app) closeFPSWindow() {
	if a.fpsWindow == nil {
		return
	}
	a.fpsWindowClosing = true
	w := a.fpsWindow
	a.fpsWindow = nil
	w.Close()
}

func (a *app) resetFPS() {
	a.fpsMu.Lock()
	a.fpsFrameStart = time.Time{}
	a.fpsFrameCount = 0
	a.fpsWarmup = false
	a.fpsSamples = nil
	a.fpsAccelerated = false
	a.fpsMu.Unlock()
}

func (a *app) fpsMeter() {
	ui.Show(func() bool {
		a.cfgRev.Get()
		return a.cfg.Appearance.ShowFPS
	}, func() {
		ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill)).PassThrough(true).Draw(func(p *ui.Painter, _ ui.Rect) {
			// Keep requesting frames independently of GTK's sometimes stale 60 Hz
			// frame-clock rate; the compositor still presents at the display rate.
			p.AnimationFrame()
			a.fpsMu.Lock()
			a.fpsAccelerated = p.Accelerated()
			a.fpsMu.Unlock()
			a.recordFPSFrame(p.Now())
		})
	})
}

func (a *app) recordFPSFrame(now time.Time) {
	a.fpsMu.Lock()
	if a.fpsFrameStart.IsZero() {
		a.fpsFrameStart = now
	}
	a.fpsFrameCount++
	if elapsed := now.Sub(a.fpsFrameStart); elapsed >= fpsSampleInterval {
		sample := fpsSample{
			fps:   float64(a.fpsFrameCount) / elapsed.Seconds(),
			frame: elapsed.Seconds() * 1000 / float64(a.fpsFrameCount),
		}
		// The first interval includes opening the debug window and is often a
		// startup transient rather than the steady-state frame rate.
		if a.fpsWarmup {
			a.fpsSamples = append(a.fpsSamples, sample)
		} else {
			a.fpsWarmup = true
		}
		if len(a.fpsSamples) > fpsSampleLimit {
			a.fpsSamples = a.fpsSamples[len(a.fpsSamples)-fpsSampleLimit:]
		}
		a.fpsFrameStart = now
		a.fpsFrameCount = 0
	}
	a.fpsMu.Unlock()
}

func (a *app) fpsSamplesCopy() []fpsSample {
	a.fpsMu.Lock()
	defer a.fpsMu.Unlock()
	return append([]fpsSample(nil), a.fpsSamples...)
}

func (a *app) fpsDebugView() {
	c := ui.Current()
	ui.Effect(func() { c.SetTheme(kit.Theme()) })
	var tick func()
	tick = func() {
		a.fpsCancel = c.After(100*time.Millisecond, func() {
			if a.fpsWindow == nil || a.ctx.Err() != nil {
				return
			}
			a.bump(a.fpsRev)
			tick()
		})
	}
	tick()
	ui.OnCleanup(func() {
		if a.fpsCancel != nil {
			a.fpsCancel()
			a.fpsCancel = nil
		}
	})

	latest := ui.NewMemo(func() fpsSample {
		a.fpsRev.Get()
		samples := a.fpsSamplesCopy()
		if len(samples) > 0 {
			return samples[len(samples)-1]
		}
		return fpsSample{}
	})
	accelerated := func() string {
		a.fpsRev.Get()
		a.fpsMu.Lock()
		acc := a.fpsAccelerated
		a.fpsMu.Unlock()
		if acc {
			return "GPU"
		}
		return "CPU"
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(5), s.Gap(3), s.Background(kit.Surface)).DragWindow().Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(15), s.Align(s.Center), s.Gap(6)).Children(func() {
			kit.Label(func() string { return fmt.Sprintf("FPS %.1f", latest.Get().fps) }, kit.Strong)
			kit.Label(func() string { return fmt.Sprintf("%.1f ms", latest.Get().frame) }, kit.Caption).Style(s.TextColor(kit.Text.Alpha(.72)))
			kit.Label(accelerated, kit.Caption).Style(s.TextColor(kit.Text.Alpha(.72)))
		})
		a.fpsChart()
	})
}

func (a *app) fpsChart() {
	chart := ui.Box().Style(s.Grow(1), s.MinHeight(90), s.Width(s.Fill), s.Background(kit.InsetColor), s.BorderWidth(1), s.BorderColor(kit.LineColor), s.Radius(kit.RadiusM), s.Padding(4)).Draw(func(p *ui.Painter, r ui.Rect) {
		samples := a.fpsSamplesCopy()
		if r.W <= 0 || r.H <= 0 {
			return
		}
		const labelWidth, timeLabelHeight = float32(27), float32(15)
		plot := ui.Rect{X: r.X + labelWidth, Y: r.Y + 4, W: r.W - labelWidth, H: r.H - timeLabelHeight - 4}
		if plot.W <= 0 || plot.H <= 0 {
			return
		}
		minValue, maxValue := 0.0, 60.0
		if len(samples) > 0 {
			observedMin, observedMax := samples[0].fps, samples[0].fps
			for _, sample := range samples[1:] {
				observedMin = min(observedMin, sample.fps)
				observedMax = max(observedMax, sample.fps)
			}
			step := 5.0
			if observedMax-observedMin >= 40 {
				step = 10
			}
			minValue = max(0, math.Floor(observedMin/step)*step)
			maxValue = math.Ceil(observedMax/step) * step
			for maxValue-minValue < 4*step {
				if minValue >= step {
					minValue -= step
				}
				if maxValue-minValue < 4*step {
					maxValue += step
				}
			}
		}
		gridColor := kit.LineColor
		for i := 1; i < 4; i++ {
			y := plot.Y + plot.H*float32(i)/4
			p.Line(plot.X, y, plot.X+plot.W, y, 1, gridColor)
		}
		fontSize := kit.FontPx(kit.Caption)
		textStyle := s.Of(s.FontSize(fontSize))
		labelColor := kit.Text.Alpha(.68)
		for i := 0; i <= 4; i++ {
			value := minValue + (maxValue-minValue)*float64(4-i)/4
			y := plot.Y + plot.H*float32(i)/4
			switch i {
			case 0:
				y += 1
			case 4:
				y -= fontSize
			default:
				y -= fontSize / 2
			}
			p.Text(p.ShapeText(fmt.Sprintf("%.0f", value), textStyle, 0), r.X, y, labelColor)
		}
		if len(samples) == 0 {
			return
		}
		points := make([][2]float32, len(samples))
		valueRange := maxValue - minValue
		for i, sample := range samples {
			x := plot.X + plot.W*float32(i)/float32(max(1, len(samples)-1))
			y := plot.Y + plot.H - float32((sample.fps-minValue)/valueRange)*plot.H
			points[i] = [2]float32{x, y}
		}
		p.StrokePolyline(points, 3, kit.AccentText)
		for i, label := range []string{"-10s", "-5s", "now"} {
			x := plot.X + plot.W*float32(i)/2
			layout := p.ShapeText(label, textStyle, 0)
			switch i {
			case 1:
				x -= layout.Width / 2
			case 2:
				x -= layout.Width
			}
			p.Text(layout, x, plot.Y+plot.H+2, labelColor)
		}
	})
	ui.Effect(func() {
		a.fpsRev.Get()
		kit.Theme()
		chart.Repaint()
	})
}

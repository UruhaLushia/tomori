package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/locales"
)

func (p *Instances) instanceHeader(vFn func() minecraft.Instance, data func() InstancesData, actions InstancesActions) {
	ui.Watch(func() string { return vFn().Key() }, func(key, _ string) {
		if key != "" && actions.LoadIcon != nil {
			actions.LoadIcon(ui.Untrack(vFn))
		}
	})
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(kit.Gap())).Children(func() {
		ui.Show(func() bool { return !p.inline.Get() }, func() {
			kit.BackBar(locales.Library(), func() { p.leaveDetail(actions) }, nil)
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(func() struct {
				icon *ui.Bitmap
				size float32
			} {
				sz := float32(48)
				if kit.Compact() {
					sz = 40
				}
				return struct {
					icon *ui.Bitmap
					size float32
				}{data().Icons[vFn().Key()], sz}
			}, func(st struct {
				icon *ui.Bitmap
				size float32
			}) {
				kit.InstanceIcon(st.icon, st.size)
			})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(4)).Children(func() {
				kit.Line(func() string { return vFn().Name }, kit.Heading).ContentTransition(kit.ValueMotion)
				instanceStatus(vFn, data)
			})
			ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Show(func() bool { return !kit.Compact() }, func() {
					kit.IconButton(kit.Folder, false, func() {
						actions.Open(instanceRoot(ui.Untrack(vFn), ui.Untrack(data)))
					}).Label(locales.OpenFolder()).Tooltip(locales.OpenFolder())
					kit.IconButton(kit.Sliders, false, func() {
						actions.Settings(ui.Untrack(vFn).Key())
					}).Label(locales.InstanceSettings()).Tooltip(locales.InstanceSettings())
				})
				p.instanceIconMenu(vFn, data, actions)
				instanceLaunchButton(vFn, data, actions)
			})
		})
		p.contentTabs(data, actions)
	})
}

func instanceActivity(v minecraft.Instance, data InstancesData) InstanceActivity {
	if data.Activity == nil {
		return InstanceActivity{}
	}
	return data.Activity(v.Key())
}

func instanceStatus(vFn func() minecraft.Instance, data func() InstancesData) {
	statusKind := func() int {
		a := instanceActivity(vFn(), data())
		switch {
		case a.Canceling, a.Finishing:
			return 1
		case a.Running:
			return 2
		case a.Active:
			return 1
		default:
			return 0
		}
	}
	ui.Show(func() bool { return statusKind() != 0 }, func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(kit.LinePx(kit.Caption)), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(statusKind, func(kind int) {
				switch kind {
				case 1:
					ui.Spinner().Key("status-spinner").Style(s.Width(12), s.Height(12), s.TextColor(kit.Accent))
				case 2:
					kit.StatusDot(kit.Green)
				}
			})
			kit.Line(func() string {
				a := instanceActivity(vFn(), data())
				switch {
				case a.Canceling:
					return locales.Stopping()
				case a.Finishing:
					return locales.RunningPostExitCommands()
				case a.Running:
					return locales.Running3()
				case a.Active:
					if a.Status != "" {
						return a.Status
					}
					return locales.Launching()
				default:
					return ""
				}
			}, kit.Caption).Style(s.Shrink(1)).ContentTransition(kit.ValueMotion)
		})
	})
}

func instanceLaunchButton(vFn func() minecraft.Instance, data func() InstancesData, actions InstancesActions) {
	type buttonKey struct {
		state   int
		compact bool
	}
	ui.DynamicOn(func() buttonKey {
		a := instanceActivity(vFn(), data())
		st := 0
		switch {
		case a.Canceling:
			st = 1
		case a.Finishing:
			st = 2
		case a.Running:
			st = 3
		case a.Active:
			st = 4
		}
		return buttonKey{state: st, compact: kit.Compact()}
	}, func(bk buttonKey) {
		launch := func() {
			if actions.Launch != nil {
				actions.Launch(ui.Untrack(vFn).Key())
			}
		}
		stop := func() {
			if actions.Stop != nil {
				actions.Stop(ui.Untrack(vFn).Key())
			}
		}
		label, icon, face, click := locales.LaunchGame(), kit.Play, kit.LaunchPrimary, launch
		switch bk.state {
		case 1:
			label, icon, face, click = locales.StopGame(), kit.Stop, kit.LaunchDanger, stop
		case 2:
			label, icon, face, click = locales.CancelCommand(), kit.Close, kit.LaunchSecondary, stop
		case 3:
			label, icon, face, click = locales.StopGame(), kit.Stop, kit.LaunchDanger, stop
		case 4:
			label, icon, face, click = locales.CancelLaunch(), kit.Close, kit.LaunchSecondary, stop
		}
		button := kit.LaunchButton(face, icon, label, click).Disabled(func() bool {
			if bk.state == 1 {
				return true
			}
			if bk.state != 0 {
				return false
			}
			v, d := vFn(), data()
			busy := d.InstanceBusy
			if d.InUse != nil {
				busy = d.InUse(v.Key())
			}
			return d.Busy || busy || !v.CanLaunch()
		})
		if bk.compact {
			button.Style(s.Width(kit.W(128)))
		}
	})
}

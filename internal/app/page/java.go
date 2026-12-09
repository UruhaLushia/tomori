package page

import (
	"fmt"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/java"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type JavaData struct {
	Java                            []java.Runtime
	JavaLoading, JavaDownloading    bool
	JavaDownloadOpen                *ui.Signal[bool]
	DownloadRequest                 *java.DownloadRequest
	RescanJava, BrowseJava, AddJava func()
	CanDeleteJava                   func(java.Runtime) bool
	DeleteJava                      func(java.Runtime)
	DownloadJava                    func(java.DownloadRequest)
}

func Java(cfg *config.Config, rev *ui.Signal[uint64], data func() JavaData, save func()) {
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(24)).Children(func() {
		javaSettings(func() *config.Config { return cfg }, rev, data, save)
	})
}

func javaSettings(cfg func() *config.Config, rev *ui.Signal[uint64], data func() JavaData, save func()) {
	mode, commitMode := bindReader(func() string {
		readRev(rev)
		c := cfg()
		if c.Java.Mode == "" {
			return c.Java.SelectionMode()
		}
		return c.Java.Mode
	}, func(v string) { cfg().Java.Mode = v }, save)
	javaPath, commitJavaPath := bindReader(func() string {
		readRev(rev)
		return cfg().Java.Path
	}, func(v string) { cfg().Java.Path = v }, save)
	ignoreCompat, commitIgnoreCompat := bindReader(func() bool {
		readRev(rev)
		return cfg().Java.IgnoreCompatibility
	}, func(v bool) { cfg().Java.IgnoreCompatibility = v }, save)
	autoDownload, commitAutoDownload := bindReader(func() bool {
		readRev(rev)
		return cfg().Java.AutoDownload
	}, func(v bool) { cfg().Java.AutoDownload = v }, save)
	versionRev := ui.NewSignal[uint64](0)

	kit.FormGroup(locales.Runtime(), nil, func() {
		kit.FormRow(locales.SelectionMode(), "", func() {
			kit.SegmentedValues(mode, []kit.SelectOption[string]{
				{Value: "auto", Label: locales.Automatic()},
				{Value: "version", Label: locales.ByGameVersion()},
				{Value: "custom", Label: locales.Custom()},
			}, commitMode)
		})
		ui.Show(func() bool { return mode.Get() == "custom" }, func() {
			kit.FoldMotion(ui.Column().Style(s.Width(s.Fill))).Children(func() {
				kit.Divider()
				kit.FormRow(locales.JavaPath(), "", func() {
					kit.Input(javaPath).OnChange(commitJavaPath).Style(s.Width(kit.W(240)), s.Height(kit.ControlH()), s.MinWidth(0)).Label(locales.JavaPath())
					kit.IconButton(kit.Folder, false, func() {
						if fn := data().BrowseJava; fn != nil {
							fn()
						}
					}).Label(locales.ChooseJavaExecutable()).Tooltip(locales.ChooseJavaExecutable()).Disabled(func() bool { return data().BrowseJava == nil })
				})
			})
		})
		kit.Divider()
		kit.FormRow(locales.SkipJavaCompatibilityChecks(), "", func() {
			kit.Switch(ignoreCompat).Label(locales.SkipJavaCompatibilityChecks()).OnChange(commitIgnoreCompat)
		})
	})

	kit.FormGroup(locales.DiscoveredJavaRuntimes(), func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			kit.Ghost(locales.AddJava(), func() {
				if fn := data().AddJava; fn != nil {
					fn()
				}
			}).Style(s.Height(kit.TabH())).Disabled(func() bool { return data().AddJava == nil })
			kit.Ghost(func() string {
				if data().JavaLoading {
					return locales.Scanning()
				}
				return locales.Scan()
			}, func() {
				if fn := data().RescanJava; fn != nil {
					fn()
				}
			}).Style(s.Height(kit.TabH())).Disabled(func() bool {
				d := data()
				return d.JavaLoading || d.RescanJava == nil
			})
		})
	}, func() {
		ui.Show(func() bool { return len(data().Java) == 0 }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(kit.RowDoubleH()), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Show(func() bool { return data().JavaLoading }, func() {
					ui.Spinner().Style(s.Width(16), s.Height(16))
					kit.Line(locales.Scanning2(), kit.Caption)
				}, func() {
					kit.Line(locales.NoJavaInstallationFoundSpecifyAPathManuallyOrEnableAutomaticDownloads(), kit.Caption)
				})
			})
		})
		ui.For(func() []java.Runtime { return data().Java }, func(r java.Runtime) string { return r.Path }, func(runtime java.Runtime) {
			selected := func() bool {
				readRev(rev)
				versionRev.Get()
				_ = mode.Get()
				_ = javaPath.Get()
				return cfg().Java.RuntimePath(runtime.Major) == runtime.Path
			}
			use := func() {
				c := cfg()
				if c.Java.Mode == "version" {
					if c.Java.Versions == nil {
						c.Java.Versions = make(map[int]string)
					}
					c.Java.Versions[runtime.Major] = runtime.Path
					versionRev.Update(func(v uint64) uint64 { return v + 1 })
				} else {
					c.Java.Mode, c.Java.Path = "custom", runtime.Path
					mode.Set("custom")
					javaPath.Set(runtime.Path)
				}
				if save != nil {
					save()
				}
			}
			kit.ListRow(kit.Row{
				Key:      runtime.Path,
				Title:    runtime.Label(),
				Subtitle: kit.MiddleEllipsis(runtime.Path, 64),
				Lead:     func() { kit.IconBadge(kit.Coffee, 32) },
			}, func(bool) {
				ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Show(func() bool {
						d := data()
						return d.CanDeleteJava != nil && d.CanDeleteJava(runtime) && d.DeleteJava != nil
					}, func() {
						open := ui.NewSignal(false)
						button := kit.IconButton(kit.Trash, false, func() { open.Set(true) }).
							Label(locales.Delete()).Tooltip(locales.Delete()).Disabled(func() bool { return data().JavaDownloading })
						ui.PopoverBase(button, open, func(panel ui.Element) {
							kit.PopupPanel(panel, 240, button).Style(s.Padding(12))
							panel.Children(func() {
								kit.Label(fmt.Sprintf(locales.ConfirmDeleteJavaRuntime(), runtime.Label()), kit.Body).Style(s.NoWrap(false), s.MaxLines(2))
								ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Justify(s.End)).Children(func() {
									kit.Danger(locales.Delete(), func() {
										open.Set(false)
										if fn := data().DeleteJava; fn != nil {
											fn(runtime)
										}
									})
								})
							})
						}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4, EdgeMargin: 8})
					})
					ui.Show(selected, func() {
						kit.Badge(locales.Selected2(), kit.AccentTone)
					}, func() {
						kit.Button(locales.Use(), use).Style(s.Height(kit.TabH()))
					})
				})
			}).Style(s.Margin(0, -8))
		})
	})

	kit.FormGroup(locales.DownloadsPage(), nil, func() {
		kit.FormRow(locales.AutomaticallyDownloadJava(), "", func() {
			kit.Switch(autoDownload).Label(locales.AutomaticallyDownloadJava()).OnChange(commitAutoDownload)
		})
		ui.Show(func() bool {
			d := data()
			return d.JavaDownloadOpen != nil && d.DownloadRequest != nil && d.DownloadJava != nil
		}, func() {
			kit.Divider()
			kit.FormRow(locales.ManualDownloadJava(), "", func() {
				kit.Ghost(locales.Select(), func() {
					if open := data().JavaDownloadOpen; open != nil {
						open.Set(true)
					}
				}).Style(s.Height(kit.TabH())).Disabled(func() bool { return data().JavaDownloading })
			})
		})
	})

	ui.Show(func() bool {
		d := data()
		return d.JavaDownloadOpen != nil && d.DownloadRequest != nil && d.DownloadJava != nil
	}, func() {
		javaDownloadDialog(data)
	})
}

func javaDownloadDialog(data func() JavaData) {
	d0 := ui.Untrack(data)
	open := d0.JavaDownloadOpen
	close := func() { open.Set(false) }

	normalizeRequest := func(req *java.DownloadRequest) java.DownloadRequest {
		var r java.DownloadRequest
		if req != nil {
			r = *req
		}
		if r.Distribution == "" {
			r.Distribution = java.DistributionMojang
		}
		info, ok := java.DistributionInfoFor(r.Distribution)
		if !ok {
			r.Distribution = java.DistributionMojang
			info, _ = java.DistributionInfoFor(r.Distribution)
		}
		if r.PackageType == "" {
			r.PackageType = java.PackageJRE
		}
		if !info.HasJRE && r.PackageType != java.PackageJDK {
			r.PackageType = java.PackageJDK
		}
		if r.Major == 0 {
			r.Major = 17
		}
		return r
	}

	initReq := normalizeRequest(d0.DownloadRequest)
	dist := ui.NewSignal(initReq.Distribution)
	pkg := ui.NewSignal(initReq.PackageType)
	major := ui.NewSignal(initReq.Major)

	ui.Watch(open.Get, func(isOpen, _ bool) {
		if !isOpen {
			return
		}
		r := normalizeRequest(data().DownloadRequest)
		dist.Set(r.Distribution)
		pkg.Set(r.PackageType)
		major.Set(r.Major)
	})

	distributions := make([]kit.SelectOption[java.Distribution], 0, len(java.SupportedDistributions()))
	for _, distribution := range java.SupportedDistributions() {
		distributions = append(distributions, kit.SelectOption[java.Distribution]{Value: distribution.Value, Label: distribution.Label})
	}
	majors := make([]kit.SelectOption[int], 0, len(java.SupportedMajors()))
	for _, m := range java.SupportedMajors() {
		majors = append(majors, kit.SelectOption[int]{Value: m, Label: fmt.Sprintf("Java %d", m)})
	}

	downloading := func() bool { return data().JavaDownloading }

	kit.Dialog(open, kit.DialogS, func(back, panel ui.Element) {
		panel.Children(func() {
			kit.DialogHeader(locales.DownloadJava(), close)
			kit.Select(dist, func() string {
				if info, ok := java.DistributionInfoFor(dist.Get()); ok {
					return info.Label
				}
				return string(dist.Get())
			}, distributions, 160, 220, func() {
				if distribution, ok := java.DistributionInfoFor(dist.Peek()); ok && !distribution.HasJRE {
					pkg.Set(java.PackageJDK)
				} else if pkg.Peek() == "" {
					pkg.Set(java.PackageJRE)
				}
			}).Style(s.Width(s.Fill), s.MinWidth(0)).Label(locales.JavaDistribution()).Disabled(downloading)

			kit.Select(pkg, func() string {
				if pkg.Get() == java.PackageJDK {
					return "JDK"
				}
				return "JRE"
			}, func() []kit.SelectOption[java.PackageType] {
				packages := make([]kit.SelectOption[java.PackageType], 0, 2)
				if distribution, ok := java.DistributionInfoFor(dist.Get()); ok && distribution.HasJRE {
					packages = append(packages, kit.SelectOption[java.PackageType]{Value: java.PackageJRE, Label: "JRE"})
				}
				packages = append(packages, kit.SelectOption[java.PackageType]{Value: java.PackageJDK, Label: "JDK"})
				return packages
			}, 160, 220, nil).Style(s.Width(s.Fill), s.MinWidth(0)).Label(locales.JavaPackageType()).Disabled(downloading)

			kit.Select(major, func() string {
				return fmt.Sprintf("Java %d", major.Get())
			}, majors, 160, 220, nil).Style(s.Width(s.Fill), s.MinWidth(0)).Label(locales.JavaVersion()).Disabled(downloading)

			kit.DialogFooter(func() {
				kit.Button(locales.Cancel(), close).Disabled(downloading)
				kit.Primary(func() string {
					if downloading() {
						return locales.Downloading()
					}
					return locales.DownloadJava()
				}, func() {
					req := java.DownloadRequest{
						Distribution: dist.Peek(),
						PackageType:  pkg.Peek(),
						Major:        major.Peek(),
					}
					d := data()
					if d.DownloadRequest != nil {
						*d.DownloadRequest = req
					}
					close()
					if d.DownloadJava != nil {
						d.DownloadJava(req)
					}
				}).Disabled(downloading)
			})
		})
	})
}

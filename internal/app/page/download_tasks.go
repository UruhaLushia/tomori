package page

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/network/download"
	"github.com/UruhaLushia/tomori/internal/storage"
	"github.com/UruhaLushia/tomori/locales"
)

type DownloadJob struct {
	ID                   uint64
	Title, Status, Error string
	Active, Canceling    bool
	Done, Total          int64
	BytesPerSecond       float64
	FilesDone            int
	Files                []download.TaskProgress
	Revision             uint64
	Space                *storage.Report
}

func (d DownloadJob) Fraction() float64 {
	if d.Total > 0 {
		return min(1, float64(d.Done)/float64(d.Total))
	}
	if len(d.Files) > 0 {
		return float64(d.FilesDone) / float64(len(d.Files))
	}
	return 0
}

type DownloadTasks struct{}

func (p *DownloadTasks) View(trigger ui.Element, open *ui.Signal[bool], jobs func() []DownloadJob, cancel func(uint64)) {
	c := ui.Current()
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		winSize := c.Size()
		kit.PopupPanel(panel, kit.W(320), trigger).Style(
			s.MinWidth(0),
			s.MaxWidth(func() s.Length { return s.Px(max(0, winSize.Get().Width-16)) }),
			s.MaxHeight(func() s.Length {
				anchor := trigger.Bounds()
				return s.Px(max(0, min(360, winSize.Get().Height-anchor.Y-anchor.H-12)))
			}),
		).Label(locales.Downloads4())

		panel.Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinHeight(kit.ControlH()), s.Padding(0, 8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				kit.Line(locales.Downloads4(), kit.Strong).Style(s.Grow(1))
			})
			ui.Show(func() bool { return len(jobs()) == 0 }, func() {
				kit.Label(locales.NoDownloads(), kit.Body).Style(s.TextColor(kit.Muted), s.Padding(8))
			}, func() {
				ui.ScrollView().Scrollbars(false).Style(s.MinHeight(0), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						ui.For(jobs, func(j DownloadJob) uint64 { return j.ID }, func(initial DownloadJob) {
							job := ui.NewMemoFunc(func() DownloadJob {
								for _, j := range jobs() {
									if j.ID == initial.ID {
										return j
									}
								}
								return initial
							}, func(a, b DownloadJob) bool {
								return a.ID == b.ID && a.Revision == b.Revision &&
									a.Done == b.Done && a.Total == b.Total &&
									a.Active == b.Active && a.Canceling == b.Canceling &&
									a.Status == b.Status && a.Error == b.Error &&
									a.BytesPerSecond == b.BytesPerSecond &&
									a.FilesDone == b.FilesDone && a.Space == b.Space &&
									len(a.Files) == len(b.Files)
							})
							ui.Show(func() bool {
								js := jobs()
								return len(js) > 0 && js[0].ID != initial.ID
							}, func() {
								kit.Divider().Style(s.Margin(4, 8))
							})
							downloadTaskRow(initial.ID, job, cancel)
						})
					})
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4, EdgeMargin: 8})
}

func downloadTaskRow(id uint64, job *ui.Memo[DownloadJob], cancel func(uint64)) {
	expanded := ui.NewSignal(false)
	showAll := ui.NewSignal(false)

	sizeText := func() string {
		j := job.Get()
		return fmt.Sprintf("%s / %s", transferSize(j.Done), transferSize(j.Total))
	}
	statusText := func() string {
		j := job.Get()
		st := j.Status
		if len(j.Files) > 0 {
			st += fmt.Sprintf(" · %d / %d", j.FilesDone, len(j.Files))
		}
		return st
	}

	kit.PresenceMotion(kit.LayoutMotion(ui.Column().Key(id).Style(s.Width(s.Fill), s.Padding(4, 8), s.Gap(4), s.Radius(kit.RadiusM)))).Children(func() {
		kit.RowButton("", false, func() { expanded.Set(!expanded.Peek()) }).
			Style(s.Width(s.Fill), s.MinHeight(kit.TabH()), s.Gap(8)).
			Label(func() string { return job.Get().Title }).
			Expanded(expanded).
			Children(func() {
				kit.Line(func() string { return job.Get().Title }, kit.Strong).Style(s.Grow(1)).Tooltip(func() string { return job.Get().Title })
				ui.Icon(kit.ChevronRight).Style(
					s.FontSize(12),
					s.TextColor(kit.Muted),
					s.When(expanded, s.Rotate(90)),
					ui.Animate(&ui.Transition{Animation: kit.MotionMove, Pose: true}),
				)
			})

		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			kit.Line(statusText, kit.Caption).
				Style(
					s.Grow(1),
					s.TextColor(kit.Muted),
					s.When(func() bool { return job.Get().Error != "" }, s.TextColor(kit.Red)),
				).
				Tooltip(statusText).
				ContentTransition(kit.ValueMotion)
			ui.Show(func() bool {
				j := job.Get()
				return !j.Active && j.Total > 0
			}, func() {
				kit.Line(sizeText, kit.Caption).Tooltip(sizeText)
			})
		})

		ui.Show(func() bool { return job.Get().Active }, func() {
			kit.FoldMotion(kit.Progress(func() float64 { return job.Get().Fraction() })).
				Key("task-progress").
				Style(s.Width(s.Fill), s.Height(4))
		})

		ui.Show(expanded, func() {
			kit.FoldMotion(ui.Column().Key("task-details").Style(s.Width(s.Fill), s.Gap(8))).Children(func() {
				ui.Show(func() bool { return job.Get().Space != nil }, func() {
					SpaceSummary(func() SpaceData {
						if sp := job.Get().Space; sp != nil {
							return SpaceData{Report: *sp}
						}
						return SpaceData{}
					})
				})
				downloadFileList(job, showAll)
				ui.Show(func() bool { return job.Get().Error != "" }, func() {
					kit.ErrorText(func() string { return job.Get().Error })
				})
			})
		})

		ui.Show(func() bool { return job.Get().Active }, func() {
			kit.LayoutMotion(ui.Row().Key("task-footer").Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
				kit.Line(func() string { return transferSize(int64(job.Get().BytesPerSecond)) + "/s" }, kit.Caption).Style(s.Grow(1))
				ui.Show(func() bool { return job.Get().Total > 0 }, func() {
					kit.Line(sizeText, kit.Caption).Tooltip(sizeText)
				})
				cancelLabel := func() string {
					if job.Get().Canceling {
						return locales.Canceling()
					}
					return locales.CancelDownload()
				}
				kit.IconButton(kit.Close, false, func() { cancel(id) }).
					Style(s.Size(28, 28)).
					Label(func() string { return job.Get().Title + " · " + cancelLabel() }).
					Tooltip(cancelLabel).
					Disabled(func() bool { return job.Get().Canceling })
			})
		})
	})
}

func previewFiles(files []download.TaskProgress) []download.TaskProgress {
	var out []download.TaskProgress
	for _, state := range []download.TaskState{download.TaskDownloading, download.TaskChecking, download.TaskFailed, download.TaskQueued, download.TaskCanceled, download.TaskCompleted} {
		for _, file := range files {
			if file.State == state {
				out = append(out, file)
				if len(out) == 5 {
					return out
				}
			}
		}
	}
	return out
}

func downloadFileList(job *ui.Memo[DownloadJob], showAll *ui.Signal[bool]) {
	lookup := func(path string, hint int, files []download.TaskProgress, fallback download.TaskProgress) download.TaskProgress {
		if hint >= 0 && hint < len(files) && files[hint].Task.Path == path {
			return files[hint]
		}
		for _, f := range files {
			if f.Task.Path == path {
				return f
			}
		}
		return fallback
	}

	preview := ui.NewMemoFunc(func() []download.TaskProgress {
		return previewFiles(job.Get().Files)
	}, func(a, b []download.TaskProgress) bool {
		return slices.EqualFunc(a, b, func(x, y download.TaskProgress) bool {
			return x.Task.Path == y.Task.Path
		})
	})

	ui.Show(func() bool { return showAll.Get() && len(job.Get().Files) > 5 }, func() {
		list := ui.List(func() []download.TaskProgress { return job.Get().Files }, func(f download.TaskProgress) string { return f.Task.Path }, func(initial download.TaskProgress, r ui.ListRow) {
			file := ui.NewMemoFunc(func() download.TaskProgress {
				return lookup(initial.Task.Path, r.Index(), job.Get().Files, initial)
			}, func(a, b download.TaskProgress) bool {
				return a.State == b.State && a.Done == b.Done && a.Task.Size == b.Task.Size && a.Task.Path == b.Task.Path
			})
			downloadFile(file)
		})
		kit.PresenceMotion(list.Style(s.Height(320), s.Width(s.Fill), s.Padding(0, 12, 0, 0)).Element).Key("all-download-files").Scrollbars(false)
	}, func() {
		ui.Show(func() bool { return len(job.Get().Files) > 0 }, func() {
			kit.PresenceMotion(ui.Column().Key("download-files-preview").Style(s.Width(s.Fill))).Children(func() {
				ui.For(preview, func(f download.TaskProgress) string { return f.Task.Path }, func(initial download.TaskProgress) {
					file := ui.NewMemoFunc(func() download.TaskProgress {
						return lookup(initial.Task.Path, -1, job.Get().Files, initial)
					}, func(a, b download.TaskProgress) bool {
						return a.State == b.State && a.Done == b.Done && a.Task.Size == b.Task.Size && a.Task.Path == b.Task.Path
					})
					downloadFile(file)
				})
			})
		})
	})

	ui.Show(func() bool { return len(job.Get().Files) > 5 }, func() {
		kit.Ghost(func() string {
			if showAll.Get() {
				return locales.Collapse()
			}
			return fmt.Sprintf(locales.ShowAll(), len(job.Get().Files)-5)
		}, func() {
			showAll.Set(!showAll.Peek())
		}).Key("toggle-download-files").Style(s.TextColor(kit.AccentText))
	})
}

func downloadFile(file *ui.Memo[download.TaskProgress]) {
	kit.LayoutMotion(ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.Padding(8, 0))).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			kit.Label(file.Peek().Task.DisplayName(), kit.Body).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
			kit.Label(func() string { return fileStatus(file.Get()) }, kit.Body).Style(s.TextColor(kit.Muted))
		})
		// Reserve the progress track's height while a file changes state.
		ui.Box().Style(s.Width(s.Fill), s.Height(2)).Children(func() {
			ui.Show(func() bool {
				f := file.Get()
				return f.State == download.TaskDownloading && f.Task.Size > 0
			}, func() {
				kit.Progress(func() float64 {
					f := file.Get()
					if f.Task.Size <= 0 {
						return 0
					}
					return min(1, float64(f.Done)/float64(f.Task.Size))
				}).Style(s.Width(s.Fill), s.Height(2))
			})
		})
		kit.Divider()
	})
}

func fileStatus(file download.TaskProgress) string {
	switch file.State {
	case download.TaskChecking:
		return locales.Verifying()
	case download.TaskDownloading:
		if file.Task.Size > 0 {
			return fmt.Sprintf("%.0f%%", min(100, float64(file.Done)*100/float64(file.Task.Size)))
		}
		return transferSize(file.Done)
	case download.TaskCompleted:
		return locales.Completed()
	case download.TaskFailed:
		return locales.Failed()
	case download.TaskCanceled:
		return locales.Canceled()
	default:
		return locales.Queued()
	}
}

func transferSize(value int64) string {
	if value >= 1<<30 {
		return fmt.Sprintf("%.2f GiB", float64(value)/(1<<30))
	}
	if value >= 1<<20 {
		return fmt.Sprintf("%.1f MiB", float64(value)/(1<<20))
	}
	return fmt.Sprintf("%.0f KiB", float64(value)/(1<<10))
}

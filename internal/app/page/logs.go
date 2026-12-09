package page

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/logstore"
	"github.com/UruhaLushia/tomori/locales"
)

type logListItem struct {
	key  int
	line LogLine
}

type Logs struct {
	query, debouncedQuery, level         *ui.Signal[string]
	historyOpen                          *ui.Signal[bool]
	live                                 *ui.Signal[int]
	frozen                               []LogLine
	frozenRevision                       uint64
	filterQuery, filterLevel, filterFile string
	filterRevision                       uint64
	filterStart, filterLength            int
	filtered                             []logListItem
	debounceCancel                       func()
}

type LogHistoryData struct {
	Files                       []logstore.HistoryFile
	File, Error                 string
	Lines                       []LogLine
	Loading, Listing, Truncated bool
	Revision                    uint64
}

type LogsData struct {
	Lines    []LogLine
	Start    int
	Revision uint64
	History  LogHistoryData
}

type LogsActions struct {
	Clear, Refresh, OpenDirectory func()
	Analyze, Tabs                 func()
	Choose                        func(string)
}

func (p *Logs) init() {
	if p.query == nil {
		p.query = ui.NewSignal("")
		p.debouncedQuery = ui.NewSignal("")
		p.level = ui.NewSignal("")
		p.historyOpen = ui.NewSignal(false)
		p.live = ui.NewSignal(0)
	}
}

func (p *Logs) Reset() {
	if p.debounceCancel != nil {
		p.debounceCancel()
		p.debounceCancel = nil
	}
	p.frozen, p.frozenRevision = nil, 0
	p.filterQuery, p.filterLevel, p.filterFile = "", "", ""
	p.filterRevision, p.filterStart, p.filterLength, p.filtered = 0, 0, 0, nil
	if p.query == nil {
		return
	}
	p.query.Set("")
	p.debouncedQuery.Set("")
	p.level.Set("")
	p.historyOpen.Set(false)
	p.live.Set(0)
}

func (p *Logs) View(data func() LogsData, actions LogsActions) {
	p.init()
	c := ui.Current()
	ui.Watch(p.query.Get, func(q, prev string) {
		if q == prev {
			return
		}
		if p.debounceCancel != nil {
			p.debounceCancel()
			p.debounceCancel = nil
		}
		if q == "" {
			p.debouncedQuery.Set("")
			return
		}
		p.debounceCancel = c.After(80*time.Millisecond, func() {
			p.debounceCancel = nil
			p.debouncedQuery.Set(q)
		})
	})
	ui.OnCleanup(func() {
		if p.debounceCancel != nil {
			p.debounceCancel()
			p.debounceCancel = nil
		}
	})

	activeSource := func() (lines []LogLine, start int, revision uint64, file string) {
		d := data()
		if d.History.File != "" {
			return d.History.Lines, 0, d.History.Revision, d.History.File
		}
		if p.live.Get() == 1 {
			return p.frozen, 0, p.frozenRevision, ""
		}
		return d.Lines, d.Start, d.Revision, ""
	}
	filteredItems := func() []logListItem {
		lines, start, revision, file := activeSource()
		return p.filter(lines, start, revision, file, p.debouncedQuery.Get(), p.level.Get())
	}

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(kit.Gap())).Children(func() {
		title := locales.Logs()
		if actions.Tabs != nil {
			title = locales.More()
		}
		kit.PageHeader(title, "", actions.Tabs, func() {
			kit.Button(locales.History(), func() {
				p.historyOpen.Set(true)
				actions.Refresh()
			})
			kit.Button(locales.Diagnose(), actions.Analyze).Disabled(func() bool {
				d := data()
				lines, _, _, _ := activeSource()
				return d.History.Loading || len(lines) == 0
			})
			kit.Button(locales.ClearView(), actions.Clear).Disabled(func() bool { return data().History.File != "" })
			kit.IconButton(kit.Folder, false, actions.OpenDirectory).Label(locales.OpenFolder()).Tooltip(locales.OpenFolder())
		})
		kit.Toolbar(func() {
			kit.SearchInput(p.query, locales.SearchLogs()).Style(s.Grow(1), s.Basis(160))
			kit.FilterSelect(p.level, func() string {
				if lvl := p.level.Get(); lvl != "" {
					return lvl
				}
				return locales.AllLevels()
			}, []kit.SelectOption[string]{
				{Value: "", Label: locales.AllLevels()}, {Value: "ERROR", Label: "ERROR / FATAL"},
				{Value: "WARN", Label: "WARN"}, {Value: "INFO", Label: "INFO"},
				{Value: "DEBUG", Label: "DEBUG"}, {Value: "TRACE", Label: "TRACE"},
			}, 160, nil)
			ui.Show(func() bool { return data().History.File == "" }, func() {
				kit.Segmented(p.live, locales.Live(), locales.Pause()).OnChange(func() {
					if p.live.Peek() == 1 {
						d := ui.Untrack(data)
						p.frozen = make([]LogLine, len(d.Lines))
						for i := range d.Lines {
							p.frozen[i] = d.Lines[(d.Start+i)%len(d.Lines)]
						}
						p.frozenRevision = d.Revision
					} else {
						p.frozen = nil
					}
					p.filterLength = -1
				})
			}, func() {
				kit.Line(func() string { return data().History.File }, kit.Caption).Style(s.MaxWidth(200))
				kit.Ghost(locales.BackToLive(), func() {
					p.live.Set(0)
					p.frozen = nil
					actions.Choose("")
				})
			})
		})
		ui.Show(func() bool { return data().History.Error != "" }, func() {
			kit.ErrorText(func() string { return data().History.Error })
		})
		kit.Inset(ui.Column()).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Margin(0, 0, kit.Pad(), 0)).Children(func() {
			ui.Show(func() bool { return data().History.Loading }, func() {
				kit.Loading()
			}, func() {
				ui.Show(func() bool { return len(filteredItems()) == 0 }, func() {
					kit.EmptyState(kit.List, locales.NoMatchingLogs(), locales.TryAnotherLevelOrSearchTerm(), nil)
				}, func() {
					ui.DynamicOn(func() struct {
						follow             bool
						query, level, file string
					} {
						d := data()
						return struct {
							follow             bool
							query, level, file string
						}{
							follow: d.History.File == "" && p.live.Get() == 0,
							query:  p.debouncedQuery.Get(),
							level:  p.level.Get(),
							file:   d.History.File,
						}
					}, func(mode struct {
						follow             bool
						query, level, file string
					}) {
						list := ui.List(filteredItems, func(it logListItem) int { return it.key }, func(it logListItem, _ ui.ListRow) {
							l := it.line
							var bg s.Attr
							if l.Level == "ERROR" || l.Level == "FATAL" {
								bg = s.Background(kit.RedSoft)
							}
							row := ui.Row().Style(s.Width(s.Fill), s.MinHeight(kit.H(20, kit.Mono)), s.Gap(12), s.Align(s.Start), bg)
							row.Children(func() {
								kit.Line(l.Clock, kit.Mono).Style(s.Width(64), s.NoShrink(true), s.TextColor(kit.Muted))
								kit.LogLevel(l.Level, logColor(l.Level)).Style(s.Width(40), s.NoShrink(true))
								kit.Line(l.Source, kit.Mono).Style(s.Width(96), s.NoShrink(true), s.TextColor(kit.Muted))
								kit.Label(l.Message, kit.Mono).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.NoWrap(false)).Selectable()
							})
							kit.ContextMenu(row, func(menu *kit.ContextActions) {
								menu.Item("copy", locales.Copy(), false, func() {
									c.WriteClipboard(l.Clock + " [" + l.Level + "] " + l.Source + " · " + l.Message)
								})
							})
						})
						if mode.follow {
							list.FollowEnd().FollowAnimation(kit.MotionFast)
						}
						list.Key("log-results").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(8, 12)).Scrollbars(false)
					})
				})
			})
		})
	})
	p.history(data, actions)
}

func (p *Logs) filter(lines []LogLine, start int, revision uint64, file, rawQuery, level string) []logListItem {
	if p.filterRevision == revision && p.filterStart == start && p.filterLength == len(lines) && p.filterQuery == rawQuery && p.filterLevel == level && p.filterFile == file {
		return p.filtered
	}
	p.filterQuery, p.filterLevel, p.filterFile = rawQuery, level, file
	p.filterRevision, p.filterStart, p.filterLength = revision, start, len(lines)
	p.filtered = p.filtered[:0]
	query := []rune(strings.ToLower(strings.TrimSpace(rawQuery)))
	for i := range lines {
		line := lines[(start+i)%len(lines)]
		if level != "" && level != line.Level && (level != "ERROR" || line.Level != "FATAL") {
			continue
		}
		if len(query) != 0 && !containsLogText(line.Message, query) && !containsLogText(line.Source, query) {
			continue
		}
		p.filtered = append(p.filtered, logListItem{key: start + i, line: line})
	}
	return p.filtered
}

func containsLogText(text string, query []rune) bool {
	for i, r := range text {
		if unicode.ToLower(r) != query[0] {
			continue
		}
		tail, matched := text[i:], true
		for _, expected := range query {
			r, size := utf8.DecodeRuneInString(tail)
			if size == 0 || unicode.ToLower(r) != expected {
				matched = false
				break
			}
			tail = tail[size:]
		}
		if matched {
			return true
		}
	}
	return false
}

func (p *Logs) history(data func() LogsData, actions LogsActions) {
	kit.Dialog(p.historyOpen, kit.DialogM, func(back, panel ui.Element) {
		panel.Style(s.Height(420)).Children(func() {
			kit.DialogHeader(locales.LogHistory(), func() { p.historyOpen.Set(false) })
			ui.Show(func() bool { return data().History.Listing }, func() {
				ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Spinner() })
			}, func() {
				ui.List(func() []logstore.HistoryFile { return data().History.Files }, func(f logstore.HistoryFile) string { return f.Name }, func(file logstore.HistoryFile, _ ui.ListRow) {
					button := kit.RowButton("", false, func() {
						p.historyOpen.Set(false)
						actions.Choose(file.Name)
					}).Style(s.Width(s.Fill), s.Padding(12, 8))
					button.Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
							kit.Line(file.Name, kit.Caption)
							kit.Label(fmt.Sprintf("%s · %.1f MiB", file.Modified.Format("2006-01-02 15:04"), float64(file.Size)/(1<<20)), kit.Caption)
						})
						ui.Icon(kit.ChevronRight).Style(s.FontSize(12), s.TextColor(kit.Muted))
					})
				}).Style(s.Grow(1), s.Width(s.Fill), s.Padding(0, kit.ScrollbarGutter, 0, 0)).Scrollbars(false)
			})
			ui.Show(func() bool { return data().History.Error != "" }, func() {
				kit.ErrorText(func() string { return data().History.Error })
			})
			kit.DialogFooter(func() {
				kit.Button(locales.Refresh(), actions.Refresh).Disabled(func() bool { return data().History.Listing })
			})
		})
	})
}

func logColor(level string) s.Color {
	switch level {
	case "ERROR", "FATAL":
		return kit.Red
	case "WARN":
		return kit.Warning
	case "DEBUG", "TRACE":
		return kit.Muted
	}
	return kit.Muted
}

package page

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/systeminfo"
	"github.com/UruhaLushia/tomori/locales"
)

func (p *Game) performanceSettings(cfg func() *config.Config, rev *ui.Signal[uint64], memory func() (systeminfo.Memory, string), save func()) {
	memoryAuto, commitAuto := bindReader(func() bool {
		readRev(rev)
		return cfg().Game.MemoryAuto
	}, func(v bool) { cfg().Game.MemoryAuto = v }, save)
	memoryMiB, commitMiB := bindReader(func() int {
		readRev(rev)
		return cfg().Game.MemoryMiB
	}, func(v int) { cfg().Game.MemoryMiB = v }, save)
	memoryErr := ui.NewMemo(func() string {
		_, msg := memory()
		return msg
	})

	kit.Group(locales.Performance(), func() {
		kit.SettingRow(locales.AutomaticMemoryAllocation(), "", func() {
			kit.Switch(memoryAuto).Label(locales.AllocateMemoryAutomatically()).OnChange(commitAuto)
		})
		ui.Show(func() bool { return !memoryAuto.Get() }, func() {
			kit.FoldMotion(ui.Column().Key("manual-memory").Style(s.Width(s.Fill))).Children(func() {
				kit.Divider()
				kit.SettingRow(locales.MemoryLimit(), "", func() {
					ui.DynamicOn(func() int {
						m, _ := memory()
						return m.TotalMiB
					}, func(total int) {
						ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
							hi := total
							if hi <= 0 {
								hi = math.MaxInt32
							}
							lo := min(512, hi)
							memoryFloat := ui.NewSignal(float64(memoryMiB.Peek()))
							ui.Watch(memoryMiB.Get, func(v, _ int) {
								if int(math.Round(memoryFloat.Peek())) != v {
									memoryFloat.Set(float64(v))
								}
							})
							kit.Slider(memoryFloat, float64(lo), float64(hi)).Style(s.Width(kit.W(160))).
								Label(locales.GameMemory()).Disabled(total == 0).OnChange(func() {
								v := max(lo, min(int(math.Round(memoryFloat.Peek())), hi))
								if v != memoryMiB.Peek() {
									memoryMiB.Set(v)
									commitMiB()
								}
							})
							p.memoryInput.input(memoryMiB, lo, hi, 88, locales.GameMemoryInMiB(), commitMiB, locales.MiB()).Key("memoryMiB")
						})
					})
				})
			})
		})
		kit.Divider()
		memoryStatus(memoryAuto, memoryMiB, memory)
		ui.Show(func() bool { return memoryErr.Get() != "" }, func() {
			kit.ErrorText(memoryErr)
		})
		kit.Divider()
		kit.SettingRow(locales.ProcessPriority(), "", func() {
			processPriorityInput(cfg, rev, save)
		})
	})
}

func memoryStatus(memoryAuto *ui.Signal[bool], memoryMiB *ui.Signal[int], memory func() (systeminfo.Memory, string)) {
	ui.Dynamic(func() {
		mem, _ := memory()
		allocated := memoryMiB.Get()
		if memoryAuto.Get() {
			allocated = mem.SuggestedMiB()
		}
		used := max(0, min(mem.UsedMiB, mem.TotalMiB))
		allocation := max(0, min(allocated, mem.TotalMiB-used))
		text := locales.Loading2()
		if mem.TotalMiB > 0 {
			text = fmt.Sprintf(locales.GiBUsed(), float64(used)/1024, float64(mem.TotalMiB)/1024)
		}
		kit.FormWideRow(locales.Memory(), text, func() {
			game, other := float64(0), float64(0)
			if mem.TotalMiB > 0 {
				game = float64(allocation) / float64(mem.TotalMiB)
				other = float64(used) / float64(mem.TotalMiB)
			}
			kit.MeterBar(game, other).Label(fmt.Sprintf(locales.MemoryUsedMiBGameLimitMiBTotalMiB(), used, allocated, mem.TotalMiB))
			kit.MeterLegend(fmt.Sprintf(locales.AllocatedToGameGiB(), float64(allocated)/1024), fmt.Sprintf(locales.SystemUsedGiB(), float64(used)/1024)).Style(s.Wrap(true))
		})
	})
}

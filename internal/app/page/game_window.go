package page

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

var resolutionPresets = [][2]int{
	{854, 480}, {1280, 720}, {1600, 900}, {1920, 1080}, {2560, 1440}, {3840, 2160},
}

func (p *Game) windowSettings(cfg func() *config.Config, rev *ui.Signal[uint64], save func()) {
	widthSig, commitWidth := bindReader(func() int {
		readRev(rev)
		return cfg().Game.Width
	}, func(v int) { cfg().Game.Width = v }, save)
	heightSig, commitHeight := bindReader(func() int {
		readRev(rev)
		return cfg().Game.Height
	}, func(v int) { cfg().Game.Height = v }, save)
	fullSig, commitFull := bindReader(func() bool {
		readRev(rev)
		return cfg().Game.FullScreen
	}, func(v bool) { cfg().Game.FullScreen = v }, save)
	presetSig := ui.NewSignal([2]int{widthSig.Peek(), heightSig.Peek()})
	ui.Watch(func() [2]int {
		return [2]int{widthSig.Get(), heightSig.Get()}
	}, func(v, _ [2]int) {
		presetSig.Set(v)
	})

	options := make([]kit.SelectOption[[2]int], 0, len(resolutionPresets))
	for _, size := range resolutionPresets {
		options = append(options, kit.SelectOption[[2]int]{Value: size, Label: fmt.Sprintf("%d × %d", size[0], size[1])})
	}

	kit.Group(locales.Window(), func() {
		kit.SettingRow(locales.Resolution(), "", func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				kit.Select(presetSig, locales.Presets(), options, 76, 156, func() {
					v := presetSig.Peek()
					cfg().Game.Width, cfg().Game.Height = v[0], v[1]
					widthSig.Set(v[0])
					heightSig.Set(v[1])
					if save != nil {
						save()
					}
				}).Key("resolution-preset").Label(locales.ResolutionPresets())
				p.width.input(widthSig, 320, 16384, 64, locales.WindowWidth(), commitWidth).Key("width")
				kit.Label(locales.Message3(), kit.Caption)
				p.height.input(heightSig, 240, 16384, 64, locales.WindowHeight(), commitHeight).Key("height")
			})
		})
		kit.Divider()
		kit.FormRow(locales.Fullscreen(), "", func() {
			kit.Switch(fullSig).Label(locales.Fullscreen()).OnChange(commitFull)
		})
	})
}

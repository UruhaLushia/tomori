package page

import (
	"runtime"

	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

var processPriorities = []struct {
	value config.ProcessPriority
	label func() string
}{
	{config.PriorityHighest, locales.Highest},
	{config.PriorityHigh, locales.High},
	{config.PriorityAboveNormal, locales.AboveNormal},
	{config.PriorityNormal, locales.Normal},
	{config.PriorityBelowNormal, locales.BelowNormal},
	{config.PriorityLow, locales.Low},
}

func priorityLabel(value config.ProcessPriority, label func() string) string {
	if value == config.PriorityHighest && runtime.GOOS == "windows" {
		return locales.Realtime()
	}
	return label()
}

func processPriorityInput(cfg func() *config.Config, rev *ui.Signal[uint64], save func()) {
	value, commit := bindReader(func() config.ProcessPriority {
		readRev(rev)
		return cfg().Game.ProcessPriority
	}, func(v config.ProcessPriority) { cfg().Game.ProcessPriority = v }, save)

	extra := ui.NewMemo(func() config.ProcessPriority {
		v := value.Get()
		if v != config.PriorityLow && v != config.PriorityNormal && v != config.PriorityHigh {
			return v
		}
		return ""
	})
	ui.DynamicOn(extra.Get, func(extraVal config.ProcessPriority) {
		options := []kit.SelectOption[config.ProcessPriority]{
			{Value: config.PriorityLow, Label: locales.Low()},
			{Value: config.PriorityNormal, Label: locales.Normal()},
			{Value: config.PriorityHigh, Label: locales.High()},
		}
		if extraVal != "" {
			for _, priority := range processPriorities {
				if priority.value == extraVal {
					options = append(options, kit.SelectOption[config.ProcessPriority]{Value: extraVal, Label: priorityLabel(extraVal, priority.label)})
					break
				}
			}
		}
		kit.SegmentedValues(value, options, commit).Key("process-priority").Label(locales.ProcessPriority())
	})
}

package app

import (
	"github.com/UruhaLushia/tomori/internal/app/page"
	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/internal/systeminfo"
)

func (a *app) openInstanceSettings(key string) {
	if a.pathBusy || a.instanceInUse(key) {
		return
	}
	instance, ok := a.instanceByKey(key)
	if !ok {
		return
	}
	settings, ok := a.cfg.Instances[key]
	if !ok {
		settings = config.InstanceSettings{Game: a.cfg.Game, Java: a.cfg.Java}
	}
	settings.Java = settings.Java.Clone()
	a.pages.instanceSettings.Reset()
	a.instanceSettings = page.InstanceSettingsData{
		Open: true, Key: key, Name: instance.Name, Icon: a.icons.bitmaps[key],
		Enabled: settings.Enabled, Isolation: instance.Format == minecraft.InstanceMinecraft,
		Config:    config.Config{Game: settings.Game, Java: settings.Java},
		Inherited: config.Config{Game: a.cfg.Game, Java: a.cfg.Java.Clone()},
	}
	a.loadInstanceIcon(instance)
	a.bump(a.dialogsRev)
}

func (a *app) saveInstanceSettings() {
	d := &a.instanceSettings
	if !d.Open || a.pathBusy || a.instanceInUse(d.Key) {
		return
	}
	if a.cfg.Instances == nil {
		a.cfg.Instances = make(map[string]config.InstanceSettings)
	}
	a.cfg.Instances[d.Key] = config.InstanceSettings{Enabled: d.Enabled, Game: d.Config.Game, Java: d.Config.Java}
	a.saveConfig()
	a.bump(a.dialogsRev)
	a.bump(a.cfgRev)
	a.bump(a.instancesRev)
}

func (a *app) instanceSettingsView() {
	a.pages.instanceSettings.View(
		func() *page.InstanceSettingsData {
			a.dialogsRev.Get()
			return &a.instanceSettings
		},
		a.cfgRev,
		func() (systeminfo.Memory, string) {
			a.memoryRev.Get()
			return a.memory, a.memoryError
		},
		a.javaData,
		a.saveInstanceSettings,
		func() {
			a.instanceSettings.Open = false
			a.bump(a.dialogsRev)
		},
	)
}

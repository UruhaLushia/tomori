package page

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	proxyconfig "github.com/UruhaLushia/tomori/internal/network/proxy"
	"github.com/UruhaLushia/tomori/internal/storage"
	"github.com/UruhaLushia/tomori/locales"
)

type DownloadData struct {
	VersionCount   int
	InstalledCount int
	CacheBusy      bool
	CacheError     string
	CacheStatus    string
	CacheSize      uint64
	CacheSizeKnown bool
}

type DownloadActions struct {
	SourceChanged func()
	Reload        func()
	Save          func()
	ChangeCache   func()
	ClearCache    func()
	OpenCache     func()
}

type Download struct {
	workers     numberSetting
	speedLimit  numberSetting
	connections numberSetting
	threshold   numberSetting
	retries     numberSetting
	timeout     numberSetting
	proxyPort   numberSetting
}

func (p *Download) View(cfg *config.Config, rev *ui.Signal[uint64], data func() DownloadData, actions DownloadActions) {
	sourceIndex, _ := bindReader(func() int {
		readRev(rev)
		if minecraft.ParseSource(cfg.Download.Source) == minecraft.SourceMirror {
			return 1
		}
		return 0
	}, nil, nil)
	workers, commitWorkers := bindValue(&cfg.Download.Workers, actions.Save, rev)
	connections, commitConns := bindValue(&cfg.Download.Connections, actions.Save, rev)
	segmented, commitSegmented := bindValue(&cfg.Download.Segmented, actions.Save, rev)
	threshold, commitThreshold := bindValue(&cfg.Download.SegmentThresholdMB, actions.Save, rev)
	speedLimit, commitSpeedLimit := bindValue(&cfg.Download.SpeedLimitKiB, actions.Save, rev)
	timeout, commitTimeout := bindValue(&cfg.Download.TimeoutSeconds, actions.Save, rev)
	retries, commitRetries := bindValue(&cfg.Download.Retries, actions.Save, rev)
	cfKey, commitCFKey := bindValue(&cfg.Download.CurseForgeKey, actions.Save, rev)

	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(24)).Children(func() {
		kit.FormGroup(locales.Source(), nil, func() {
			kit.FormRow(locales.Source(), "", func() {
				kit.Segmented(sourceIndex, locales.Mojang(), "BMCLAPI").OnChange(func() {
					source := minecraft.SourceOfficial
					if sourceIndex.Peek() == 1 {
						source = minecraft.SourceMirror
					}
					cfg.Download.Source = string(source)
					if actions.SourceChanged != nil {
						actions.SourceChanged()
					}
				})
			})
			kit.Divider()
			ui.DynamicOn(func() [2]int {
				d := data()
				return [2]int{d.VersionCount, d.InstalledCount}
			}, func(counts [2]int) {
				kit.FormValueRow(locales.VersionManifest(), fmt.Sprintf(locales.VersionsInstalled2(), counts[0], counts[1]), func() {
					kit.Ghost(locales.Reload(), actions.Reload).Style(s.Height(kit.TabH()))
				})
			})
		})

		kit.FormGroup(locales.Concurrency(), nil, func() {
			kit.FormRow(locales.ConcurrentFiles(), "", func() { p.workers.input(workers, 1, 32, 1, commitWorkers) })
			kit.Divider()
			kit.FormRow(locales.Connections(), "", func() { p.connections.input(connections, 1, 32, 1, commitConns) })
			kit.Divider()
			kit.FormRow(locales.SegmentedDownloads(), "", func() { kit.Switch(segmented).OnChange(commitSegmented) })
			kit.Divider()
			kit.FormRow(locales.SegmentThresholdMiB(), "", func() {
				ui.Box().Disabled(func() bool { return !segmented.Get() }).Children(func() {
					p.threshold.input(threshold, 1, 1024, 1, commitThreshold)
				})
			})
		})

		kit.FormGroup(locales.Limits(), nil, func() {
			kit.FormRow(locales.SpeedLimit(), locales.KiBS0ForUnlimited(), func() { p.speedLimit.input(speedLimit, 0, 1<<20, 128, commitSpeedLimit) })
			kit.Divider()
			kit.FormRow(locales.RequestTimeoutS(), "", func() { p.timeout.input(timeout, 10, 600, 10, commitTimeout) })
			kit.Divider()
			kit.FormRow(locales.Retries(), "", func() { p.retries.input(retries, 0, 10, 1, commitRetries) })
		})

		p.proxySettings(&cfg.Download.Proxy, rev, actions.Save)

		kit.FormGroup(locales.Cache(), nil, func() {
			ui.DynamicOn(func() string {
				readRev(rev)
				return cfg.CacheDirectory()
			}, func(dir string) {
				kit.FormValueRow(locales.CacheDirectory(), dir, func() {
					kit.Ghost(locales.Change(), actions.ChangeCache).Style(s.Height(kit.TabH())).Disabled(func() bool { return data().CacheBusy })
					kit.IconButton(kit.Folder, false, actions.OpenCache).Style(s.Size(28, 28)).Label(locales.OpenCacheFolder()).Tooltip(locales.OpenCacheFolder())
				})
			})
			kit.Divider()
			ui.DynamicOn(func() string { return data().CacheStatus }, func(status string) {
				kit.FormRow(locales.ClearCache(), status, func() {
					ui.Show(func() bool { return data().CacheSizeKnown }, func() {
						kit.Line(func() string { return fmt.Sprintf(locales.Used(), storage.Size(data().CacheSize)) }, kit.BodyMuted)
					})
					kit.Button(locales.Clear(), actions.ClearCache).Style(s.Height(kit.TabH())).Disabled(func() bool { return data().CacheBusy })
				})
			})
			ui.Show(func() bool { return data().CacheError != "" }, func() {
				kit.ErrorText(func() string { return data().CacheError })
			})
		})

		kit.FormGroup("API", nil, func() {
			kit.FormRow("CurseForge API Key", "", func() {
				kit.Input(cfKey).Password(true).Placeholder(locales.CustomApiKeyOptional()).OnChange(commitCFKey).
					Style(s.Width(kit.W(240)), s.Height(kit.ControlH()))
			})
		})
	})
}

func (p *Download) proxySettings(proxy *proxyconfig.Proxy, rev *ui.Signal[uint64], save func()) {
	mode, commitMode := bindValue(&proxy.Mode, save, rev)
	protocol, commitProtocol := bindValue(&proxy.Protocol, save, rev)
	host, commitHost := bindValue(&proxy.Host, save, rev)
	port, commitPort := bindValue(&proxy.Port, save, rev)
	username, commitUsername := bindValue(&proxy.Username, save, rev)
	password, commitPassword := bindValue(&proxy.Password, save, rev)

	proxyErr := ui.NewMemo(func() string {
		px := proxyconfig.Proxy{
			Mode:     mode.Get(),
			Protocol: protocol.Get(),
			Host:     host.Get(),
			Port:     port.Get(),
			Username: username.Get(),
			Password: password.Get(),
		}
		if err := px.Validate(); err != nil {
			return err.Error()
		}
		return ""
	})

	kit.Group(locales.ProxyLabel(), func() {
		kit.SettingRow(locales.ProxyMode(), "", func() {
			kit.SegmentedValues(mode, []kit.SelectOption[string]{
				{Value: proxyconfig.System, Label: locales.SystemProxy()},
				{Value: proxyconfig.Direct, Label: locales.Direct()},
				{Value: proxyconfig.Manual, Label: locales.ManualProxy()},
			}, commitMode).Key("proxy-mode").Label(locales.ProxyMode())
		})
		ui.Show(func() bool { return mode.Get() == proxyconfig.Manual }, func() {
			kit.FoldMotion(ui.Column().Key("proxy-fields").Style(s.Width(s.Fill))).Children(func() {
				kit.Divider()
				kit.SettingRow(locales.Protocol(), "", func() {
					kit.Select(protocol, func() string {
						return map[string]string{"http": "HTTP", "https": "HTTPS", "socks5": "SOCKS5", "socks5h": "SOCKS5"}[protocol.Get()]
					}, []kit.SelectOption[string]{
						{Value: "http", Label: "HTTP"},
						{Value: "https", Label: "HTTPS"},
						{Value: "socks5", Label: "SOCKS5"},
					}, 100, 120, commitProtocol).Key("proxy-protocol").Label(locales.ProxyProtocol())
				})
				kit.Divider()
				kit.SettingRow(locales.Address(), "", func() {
					kit.Input(host).Placeholder("127.0.0.1").OnChange(commitHost).Key("proxy-host").Style(s.Width(kit.W(240))).Label(locales.ProxyAddress())
				})
				kit.Divider()
				kit.SettingRow(locales.Port(), "", func() {
					p.proxyPort.input(port, 1, 65535, 1, commitPort)
				})
				kit.Divider()
				kit.SettingRow(locales.Username(), "", func() {
					kit.Input(username).Placeholder(locales.Optional()).OnChange(commitUsername).Key("proxy-username").Style(s.Width(kit.W(240))).Label(locales.ProxyUsername())
				})
				kit.Divider()
				kit.SettingRow(locales.Password(), "", func() {
					kit.Input(password).Password(true).Placeholder(locales.Optional()).OnChange(commitPassword).Key("proxy-password").Style(s.Width(kit.W(240))).Label(locales.ProxyPassword())
				})
				ui.Show(func() bool { return proxyErr.Get() != "" }, func() {
					kit.ErrorText(proxyErr)
				})
			})
		})
	})
}

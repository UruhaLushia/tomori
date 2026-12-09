package page

import (
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/instancecontent"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/internal/resource"
	"github.com/UruhaLushia/tomori/locales"
)

type InstanceContentData struct {
	Key, Root, Error string
	Loading          bool
	Summary          instancecontent.Summary
	Thumbnails       map[string]*ui.Bitmap
	Worlds           map[string]instancecontent.World
	PreviewPath      string
	Preview          *ui.Bitmap
	PreviewLoading   bool
	PreviewError     string
}

var instanceTabs = [...]struct {
	id    string
	label func() string
	icon  *ui.SVG
}{
	{"", locales.Overview, kit.Home}, {"worlds", locales.Worlds, kit.Globe}, {string(resource.Mod), locales.Mods, kit.Puzzle},
	{string(resource.ResourcePack), locales.ResourcePacks, kit.Layers}, {string(resource.ShaderPack), locales.Shaders, kit.Sun}, {"screenshots", locales.Screenshots, kit.Image},
	{"servers", locales.Servers, kit.Server},
}

func (p *Instances) changeTab(tab string, actions InstancesActions) {
	p.init()
	if p.tab.Peek() == tab {
		return
	}
	p.tab.Set(tab)
	if tab != "servers" {
		p.serverMembersOpen.Set(false)
	}
	prevIndex := p.tabIndex.Peek()
	for i, item := range instanceTabs {
		if item.id == tab {
			p.tabForward.Set(i > prevIndex)
			p.tabIndex.Set(i)
			p.tabStrip.Reveal(i)
			break
		}
	}
	if tab == "servers" && actions.ServerActions.Refresh != nil {
		actions.ServerActions.Refresh()
	} else if kind := resource.Kind(tab); kind.Valid() {
		actions.Content(kind)
	} else {
		actions.RefreshContent()
	}
}

func (p *Instances) contentTabs(data func() InstancesData, actions InstancesActions) {
	ui.Dynamic(func() {
		d := data()
		active := p.tab.Get()
		tabs := make([]kit.ScrollTab, 0, len(instanceTabs))
		for _, tab := range instanceTabs {
			count := 0
			switch tab.id {
			case "":
			case "worlds":
				count = len(d.Content.Summary.Worlds)
			case "screenshots":
				count = len(d.Content.Summary.Screenshots)
			case "servers":
				if d.Servers != nil {
					count = len(d.Servers.List.Entries)
				}
			default:
				count = d.Content.Summary.Resources[resource.Kind(tab.id)].Total
			}
			id := tab.id
			tabs = append(tabs, kit.ScrollTab{
				Label:    tab.label(),
				Icon:     tab.icon,
				Selected: active == id,
				Count:    count,
				OnClick:  func() { p.changeTab(id, actions) },
			})
		}
		kit.ScrollTabs(&p.tabStrip, tabs)
	})
}

func (p *Instances) overview(vFn func() minecraft.Instance, data func() InstancesData, actions InstancesActions) {
	p.libraryOverview(vFn, data, actions)
}

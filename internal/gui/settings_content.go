package gui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// renderSettingsSections 按导航顺序渲染各分区,返回跳转函数。
func (m *Model) renderSettingsSections(c *ui.Context, ss *settingsSearch, importPlan *ui.Signal[*importPlan], importOpen *ui.Signal[bool], anchors *[]settingsSectionRef) func(string) {
	secs := map[string]ui.Element{}

	ui.Watch(func() bool { return m.Router != nil }, func(ok, _ bool) {
		if ok {
			m.Providers.Set(m.Router.Statuses())
		}
	})
	ui.Watch(importOpen.Get, func(on, _ bool) {
		if !on {
			importPlan.Set(nil)
		}
	})

	build := func(id string) ui.Element {
		switch id {
		case "look":
			return m.secLook(ss)
		case "main":
			return m.secMain(ss)
		case "board":
			return m.secBoard(ss)
		case "menubar":
			return m.secMenubar(ss)
		case "float":
			return m.secFloat(c, ss)
		case "refresh":
			return m.secRefresh(ss)
		case "src":
			return m.secSource(ss)
		case "hist":
			return m.secHist(c, ss)
		case "cal":
			return m.secCalendar(ss)
		case "news":
			return m.secNews(ss)
		case "tags":
			return m.secTags(ss)
		case "alert":
			return m.secAlert(ss)
		case "general":
			return m.secGeneral(c, ss)
		case "backup":
			return m.secBackup(c, ss, importPlan, importOpen)
		case "update":
			return m.secUpdate(ss)
		case "about":
			return m.secAbout(ss)
		default:
			return ui.Box()
		}
	}

	for _, g := range settingsNavOrder {
		for _, it := range g.Items {
			id := it.ID
			el := build(id)
			secs[id] = el
			*anchors = append(*anchors, settingsSectionRef{id: id, el: el})
		}
	}

	jump := func(id string) {
		id = normalizeSettingsSection(id)
		if el, ok := secs[id]; ok {
			el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start, Animation: &ui.Smooth})
		}
	}
	ui.Watch(m.SettingsJump.Get, func(id, _ string) {
		if id == "" {
			return
		}
		c.After(60*time.Millisecond, func() {
			jump(id)
			m.SettingsJump.Set("")
		})
	})
	m.importDialog(c, importPlan, importOpen)
	return jump
}

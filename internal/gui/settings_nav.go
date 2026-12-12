package gui

import "github.com/egoist/mygo/ui"

// settingsNavGroup 左侧导航分组。
type settingsNavGroup struct {
	Title string
	Items []settingsNavItem
}

// settingsNavItem 导航一项:稳定 id,与 SettingsJump 参数一致(不含 sec- 前缀)。
type settingsNavItem struct {
	ID    string
	Title string
}

// settingsNavOrder 与 prototype TD.settingsNav 顺序一致。
var settingsNavOrder = []settingsNavGroup{
	{Title: "显示", Items: []settingsNavItem{
		{ID: "look", Title: "外观"},
		{ID: "main", Title: "主窗口"},
		{ID: "board", Title: "看板"},
		{ID: "menubar", Title: "菜单栏"},
		{ID: "float", Title: "悬浮迷你窗"},
	}},
	{Title: "行情与数据", Items: []settingsNavItem{
		{ID: "refresh", Title: "刷新"},
		{ID: "src", Title: "数据源"},
		{ID: "hist", Title: "历史数据"},
		{ID: "cal", Title: "交易日历"},
		{ID: "news", Title: "快讯"},
		{ID: "tags", Title: "技术标签"},
		{ID: "alert", Title: "提醒"},
	}},
	{Title: "系统", Items: []settingsNavItem{
		{ID: "general", Title: "通用"},
		{ID: "backup", Title: "备份与迁移"},
		{ID: "update", Title: "软件更新"},
		{ID: "about", Title: "关于"},
	}},
}

func settingsNavTitle(id string) string {
	for _, g := range settingsNavOrder {
		for _, it := range g.Items {
			if it.ID == id {
				return it.Title
			}
		}
	}
	return ""
}

// normalizeSettingsSection 兼容旧调用里的 sec- 前缀。
// settingsSectionRef scroll-spy 用的分区锚点。
type settingsSectionRef struct {
	id string
	el ui.Element
}

func normalizeSettingsSection(id string) string {
	if id == "" {
		return ""
	}
	const p = "sec-"
	if len(id) > len(p) && id[:len(p)] == p {
		return id[len(p):]
	}
	return id
}

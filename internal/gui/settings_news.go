package gui

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
)

var newsSourceOpts = []chipOpt{
	{Value: "cls", Title: "财联社", Hint: "接口不稳定"},
	{Value: "sina", Title: "新浪"},
	{Value: "jqka", Title: "同花顺"},
	{Value: "wscn", Title: "华尔街见闻"},
}

func (m *Model) secNews(ss *settingsSearch) ui.Element {
	kw := ui.NewSignal(m.PrefsSig.Peek().NewsKeywords)
	return settingsSection(ss, "news", "快讯", func(sg *searchGroup) {
		sg.frm("快讯来源", "同一事件多源转载时只保留一条;至少保留一个来源。",
			m.stringListChips(newsSourceOpts, func(p core.PrefsData, id string) bool {
				return slices.Contains(p.NewsSrcs, id)
			}, func(p *core.PrefsData, id string) {
				togglePrefsString(p, &p.NewsSrcs, id, 0)
			}, 1))
		sg.frm("刷新间隔", "仅在快讯页可见、或开启提醒时轮询;休市夜间自动放缓。",
			m.prefSeg([]segOpt{{"15", "15 秒"}, {"30", "30 秒"}, {"60", "60 秒"}, {"120", "2 分钟"}},
				func(p core.PrefsData) string { return strconv.Itoa(p.NewsRefresh) },
				func(p *core.PrefsData, v string) { p.NewsRefresh, _ = strconv.Atoi(v) }))
		sg.frm("系统提醒", "新快讯满足规则时通过 macOS 通知中心提醒,点击通知打开快讯页。",
			m.prefToggle("快讯提醒", func(p core.PrefsData) bool { return p.NewsAlert }, func(p *core.PrefsData, v bool) { p.NewsAlert = v }))
		sg.frm("提醒范围", "「仅重要」= 财联社加红电报;「仅自选相关」= 快讯提到的个股在你的自选里。",
			m.prefSeg([]segOpt{{"important", "仅重要"}, {"related", "仅自选相关"}, {"both", "重要 + 自选相关"}},
				func(p core.PrefsData) string { return p.NewsScope },
				func(p *core.PrefsData, v string) { p.NewsScope = v }))
		sg.frm("关键词", "包含任一关键词的快讯一律提醒,用逗号分隔。失焦后保存。", func() {
			ui.TextInput(kw).Placeholder("例如:降息,回购,立案").
				OnFocusLeave(func() {
					m.UpdatePrefs(func(p *core.PrefsData) { p.NewsKeywords = strings.TrimSpace(kw.Get()) })
				}).Label("快讯关键词").
				Style(s.Width(230), s.Height(28), s.FontSize(12.5))
		})
		sg.frm("夜间免打扰", "23:00–07:00 只提醒「重要」,其余进入快讯列表不弹通知。",
			m.prefToggle("夜间免打扰", func(p core.PrefsData) bool { return p.NewsQuiet }, func(p *core.PrefsData, v bool) { p.NewsQuiet = v }))
		sg.frm("发送测试快讯通知", nil, func() {
			textBtn("发送测试快讯通知", btnOpt{small: true}, m.SendTestNewsNotice)
		})
	})
}

// SendTestNewsNotice 发一条快讯样式的测试通知。
func (m *Model) SendTestNewsNotice() {
	n := Notice{
		ID:    "news:test",
		Title: "TrendDash 快讯测试",
		Body:  "这是一条模拟快讯:若能在通知中心看到,说明快讯提醒已就绪。",
	}
	if m.Hooks.Notify == nil {
		m.NotifyErr.Set("当前环境未接入系统通知")
		return
	}
	if err := m.Hooks.Notify(n); err != nil {
		m.NotifyErr.Set("系统通知被拒绝或不可用:请到 系统设置 › 通知 中允许 TrendDash(" + err.Error() + ")")
		return
	}
	m.NotifyErr.Set("")
}

package gui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/brand"
	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 设置页:十二个分区 + 顶部快速跳转。对应 prototype 的 TD.settingsHtml 与 SettingsView.swift。

// 项目地址等外链。
const (
	repoURL     = "https://github.com/ixxxxoooo/TrendDash"
	releasesURL = repoURL + "/releases"
)

// group 一个分组卡片:负责在行与行之间画 0.5 像素分隔线。
type group struct{ n int }

// textOf 把字符串或返回字符串的函数转成 Text 元素。
func textOf(v any, attrs ...s.Attr) ui.Element {
	switch t := v.(type) {
	case func() string:
		return ui.Text(t).Style(attrs...)
	case string:
		return ui.Text(t).Style(attrs...)
	}
	return ui.Text("").Style(attrs...)
}

// frm 一行表单:左侧标题(+ 灰色说明),右侧控件。
func (g *group) frm(label, desc any, ctrl func()) {
	if g.n > 0 {
		hairline()
	}
	g.n++
	formRow(label, desc, ctrl)
}

// frmWhen 仅在条件成立时出现的表单行(自带上方分隔线,需排在至少一个常驻行之后)。
func (g *group) frmWhen(cond func() bool, label, desc any, ctrl func()) {
	g.n++
	ui.Show(cond, func() {
		hairline()
		formRow(label, desc, ctrl)
	})
}

// formRow 画一行表单。
func formRow(label, desc any, ctrl func()) {
	ui.Row().Style(s.Width(s.Fill), s.MinHeight(40), s.PaddingX(14), s.PaddingY(9), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(1)).Children(func() {
			if label != nil && label != "" {
				textOf(label, s.FontSize(13))
			}
			if desc != nil && desc != "" {
				textOf(desc, s.FontSize(11.5), s.TextColor(colT2), s.LineHeight(1.45))
			}
		})
		if ctrl != nil {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(ctrl)
		}
	})
}

// block 整行自定义内容(无左右分栏)。
func (g *group) block(fn func()) {
	if g.n > 0 {
		hairline()
	}
	g.n++
	ui.Column().Style(s.Width(s.Fill), s.PaddingX(14), s.PaddingY(9), s.Gap(6)).Children(fn)
}

// optional 仅在条件成立时出现的整行内容(自带上方分隔线)。
func (g *group) optional(cond func() bool, fn func()) {
	ui.Show(cond, func() {
		hairline()
		ui.Column().Style(s.Width(s.Fill), s.PaddingX(14), s.PaddingY(9), s.Gap(6)).Children(fn)
	})
}

// section 一个设置分区:灰色小标题 + 圆角卡片。返回元素以便「快速跳转」滚动到它。
func section(title string, build func(g *group)) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MarginTop(20)).Children(func() {
		ui.Text(title).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(colT2), s.MarginLeft(12), s.MarginBottom(6))
		ui.Column().Style(s.Width(s.Fill), s.Background(colCard), s.Radius(12), s.Overflow(s.Clip)).Children(func() {
			build(&group{})
		})
	})
}

// prefToggle 绑定到某个布尔偏好的开关。
func (m *Model) prefToggle(label string, get func(core.PrefsData) bool, set func(*core.PrefsData, bool)) func() {
	return func() {
		switchBtn(label, func() bool { return get(m.PrefsSig.Get()) }, func(on bool) {
			m.UpdatePrefs(func(p *core.PrefsData) { set(p, on) })
		})
	}
}

// prefSeg 绑定到某个偏好的分段控件。
func (m *Model) prefSeg(opts []segOpt, get func(core.PrefsData) string, set func(*core.PrefsData, string)) func() {
	return func() {
		segmented(opts, func() string { return get(m.PrefsSig.Get()) }, func(v string) {
			m.UpdatePrefs(func(p *core.PrefsData) { set(p, v) })
		})
	}
}

// settingsView 设置页。
func (m *Model) settingsView(c *ui.Context) {
	secs := map[string]ui.Element{}
	jump := func(id string) {
		if el, ok := secs[id]; ok {
			el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
		}
	}
	// 进入设置页就让数据源状态立即可见(之后每秒由 Tick 刷新)。
	ui.Watch(func() bool { return m.Router != nil }, func(ok, _ bool) {
		if ok {
			m.Providers.Set(m.Router.Statuses())
		}
	})
	// 其它窗口请求「打开设置并跳到某分区」。
	ui.Watch(m.SettingsJump.Get, func(id, _ string) {
		if id == "" {
			return
		}
		c.After(60*time.Millisecond, func() { jump(id); m.SettingsJump.Set("") })
	})
	importPlan := ui.NewSignal[*importPlan](nil)
	importOpen := ui.NewSignal(false)
	ui.Watch(importOpen.Get, func(on, _ bool) {
		if !on {
			importPlan.Set(nil)
		}
	})

	jumps := []segOpt{{"refresh", "刷新"}, {"look", "外观"}, {"menubar", "菜单栏"}, {"float", "悬浮窗"}, {"main", "主窗口"}, {"alert", "提醒"}, {"cal", "交易日历"}, {"general", "通用"},
		{"src", "数据源"}, {"backup", "备份"}, {"update", "更新"}, {"about", "关于"}}

	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(760), s.AlignSelf(s.Center), s.PaddingX(24), s.PaddingBottom(32)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Position(s.Sticky), s.Top(0), s.PaddingTop(10), s.PaddingBottom(8), s.Gap(6),
			s.Wrap(true), s.Background(colWin)).Children(func() {
			for _, j := range jumps {
				chip(j.Title, nil, func() { jump(j.Value) })
			}
		})
		secs["refresh"] = m.secRefresh()
		secs["look"] = m.secLook()
		secs["menubar"] = m.secMenubar()
		secs["float"] = m.secFloat(c)
		secs["main"] = m.secMain()
		secs["alert"] = m.secAlert()
		secs["cal"] = m.secCalendar()
		secs["general"] = m.secGeneral(c)
		secs["src"] = m.secSource()
		secs["backup"] = m.secBackup(c, importPlan, importOpen)
		secs["update"] = m.secUpdate()
		secs["about"] = m.secAbout()
	})
	m.importDialog(c, importPlan, importOpen)
}

// ---------- 各分区 ----------

func (m *Model) secRefresh() ui.Element {
	return section("刷新", func(g *group) {
		g.frm("交易时段刷新间隔",
			"交易时间(9:15–11:30、13:00–15:05)按此间隔刷新;午休每 1 分钟;盘后与夜间不后台轮询,仅在打开界面时请求一次。系统睡眠、锁屏、屏保时自动暂停。",
			m.prefSeg([]segOpt{{"3", "3 秒"}, {"5", "5 秒"}, {"10", "10 秒"}},
				func(p core.PrefsData) string { return strconv.Itoa(p.RefreshInterval) },
				func(p *core.PrefsData, v string) { p.RefreshInterval, _ = strconv.Atoi(v) }))
		g.frm("当前状态", nil, func() {
			ui.Text(func() string {
				st := m.StatusSig.Get()
				return fmt.Sprintf("%s · %s", intervalText(st.IntervalLabel), m.updatedText())
			}).Style(s.FontSize(12), s.TextColor(colT2), tnum)
		})
	})
}

func (m *Model) secLook() ui.Element {
	return section("外观", func(g *group) {
		g.frm("红涨绿跌(A 股习惯)", func() string {
			if m.RedUp.Get() {
				return "上涨显示红色,下跌显示绿色"
			}
			return "已反转:上涨显示绿色,下跌显示红色"
		}, m.prefToggle("红涨绿跌", func(p core.PrefsData) bool { return p.RedUp }, func(p *core.PrefsData, v bool) { p.RedUp = v }))
		g.frm("摸鱼模式(⌥⌘M 一键切换)", "涨跌色降为低饱和灰调、关闭价格变动闪色,整体不再醒目;红涨绿跌的方向习惯保持不变。",
			m.prefToggle("摸鱼模式", func(p core.PrefsData) bool { return p.Stealth }, func(p *core.PrefsData, v bool) { p.Stealth = v }))
		g.frm("外观主题", "默认跟随系统外观,也可手动指定",
			m.prefSeg([]segOpt{{"", "跟随系统"}, {"light", "浅色"}, {"dark", "深色"}},
				func(p core.PrefsData) string { return p.Appearance },
				func(p *core.PrefsData, v string) { p.Appearance = v }))
	})
}

// pinnedChips 一排「名称 代码 ×」小标签;为空显示「未设置」。
func (m *Model) pinnedChips(list func(core.PrefsData) []string, remove func(full string)) func() {
	return func() {
		ui.Dynamic(func() {
			items := list(m.PrefsSig.Get())
			if len(items) == 0 {
				ui.Text("未设置").Style(s.FontSize(12), s.TextColor(colT3))
				return
			}
			for _, full := range items {
				sym, _ := data.ParseSymbol(full)
				ui.Row().Style(s.Gap(6), s.Align(s.Center), s.FontSize(12), s.MarginLeft(8)).Children(func() {
					ui.Text(m.SymbolName(full))
					ui.Text(sym.DisplayCode()).Style(s.TextColor(colT2), tnum)
					plainIconBtn("x", "移除", 12, func() { remove(full) })
				})
			}
		})
	}
}

func (m *Model) secMenubar() ui.Element {
	cfg := m.PrefsSig.Get
	// 文字模式:有菜单栏标的且显示内容不是「仅图标」。此时不显示任何图标。
	isText := func() bool { c := cfg(); return len(c.Pinned) > 0 && c.TrayContent != core.TrayContentIcon }
	needSymbol := func() bool {
		c := cfg()
		return len(c.Pinned) > 0 && (c.TrayContent == core.TrayContentSymbol || (c.TrayContent == core.TrayContentIcon && c.TrayIconTint))
	}
	return section("菜单栏", func(g *group) {
		g.frm("预览", "与菜单栏实时一致", m.trayPreview)
		g.frm("显示内容", func() string {
			c := cfg()
			switch {
			case len(c.Pinned) == 0:
				return "还没有菜单栏标的:在标的上点图钉即可加入,此时仅显示图标。显示文字时不再附带图标。"
			case c.TrayContent == core.TrayContentIcon:
				return "只显示 TrendDash 图标,不占用菜单栏宽度。显示文字时不再附带图标。"
			case c.TrayContent == core.TrayContentRotate && len(c.Pinned) > 1:
				return "每 5 秒切换下一只菜单栏标的。显示文字时不再附带图标。"
			case c.TrayContent == core.TrayContentRotate:
				return "至少固定 2 只才会轮播,当前只显示这一只。显示文字时不再附带图标。"
			}
			return "固定显示你指定的那一只。显示文字时不再附带图标。"
		}, m.prefSeg([]segOpt{{"symbol", "指定标的"}, {"rotate", "轮播"}, {"icon", "仅图标"}},
			func(p core.PrefsData) string { return string(p.TrayContent) },
			func(p *core.PrefsData, v string) { p.TrayContent = core.TrayContent(v) }))
		g.frmWhen(needSymbol, func() string {
			if cfg().TrayContent == core.TrayContentIcon {
				return "着色依据"
			}
			return "显示哪一只"
		}, "只能从下面的「菜单栏标的」里选", m.traySymbolPicker)
		g.frmWhen(isText, "显示信息", nil, m.prefSeg(
			[]segOpt{{"price_pct", "价格 + 涨跌幅"}, {"price", "价格"}, {"pct", "涨跌幅"}, {"chg_pct", "涨跌额 + 涨跌幅"}},
			func(p core.PrefsData) string { return string(p.TrayMetric) },
			func(p *core.PrefsData, v string) { p.TrayMetric = core.TrayMetric(v) }))
		g.frmWhen(isText, "名称标识", nil, m.prefSeg([]segOpt{{"name", "名称"}, {"code", "代码"}, {"none", "不显示"}},
			func(p core.PrefsData) string { return string(p.MenuBarLabel) },
			func(p *core.PrefsData, v string) { p.MenuBarLabel = core.LabelMode(v) }))
		g.frmWhen(isText, "涨跌箭头 ▲▼", "文字已按涨跌着色;再叠一个箭头,不依赖颜色也能看出方向(色盲友好)",
			m.prefToggle("涨跌箭头", func(p core.PrefsData) bool { return p.TrayArrow }, func(p *core.PrefsData, v bool) { p.TrayArrow = v }))
		g.frmWhen(func() bool { return !isText() }, "图标随涨跌着色", "开:图标按所选标的涨跌显示红 / 绿;关:跟随系统菜单栏的黑 / 白",
			m.prefToggle("图标随涨跌着色", func(p core.PrefsData) bool { return p.TrayIconTint }, func(p *core.PrefsData, v bool) { p.TrayIconTint = v }))
		g.frm(fmt.Sprintf("菜单栏标的(最多 %d 只)", core.MaxPinned), "轮播与「指定标的」都从这里选;在任意标的上点图钉即可加入",
			m.pinnedChips(func(p core.PrefsData) []string { return p.Pinned }, func(full string) { m.TogglePinned(full) }))
		g.frm("Popover 极简模式(仅名称与涨跌幅)", nil,
			m.prefToggle("Popover 极简模式", func(p core.PrefsData) bool { return p.PopoverMinimal }, func(p *core.PrefsData, v bool) { p.PopoverMinimal = v }))
	})
}

// traySymbolPicker 在菜单栏标的里挑一只(分段控件随标的列表变化)。
func (m *Model) traySymbolPicker() {
	ui.Dynamic(func() {
		pinned := m.PrefsSig.Get().Pinned
		opts := make([]segOpt, 0, len(pinned))
		for _, full := range pinned {
			opts = append(opts, segOpt{Value: full, Title: m.SymbolName(full)})
		}
		segmented(opts, func() string { return m.PrefsSig.Get().TraySymbol }, func(v string) {
			m.UpdatePrefs(func(p *core.PrefsData) { p.TraySymbol = v })
		})
	})
}

// trayPreviewState 菜单栏预览的内容快照(可比较,变化时才重建)。
type trayPreviewState struct {
	title string
	segs  string // 分段文字的可比较形式(色调 + 文字),用来判断是否需要重建
	tint  bool
	trend data.Trend
	has   bool
}

// trayPreview 仿菜单栏的小条:文字模式显示标题,仅图标模式显示品牌图标。
func (m *Model) trayPreview() {
	state := func() trayPreviewState {
		m.PrefsSig.Get()
		now := m.NowSig.Get() // 每秒推进,行情变化随之刷新
		info := m.Tray(int(now.Unix() / 5))
		return trayPreviewState{title: info.Title, segs: brand.SegsKey(info.Segs), tint: info.Tint, trend: info.Trend, has: info.HasQuote}
	}
	ui.Row().Style(s.Background(colChip), s.Radius(7), s.PaddingX(10), s.Height(28), s.Align(s.Center), s.Justify(s.Center),
		s.FontSize(12.5), tnum, s.MinWidth(96), s.NoShrink(true)).Children(func() {
		ui.DynamicOn(state, func(st trayPreviewState) {
			if st.title != "" {
				// 与菜单栏一致:名称用文字色,箭头与行情按涨跌着色。
				ui.Row().Style(s.Align(s.Center), s.FontWeight(s.Semibold)).Children(func() {
					for _, sg := range brand.ParseSegsKey(st.segs) {
						ui.Text(sg.Text).Style(s.NoWrap(true), s.TextColor(m.toneColor(sg.Tone)))
					}
				})
				return
			}
			col := colT1
			if st.tint {
				col = m.trendColor(st.trend)
				if !st.has {
					col = colT2
				}
			}
			ui.Icon(glyphIcon()).Style(s.Width(18), s.Height(18), s.TextColor(col))
		})
	})
}

func (m *Model) secFloat(c *ui.Context) ui.Element {
	// 不透明度滑块:拖动时本地即时跟随,停手 200ms 后再写入偏好(避免拖动期间频繁落盘)。
	opacity := ui.NewSignal(m.PrefsSig.Peek().FloatingOpacity * 100)
	var cancel func()
	ui.Watch(opacity.Get, func(v, _ float64) {
		if cancel != nil {
			cancel()
		}
		cancel = c.After(200*time.Millisecond, func() {
			m.UpdatePrefs(func(p *core.PrefsData) { p.FloatingOpacity = v / 100 })
		})
	})
	return section("悬浮迷你窗", func(g *group) {
		g.frm("显示悬浮窗", nil, m.prefToggle("显示悬浮窗", func(p core.PrefsData) bool { return p.FloatingVisible }, func(p *core.PrefsData, v bool) { p.FloatingVisible = v }))
		g.frm("形态", nil, m.prefSeg([]segOpt{{"capsule", "胶囊"}, {"list", "迷你列表"}, {"card", "卡片"}},
			func(p core.PrefsData) string { return string(p.FloatingStyle) },
			func(p *core.PrefsData, v string) { p.FloatingStyle = core.FloatingStyle(v) }))
		g.frm("背景不透明度", nil, func() {
			ui.Slider(opacity, 30, 100).Label("背景不透明度").Style(s.Width(200))
			ui.Text(func() string { return fmt.Sprintf("%d%%", int(opacity.Get()+.5)) }).Style(s.Width(40), s.FontSize(12), s.TextColor(colT2), tnum, s.TextAlign(s.End))
		})
		g.frm("鼠标移出后淡化", nil, m.prefToggle("鼠标移出后淡化", func(p core.PrefsData) bool { return p.FloatingFade }, func(p *core.PrefsData, v bool) { p.FloatingFade = v }))
		g.frm("穿透锁定(点击穿过悬浮窗,⌥⌘L 解除)", nil,
			m.prefToggle("穿透锁定", func(p core.PrefsData) bool { return p.FloatingClickThrough }, func(p *core.PrefsData, v bool) { p.FloatingClickThrough = v }))
		g.frm("悬浮窗监控的标的", "为空则取当前分组前 6 只",
			m.pinnedChips(func(p core.PrefsData) []string { return p.FloatingSymbols }, func(full string) { m.ToggleFloating(full) }))
	})
}

func (m *Model) secGeneral(c *ui.Context) ui.Element {
	keys := [][2]string{
		{"⌥⌘F", "显示 / 隐藏悬浮窗"}, {"⌥⌘L", "悬浮窗穿透锁定开关"}, {"⌥⌘H", "老板键:一键隐藏 / 恢复所有窗口"},
		{"⌥⌘M", "摸鱼模式开关"}, {"⌘,", "打开偏好设置(应用内任意窗口)"},
	}
	return section("通用", func(g *group) {
		g.frm("开机自启", "通过系统登录项注册", func() {
			switchBtn("开机自启", func() bool { return m.PrefsSig.Get().LaunchAtLogin }, func(on bool) {
				if m.Hooks.SetLaunchAtLogin != nil {
					if err := m.Hooks.SetLaunchAtLogin(on); err != nil {
						c.Toast("设置开机自启失败:" + err.Error())
						return
					}
				}
				m.UpdatePrefs(func(p *core.PrefsData) { p.LaunchAtLogin = on })
			})
		})
		g.frm("全局快捷键", nil, func() {
			ui.Column().Style(s.Align(s.End), s.Gap(4)).Children(func() {
				for _, k := range keys {
					ui.Row().Style(s.Gap(6), s.Align(s.Center), s.FontSize(12), s.TextColor(colT2)).Children(func() {
						ui.Text(k[0]).Style(s.FontSize(11), s.PaddingX(6), s.Radius(5), s.Background(colChip), s.BorderWidth(.5), s.BorderColor(colSep))
						ui.Text(k[1])
					})
				}
			})
		})
	})
}

// provColor 数据源状态点颜色:熔断=红,成功率偏低=橙,否则绿。
func provColor(p data.ProviderStatus) s.Color {
	switch {
	case p.Breaker == data.BreakerOpen:
		return colDanger
	case p.TotalRequest > 0 && p.SuccessRate < 0.8:
		return colWarn
	}
	return colSysGreen
}

func pill(text string, warn bool) {
	ui.Text(text).Style(s.FontSize(10), s.PaddingX(6), s.PaddingY(1), s.Radius(99), s.NoWrap(true),
		s.Background(map[bool]s.Color{true: colDanger.Alpha(.14), false: colAccentSoft}[warn]),
		s.TextColor(map[bool]s.Color{true: colDanger, false: colAccent}[warn]))
}

func (m *Model) secSource() ui.Element {
	return section("行情数据源(高可用)", func(g *group) {
		g.block(func() {
			ui.Dynamic(func() {
				list := m.Providers.Get()
				cur := m.StatusSig.Get().ActiveSource
				if len(list) == 0 {
					ui.Text("暂无数据源状态").Style(s.FontSize(12), s.TextColor(colT2))
				}
				for i, p := range list {
					if i > 0 {
						hairline().Style(s.MarginY(2))
					}
					m.providerRow(p, p.ID == cur)
				}
			})
		})
		g.frm(nil, "腾讯、新浪、东财、雅虎按延迟与成功率自动排序,各自覆盖的品种不同;主源失败/超时会自动切换并对冲请求;连续失败 3 次熔断 30 秒后探测恢复。数据来自公开接口,可能存在延迟,仅供个人参考,不构成投资建议。", nil)
	})
}

func (m *Model) providerRow(p data.ProviderStatus, current bool) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			statusDot(func() s.Color { return provColor(p) })
			ui.Text(p.ID.DisplayName()).Style(s.FontWeight(s.Semibold), s.FontSize(13))
			if current {
				pill("当前", false)
			}
			switch p.Breaker {
			case data.BreakerOpen:
				pill("熔断中 30s", true)
			case data.BreakerHalfOpen:
				pill("半开探测", false)
			}
			ui.Spacer()
			ui.Text(fmt.Sprintf("延迟 %d ms · 成功率 %d%% · 请求 %d 次", p.EWMALatency.Milliseconds(), int(p.SuccessRate*100+.5), p.TotalRequest)).
				Style(s.FontSize(12), tnum, s.TextColor(colT2))
		})
		if p.LastError != "" && (p.Breaker != data.BreakerClosed || p.SuccessRate < 0.8) {
			ui.Text("最近错误:"+p.LastError).Style(s.FontSize(11), s.TextColor(colWarn))
		}
	})
}

func (m *Model) secBackup(c *ui.Context, plan *ui.Signal[*importPlan], open *ui.Signal[bool]) ui.Element {
	return section("备份与迁移", func(g *group) {
		g.frm("自选分组、条目顺序与偏好设置", nil, func() {
			textBtn("导出…", btnOpt{}, func() {
				if m.Hooks.PickSavePath == nil {
					return
				}
				m.Hooks.PickSavePath(core.SuggestedBackupFileName(m.now()), func(path string, ok bool) {
					if ok {
						m.BackupMsg.Set(m.ExportBackupTo(path))
					}
				})
			})
			textBtn("导入…", btnOpt{}, func() {
				if m.Hooks.PickOpenPath == nil {
					return
				}
				m.Hooks.PickOpenPath(func(path string, ok bool) {
					if !ok {
						return
					}
					p, err := m.ReadBackupFile(path)
					if err != nil {
						m.BackupMsg.Set(BackupMsg{Text: err.Error(), Err: true})
						return
					}
					m.BackupMsg.Set(BackupMsg{})
					plan.Set(p)
					open.Set(true)
				})
			})
		})
		g.optional(func() bool { return m.BackupMsg.Get().Text != "" }, func() {
			ui.Text(func() string { return m.BackupMsg.Get().Text }).Style(s.FontSize(12.5), s.TextColor(func() s.Color {
				if m.BackupMsg.Get().Err {
					return colDanger
				}
				return colOk
			}))
		})
		g.frm(nil, "换机器时:在旧机器点「导出」得到一个 .json 文件,拷到新机器后点「导入」,选择「合并」或「替换」即可。备份不含窗口位置、开机自启与更新状态。", nil)
	})
}

// importDialog 导入确认对话框:文件信息、合并/替换、是否导入偏好。
func (m *Model) importDialog(c *ui.Context, plan *ui.Signal[*importPlan], open *ui.Signal[bool]) {
	ui.Dialog(open, func(panel ui.Element) {
		panel.Label("导入备份")
		panel.Style(s.Width(420), s.Padding(0), s.Radius(14), s.Gap(0))
		p := plan.Peek()
		if p == nil {
			return
		}
		replace := ui.NewSignal(p.Replace)
		withSettings := ui.NewSignal(p.IncludeSettings)
		ui.Text("导入备份").Style(s.FontWeight(s.Semibold), s.Padding(16), s.PaddingBottom(14))
		hairline()
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.PaddingY(14), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Background(colCard), s.Radius(10), s.PaddingX(12), s.PaddingY(10), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Icon(icon("doc")).Style(s.Width(22), s.Height(22), s.TextColor(colT2))
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(p.Name).Style(s.FontWeight(s.Semibold), s.FontSize(13), s.SingleLine(true))
					info := fmt.Sprintf("%s · 版本 %s · %d 个分组 · %d 只自选", sizeText(p.Size), p.Parsed.File.AppVersion, len(p.Parsed.File.Watchlist), itemCount(p.Parsed.File))
					if p.Parsed.File.Settings != nil {
						info += " · 含偏好设置"
					}
					ui.Text(info).Style(s.FontSize(11.5), s.TextColor(colT2))
				})
			})
			ui.Text("导入方式").Style(s.FontWeight(s.Semibold), s.FontSize(12), s.MarginTop(10))
			radio := func(title, desc string, isReplace bool) {
				ui.ButtonBase().Label(title).OnClick(func() { replace.Set(isReplace) }).Style(s.Width(s.Fill), s.Gap(8), s.PaddingY(3), s.Align(s.Start), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Box().Style(s.Width(14), s.Height(14), s.Radius(7), s.NoShrink(true), s.MarginTop(2), s.BorderWidth(1.5),
						s.BorderColor(func() s.Color {
							if replace.Get() == isReplace {
								return colAccent
							}
							return colT3
						}), s.Padding(2.5)).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(5), s.Background(func() s.Color {
							if replace.Get() == isReplace {
								return colAccent
							}
							return s.Transparent
						}))
					})
					ui.Column().Style(s.Grow(1), s.Align(s.Start)).Children(func() {
						ui.Text(title).Style(s.FontSize(13))
						ui.Text(desc).Style(s.FontSize(11.5), s.TextColor(colT2))
					})
				})
			}
			radio("合并", "保留现有内容,只补充新增的分组与自选,重复导入不会产生重复项", false)
			radio("替换", "清空现有自选后恢复为备份", true)
			if p.Parsed.File.Settings != nil {
				ui.Checkbox(withSettings, "同时导入偏好设置(刷新间隔、红绿习惯、菜单栏与悬浮窗选项等)").Style(s.MarginTop(10), s.FontSize(12.5))
			}
			if p.Parsed.Dropped > 0 {
				ui.Text(fmt.Sprintf("有 %d 个无法识别的条目将被忽略。", p.Parsed.Dropped)).Style(s.FontSize(11.5), s.TextColor(colWarn))
			}
		})
		hairline()
		ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.PaddingX(16), s.Gap(8), s.Justify(s.End)).Children(func() {
			textBtn("取消", btnOpt{}, func() { open.Set(false) })
			textBtn("导入", btnOpt{kind: btnPrimary}, func() {
				p.Replace, p.IncludeSettings = replace.Peek(), withSettings.Peek()
				m.BackupMsg.Set(m.ApplyImport(p))
				open.Set(false)
			})
		})
	})
}

// ---------- 软件更新 ----------

func (m *Model) secUpdate() ui.Element {
	return section("软件更新", func(g *group) {
		g.frm("当前版本", nil, func() { ui.Text(m.Version).Style(s.FontSize(12), s.TextColor(colT2), tnum) })
		g.frm("自动检查更新", "启动后与每 6 小时检查 GitHub 最新正式版",
			m.prefToggle("自动检查更新", func(p core.PrefsData) bool { return p.AutoCheckUpdates }, func(p *core.PrefsData, v bool) { p.AutoCheckUpdates = v }))
		ui.DynamicOn(func() UpdatePhase { return m.Update.Get().Phase }, func(ph UpdatePhase) {
			m.updateRows(g, ph)
		})
		g.frm(nil, "更新包来自项目的 GitHub Release,下载后校验签名,通过后替换当前应用并自动重启。", nil)
	})
}

func (m *Model) call(f func()) func() {
	return func() {
		if f != nil {
			f()
		}
	}
}

func (m *Model) openURL(url string) func() {
	return func() {
		if m.Hooks.OpenURL != nil {
			m.Hooks.OpenURL(url)
		}
	}
}

// updateRows 按更新阶段渲染状态行。
func (m *Model) updateRows(g *group, ph UpdatePhase) {
	u := func() UpdateState { return m.Update.Get() }
	spinner := func() { ui.Spinner() }
	switch ph {
	case UpdateChecking:
		g.frm("状态", nil, func() { spinner(); ui.Text("正在检查…").Style(s.FontSize(12), s.TextColor(colT2)) })
	case UpdateUpToDate:
		g.frm(func() string { return "已是最新版本(上次检查 " + u().CheckedAt + ")" }, nil, func() {
			textBtn("再次检查", btnOpt{}, m.call(m.Hooks.CheckUpdate))
		})
	case UpdateAvailable:
		g.frm("发现新版本", nil, func() {
			ui.Text(func() string { return u().Version }).Style(s.FontWeight(s.Semibold), s.TextColor(colAccent), s.FontSize(13))
		})
		ui.Show(func() bool { return strings.TrimSpace(u().Notes) != "" }, func() {
			ui.Column().Style(s.Width(s.Fill), s.PaddingX(14), s.PaddingBottom(8)).Children(func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(100), s.Background(colWin), s.Radius(8)).Children(func() {
					ui.Column().Style(s.Padding(8), s.PaddingX(10), s.Gap(2)).Children(func() {
						ui.Text(func() string { return u().Version + " 更新说明" }).Style(s.FontWeight(s.Semibold), s.FontSize(11.5), s.TextColor(colT2))
						ui.Text(func() string { return u().Notes }).Style(s.FontSize(11.5), s.TextColor(colT2), s.LineHeight(1.55))
					})
				})
			})
		})
		g.frm(nil, nil, func() {
			textBtn("立即更新并重启", btnOpt{kind: btnPrimary}, m.call(m.Hooks.InstallUpdate))
			textBtn("跳过此版本", btnOpt{}, m.call(m.Hooks.SkipUpdate))
			textBtn("查看发布页", btnOpt{kind: btnPlain}, func() {
				m.openURL(releasesURL + "/tag/v" + strings.TrimPrefix(u().Version, "v"))()
			})
		})
	case UpdateDownloading:
		g.frm(func() string { return "正在下载 " + u().Version }, nil, func() {
			ui.ProgressBar(func() float64 { return u().Progress / 100 }).Style(s.Width(140))
			ui.Text(func() string { return fmt.Sprintf("%d%%", int(u().Progress+.5)) }).Style(s.Width(36), s.TextAlign(s.End), s.FontSize(12), s.TextColor(colT2), tnum)
		})
	case UpdateVerifying:
		g.frm(func() string { return "正在校验 " + u().Version }, "SHA-256 与 Ed25519 签名", spinner)
	case UpdateInstalling:
		g.frm(func() string { return "正在安装 " + u().Version }, nil, func() {
			spinner()
			ui.Text("应用即将重启…").Style(s.FontSize(12), s.TextColor(colT2))
		})
	case UpdateFailed:
		g.block(func() {
			ui.Text(func() string { return u().Err }).Style(s.FontSize(12.5), s.TextColor(colDanger))
			ui.Row().Style(s.Gap(8)).Children(func() {
				textBtn("重试", btnOpt{}, m.call(m.Hooks.CheckUpdate))
				textBtn("手动下载", btnOpt{kind: btnPlain}, m.openURL(releasesURL+"/latest"))
			})
		})
	default:
		g.frm("尚未检查", nil, func() { textBtn("检查更新", btnOpt{}, m.call(m.Hooks.CheckUpdate)) })
	}
}

func (m *Model) secAbout() ui.Element {
	return section("关于", func(g *group) {
		g.frm("应用", nil, func() { ui.Text("TrendDash " + m.Version).Style(s.FontSize(12.5)) })
		g.frm("作者", nil, func() { ui.Link("ixxxxoooo", "https://github.com/ixxxxoooo").Style(s.FontSize(12.5)) })
		g.frm("简介", nil, func() {
			ui.Text("原生 macOS 菜单栏行情监控:A 股、期货、贵金属、全球指数").Style(s.FontSize(12), s.TextColor(colT2), s.TextAlign(s.End), s.MaxWidth(340))
		})
		g.frm("技术栈", nil, func() { ui.Text("Go · MyGO 原生 UI").Style(s.FontSize(12), s.TextColor(colT2)) })
		g.frm("开源协议", nil, func() { ui.Text("MIT License").Style(s.FontSize(12), s.TextColor(colT2)) })
		g.frm("项目地址", nil, func() {
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Icon(icon("link")).Style(s.Width(12), s.Height(12), s.TextColor(colAccent))
				ui.Link("github.com/ixxxxoooo/TrendDash", repoURL).Style(s.FontSize(12.5))
			})
		})
	})
}

// toneColor 菜单栏文字色调对应的界面颜色(设置里的预览用)。
func (m *Model) toneColor(t brand.Tone) s.Color {
	switch t {
	case brand.ToneUp:
		return m.trendColor(data.TrendUp)
	case brand.ToneDown:
		return m.trendColor(data.TrendDown)
	case brand.ToneFlat:
		return colT2
	case brand.ToneWarn:
		return colWarn
	}
	return colT1
}

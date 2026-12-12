package gui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const settingsNavWidth = 212

// settingsWindow 设置占满整个主窗口:左侧导航 + 右侧可滚动内容(scroll-spy 联动)。
func (m *Model) settingsWindow(c *ui.Context) {
	bar := c.TitleBar()
	query := ui.NewSignal("")
	ss := newSettingsSearch(query)
	active := ui.NewSignal("look")
	spyLock := ui.NewSignal(int64(0))
	scroll := ui.NewScrollState()

	importPlan := ui.NewSignal[*importPlan](nil)
	importOpen := ui.NewSignal(false)

	var anchors []settingsSectionRef
	var jump func(string)

	ui.Shortcut(0, ui.KeyEscape, func() { m.Settings.Set(false) })
	ui.Shortcut(ui.Super, ui.KeyComma, func() { m.Settings.Update(func(b bool) bool { return !b }) })

	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(colWin)).Children(func() {
		ui.Column().Style(s.Width(settingsNavWidth), s.Height(s.Fill), s.NoShrink(true), s.Background(colSide)).Children(func() {
			ui.Column().Style(s.Dynamic(func() s.Attr {
				b := bar.Get()
				pad := float32(b.Height)
				if pad < 8 {
					pad = 8
				}
				return s.PaddingTop(pad)
			}), s.PaddingX(12), s.PaddingBottom(8), s.Gap(10), s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					textBtn("返回", btnOpt{small: true, kind: btnPlain}, func() { m.Settings.Set(false) })
					ui.Text("偏好设置").Style(s.FontWeight(s.Semibold), s.FontSize(13))
				})
				searchField(query, "搜索设置")
				ui.ScrollView().Style(s.Grow(1), s.Basis(0), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Gap(2), s.PaddingBottom(8)).Children(func() {
						for _, g := range settingsNavOrder {
							g := g
							ui.Text(g.Title).Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colT3), s.MarginTop(8), s.MarginBottom(4), s.MarginLeft(4))
							for _, it := range g.Items {
								it := it
								navRow(it.Title, func() bool { return active.Get() == it.ID }, func() {
									active.Set(it.ID)
									spyLock.Set(time.Now().Add(700 * time.Millisecond).UnixMilli())
									if jump != nil {
										jump(it.ID)
									}
								})
							}
						}
					})
				})
				ui.Row().Style(s.FontSize(10.5), s.TextColor(colT3), s.PaddingX(4)).Children(func() {
					ui.Text("TrendDash " + m.Version)
					ui.Spacer()
					ui.Text("⌘,").Style(s.FontSize(10), s.PaddingX(4), s.Radius(4), s.Background(colChip))
				})
			})
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
				b := bar.Get()
				h := float32(b.Height)
				if h < 40 {
					h = 40
				}
				return s.Of(s.Width(s.Fill), s.Height(h), s.NoShrink(true),
					s.Align(s.Center), s.PaddingX(20), s.Gap(6), s.FontSize(13))
			})).Children(func() {
				ui.Text("偏好设置").Style(s.TextColor(colT2))
				ui.Text("›").Style(s.TextColor(colT3))
				ui.Text(func() string { return settingsNavTitle(active.Get()) }).Style(s.FontWeight(s.Semibold))
			})
			ui.ScrollView().TrackScroll(scroll).Style(s.Grow(1), s.Basis(0), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MaxWidth(640), s.AlignSelf(s.Center), s.PaddingX(20), s.PaddingTop(18), s.PaddingBottom(32)).Children(func() {
					jump = m.renderSettingsSections(c, ss, importPlan, importOpen, &anchors)
					ui.Show(func() bool { return ss.query() != "" && !settingsSearchAny(ss) }, func() {
						ui.Column().Style(s.PaddingY(48), s.Align(s.Center)).Children(func() {
							ui.Text("没有匹配的设置").Style(s.FontSize(14), s.TextColor(colT2))
							ui.Text("换个关键词试试").Style(s.FontSize(12), s.TextColor(colT3), s.MarginTop(6))
						})
					})
					ui.Box().Style(s.Height(240))
				})
			})
		})
	})

	ui.Watch(func() float32 { return scroll.Y() }, func(y, _ float32) {
		if time.Now().UnixMilli() < spyLock.Get() || len(anchors) == 0 {
			return
		}
		// 锚点的 Bounds 随滚动变化,只用它们之间的相对距离(= 内容里的位置差)与滚动量比较。
		top0 := anchors[0].el.Bounds().Y
		laid := false
		for _, a := range anchors[1:] {
			if a.el.Bounds().Y != top0 {
				laid = true
			}
		}
		if !laid {
			return // 还没完成布局(所有锚点坐标相同),不判断
		}
		const lead = 14 // 内容顶部内边距 18 之外的提前量
		cur := anchors[0].id
		for _, a := range anchors {
			if a.el.Bounds().Y-top0 <= y+lead {
				cur = a.id
			}
		}
		if active.Get() != cur {
			active.Set(cur)
		}
	})
}

func navRow(title string, on boolFn, click func()) ui.Element {
	return ui.ButtonBase().Label(title).OnClick(click).Style(
		s.Width(s.Fill), s.Gap(8), s.PaddingX(10), s.PaddingY(6), s.Radius(8), s.FontSize(12.5),
		s.Justify(s.Start), s.Cursor(s.CursorPointer), s.TextColor(colT1), s.Background(s.Transparent),
		s.Hover(s.Background(colHover)),
		s.When(on, s.Background(colAccentSoft), s.TextColor(colAccent), s.FontWeight(s.Semibold)),
	).Children(func() { ui.Text(title).Style(s.SingleLine(true)) })
}

// settingsSearchAny 搜索时是否至少有一个常见关键字可匹配(空态兜底)。
func settingsSearchAny(ss *settingsSearch) bool {
	q := ss.query()
	if q == "" {
		return true
	}
	blobs := []string{
		"外观 红涨绿跌 摸鱼 主题", "主窗口 分类 看板 排序", "看板 指数 模块 刷新",
		"菜单栏 轮播 图钉", "悬浮窗 穿透 透明度", "刷新 间隔", "数据源 腾讯 新浪",
		"历史 缓存 清除", "交易日历 竞价 时段", "快讯 提醒 关键词 来源",
		"技术标签 均线 MACD", "提醒 通知", "通用 快捷键 自启", "备份 导入 导出",
		"更新 版本", "关于 TrendDash",
	}
	for _, b := range blobs {
		if ss.matchParts("", b) {
			return true
		}
	}
	return false
}

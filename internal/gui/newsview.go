package gui

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/news"
)

type newsViewState struct {
	tab   *ui.Signal[string]
	src   *ui.Signal[string]
	query *ui.Signal[string]
	limit *ui.Signal[int]
	rev   *ui.Signal[int]
	open  map[string]bool
}

func (m *Model) newNewsViewState() *newsViewState {
	return &newsViewState{
		tab:   ui.NewSignal("all"),
		src:   ui.NewSignal("全部来源"),
		query: ui.NewSignal(""),
		limit: ui.NewSignal(40),
		rev:   ui.NewSignal(0),
		open:  map[string]bool{},
	}
}

func (m *Model) newsView(c *ui.Context) {
	st := m.newNewsViewState()

	// 进入视图即视为已读(视图每次进入只构造一次)。
	m.svc.News.MarkAllRead()
	m.bumpNews()

	ui.Watch(m.NowSig.Get, func(time.Time, time.Time) {
		m.pruneNewsFresh()
		m.bumpNews()
	})

	ui.Column().Style(s.Width(s.Fill), s.Gap(0)).Children(func() {
		m.newsHead(c, st)
		m.newsBar(st)
		ui.Dynamic(func() {
			m.newsRev.Get()
			st.rev.Get()
			m.newsList(c, st)
		})
		ui.Text("快讯来自公开网页接口(财联社 / 新浪 / 同花顺 / 华尔街见闻),同一事件多源转载时只保留一条(优先财联社)。").Style(
			s.MarginTop(14), s.FontSize(11), s.TextColor(colT2), s.LineHeight(1.45))
	})
}

func (m *Model) newsHead(c *ui.Context, st *newsViewState) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(8), s.MarginBottom(12)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text("快讯").Style(s.FontSize(22), s.FontWeight(s.Bold))
			ui.Row().Style(s.Gap(8), s.Wrap(true), s.FontSize(11.5), s.TextColor(colT2), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Gap(5), s.Align(s.Center), s.PaddingX(6), s.PaddingY(2), s.Radius(5),
					s.Background(colOk.Alpha(.16)), s.TextColor(colOk)).Children(func() {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(colOk))
					ui.Text("实时")
				})
				ui.Text(func() string {
					p := m.PrefsSig.Get()
					last := m.newsLastPoll.Get()
					msg := fmt.Sprintf("每 %d 秒刷新", p.NewsRefresh)
					if !last.IsZero() {
						msg += " · 上次 " + fmtClock(last)
					}
					return msg
				})
				ui.Dynamic(func() {
					m.newsRev.Get()
					m.PrefsSig.Get()
					m.newsSourceHealth(c)
				})
			})
		})
		ui.Spacer()
		ui.ButtonBase().Label("快讯提醒开关").OnClick(func() {
			m.UpdatePrefs(func(p *core.PrefsData) { p.NewsAlert = !p.NewsAlert })
		}).Style(
			s.Height(22), s.PaddingX(8), s.Radius(7), s.FontSize(11.5), s.BorderWidth(.5), s.BorderColor(colSep),
			s.Cursor(s.CursorPointer), fadeColors, s.Hover(s.Background(colHover)),
			s.When(func() bool { return m.PrefsSig.Get().NewsAlert }, s.Background(colAccentSoft), s.TextColor(colAccent)),
		).Children(func() {
			ui.Text(func() string {
				if m.PrefsSig.Get().NewsAlert {
					return "提醒 开"
				}
				return "提醒 关"
			})
		})
		textBtn("提醒规则…", btnOpt{small: true}, func() {
			if m.Hooks.OpenSettings != nil {
				m.Hooks.OpenSettings("sec-news")
			} else {
				m.ShowSettings("sec-news")
			}
		})
	})
}

func (m *Model) newsSourceHealth(c *ui.Context) {
	if m.svc.Poller == nil {
		return
	}
	p := m.PrefsSig.Get()
	allow := make(map[string]bool)
	for _, s := range p.NewsSrcs {
		allow[s] = true
	}
	h := m.svc.Poller.Health()
	for _, id := range news.AllSources {
		id := id
		if !allow[string(id)] {
			m.newsSrcBadge(c, id, "关闭", colT3, func() {
				if m.Hooks.OpenSettings != nil {
					m.Hooks.OpenSettings("sec-news")
				}
			})
			continue
		}
		st := h[id]
		switch {
		case st.OK:
			m.newsSrcBadge(c, id, "正常", colOk, nil)
		case st.Err != "":
			m.newsSrcBadge(c, id, "失败", colDanger, m.retryNewsPoll)
		default:
			m.newsSrcBadge(c, id, "…", colT2, m.retryNewsPoll)
		}
	}
}

func (m *Model) newsSrcBadge(c *ui.Context, id news.SourceID, status string, color s.Color, click func()) {
	label := id.Title() + " " + status
	el := ui.ButtonBase().Label(label).Style(
		s.FontSize(10.5), s.PaddingX(6), s.PaddingY(2), s.Radius(4), s.Background(colChip),
		s.TextColor(color), s.Cursor(s.CursorPointer), fadeColors, s.Hover(s.Background(colHover)),
	)
	if click != nil {
		el = el.OnClick(click)
	}
	el.Children(func() { ui.Text(label) })
}

func (m *Model) newsBar(st *newsViewState) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.MarginBottom(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
		segmented([]segOpt{
			{"all", "全部"}, {"imp", "重要"}, {"watch", "自选相关"},
		}, st.tab.Get, st.tab.Set)
		searchField(st.query, "搜索快讯").Style(s.Width(190), s.MinWidth(140))
		ui.Select(st.src, m.newsSrcOptions()).Label("来源").Style(s.Width(150), s.FontSize(12))
		ui.Spacer()
		textBtn("全部已读", btnOpt{small: true, kind: btnPlain}, func() {
			m.svc.News.MarkAllRead()
			m.bumpNews()
		})
	})
}

func (m *Model) newsSrcOptions() func() []string {
	return func() []string {
		p := m.PrefsSig.Get()
		opts := []string{"全部来源"}
		for _, id := range news.AllSources {
			if contains(p.NewsSrcs, string(id)) {
				opts = append(opts, id.Title())
			}
		}
		return opts
	}
}

func (m *Model) newsList(c *ui.Context, st *newsViewState) {
	if m.svc == nil || m.svc.News == nil {
		m.newsEmpty("快讯服务未就绪", nil)
		return
	}
	p := m.PrefsSig.Get()
	var sources []news.SourceID
	for _, id := range news.AllSources {
		if contains(p.NewsSrcs, string(id)) {
			sources = append(sources, id)
		}
	}
	flt := news.Filter{
		Sources: sources,
		Query:   strings.TrimSpace(st.query.Get()),
		Limit:   st.limit.Get(),
	}
	switch st.tab.Get() {
	case "imp":
		flt.MinLevel = news.LevelImportant
	case "watch":
		w := m.watchStockSet()
		for full := range w {
			flt.OnlyStocks = append(flt.OnlyStocks, full)
		}
		if len(flt.OnlyStocks) == 0 {
			m.newsEmpty("自选为空,无法筛选「自选相关」", nil)
			return
		}
	}
	if src := st.src.Get(); src != "全部来源" && src != "" {
		var pick []news.SourceID
		for _, id := range news.AllSources {
			if id.Title() == src {
				pick = []news.SourceID{id}
				break
			}
		}
		if len(pick) > 0 {
			flt.Sources = pick
		}
	}
	items := m.svc.News.List(flt)
	if len(items) == 0 {
		if m.newsAllSourcesFailed() {
			m.newsEmpty("全部来源暂时不可用", m.retryNewsPoll)
		} else {
			m.newsEmpty("没有符合条件的快讯", m.retryNewsPoll)
		}
		return
	}
	watch := m.watchStockSet()
	var lastDay string
	for _, it := range items {
		day := chinatime.DayString(it.Time)
		if day != lastDay {
			lastDay = day
			ui.Text(m.newsDayLabel(it.Time)).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(colT2),
				s.PaddingTop(12), s.PaddingBottom(4))
		}
		m.newsRow(c, st, it, watch)
	}
	if len(items) >= st.limit.Get() {
		ui.Row().Style(s.MarginTop(8)).Children(func() {
			textBtn("加载更多", btnOpt{small: true}, func() {
				st.limit.Update(func(n int) int { return n + 40 })
			})
		})
	}
}

func (m *Model) newsDayLabel(t time.Time) string {
	now := chinatime.In(m.now())
	t = chinatime.In(t)
	if chinatime.IsSameDay(t, now) {
		return "今天 " + t.Format("01-02") + " " + newsWeekdayCN(t.Weekday())
	}
	yesterday := now.AddDate(0, 0, -1)
	if chinatime.IsSameDay(t, yesterday) {
		return "昨天 " + t.Format("01-02") + " " + newsWeekdayCN(t.Weekday())
	}
	return t.Format("2006-01-02")
}

func newsWeekdayCN(w time.Weekday) string {
	return [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}[w]
}

func (m *Model) newsRow(c *ui.Context, st *newsViewState, it news.Item, watch map[string]bool) {
	fresh := m.newsIsFresh(it.ID)
	open := st.open[it.ID]
	lvStyle := newsLevelStyle(it.Level)
	ui.Row().OnClick(func() {
		st.open[it.ID] = !st.open[it.ID]
		st.rev.Update(func(n int) int { return n + 1 })
	}).Style(
		s.Width(s.Fill), s.Padding(8, 10, 10, 4), s.Radius(10), s.Cursor(s.CursorDefault), s.Gap(10),
		s.When(func() bool { return fresh }, s.Background(colAccentSoft)),
		s.Hover(s.Background(colHover)),
	).Children(func() {
		ui.Text(fmtHourMinute(it.Time)).Style(s.Width(44), s.FontSize(12), s.TextColor(colT2), s.TextAlign(s.End), tnum)
		ui.Column().Style(s.Width(14), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(lvStyle.dot))
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Wrap(true), s.FontSize(10.5)).Children(func() {
				ui.Text(newsPrimaryTitle(it)).Style(s.PaddingX(6), s.PaddingY(1), s.Radius(4), s.Background(colChip), s.TextColor(colT2))
				if it.Level >= news.LevelImportant {
					ui.Text("重要").Style(s.PaddingX(6), s.PaddingY(1), s.Radius(4), s.Background(colDanger.Alpha(.14)), s.TextColor(colDanger))
				}
				if newsItemInWatch(it, watch) {
					ui.Text("自选").Style(s.PaddingX(6), s.PaddingY(1), s.Radius(4), s.Background(colAccentSoft), s.TextColor(colAccent))
				}
				if fresh {
					ui.Text("新").Style(s.PaddingX(6), s.PaddingY(1), s.Radius(4), s.Background(colAccent), s.TextColor(colWhite))
				}
			})
			body := it.Content
			if it.Title != "" {
				body = it.Title + " " + it.Content
			}
			ui.Text(func() string {
				if open {
					return body
				}
				return truncateRunes(body, 160)
			}).Style(s.FontSize(13), s.LineHeight(1.65), s.TextColor(lvStyle.text))
			if len(it.Stocks) > 0 {
				ui.Row().Style(s.Gap(6), s.Wrap(true), s.MarginTop(2)).Children(func() {
					for _, full := range it.Stocks {
						full := full
						if sym, ok := data.ParseSymbol(full); ok {
							q := m.Quote(sym.Full())
							name := m.SymbolName(full)
							ui.ButtonBase().Label(name).OnClick(func() {
								m.View.Set(ViewList)
								m.pickSymbol(full)
							}).Style(
								s.Height(22), s.PaddingX(9), s.Radius(11), s.Background(colChip), s.FontSize(11.5),
								s.Gap(6), s.Cursor(s.CursorPointer), fadeColors, s.Hover(s.Background(colHover)),
							).Children(func() {
								ui.Text(name)
								ui.Text(m.quoteText(q, fPct)).Style(s.FontSize(11), s.FontWeight(s.Semibold), tnum,
									s.TextColor(m.quoteColorOr(q, fPct, colT2)))
							})
						}
					}
				})
			}
			if open {
				ui.Row().Style(s.Gap(6), s.MarginTop(6)).Children(func() {
					textBtn("复制", btnOpt{small: true}, func() {
						c.Toast("已复制")
					})
					if it.URL != "" {
						textBtn("原文", btnOpt{small: true}, func() {
							if m.Hooks.OpenURL != nil {
								m.Hooks.OpenURL(it.URL)
							}
							c.Toast("已在浏览器打开原文")
						})
					}
				})
			}
		})
	})
}

type newsLevelColors struct {
	dot, text s.Color
}

func newsLevelStyle(lv news.Level) newsLevelColors {
	if lv >= news.LevelImportant {
		return newsLevelColors{colDanger, colDanger}
	}
	if lv > news.LevelNormal {
		return newsLevelColors{colAccent, colT1}
	}
	return newsLevelColors{colT3, colT1}
}

func newsPrimaryTitle(it news.Item) string {
	for _, id := range it.Sources {
		return id.Title()
	}
	return "快讯"
}

func newsItemInWatch(it news.Item, watch map[string]bool) bool {
	for _, s := range it.Stocks {
		if watch[s] {
			return true
		}
	}
	return false
}

func (m *Model) newsAllSourcesFailed() bool {
	if m.svc.Poller == nil {
		return true
	}
	p := m.Prefs.Get()
	h := m.svc.Poller.Health()
	for _, id := range news.AllSources {
		if !contains(p.NewsSrcs, string(id)) {
			continue
		}
		if h[id].OK {
			return false
		}
	}
	return true
}

func truncateRunes(s string, max int) string {
	rs := []rune(s)
	if len(rs) <= max {
		return s
	}
	return string(rs[:max]) + "…"
}

func (m *Model) newsEmpty(msg string, retry func()) {
	ui.Column().Style(s.Width(s.Fill), s.PaddingY(48), s.Align(s.Center), s.Gap(10), s.TextColor(colT2)).Children(func() {
		ui.Text(msg).Style(s.FontSize(13))
		if retry != nil {
			textBtn("重试", btnOpt{small: true, kind: btnPrimary}, retry)
		}
	})
}

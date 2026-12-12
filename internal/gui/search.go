package gui

import (
	"context"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// searchState 远程搜索的状态与结果(含查询词,避免旧结果串到新查询上)。
type searchState struct {
	Query   string
	Loading bool
	Err     string
	Results []data.SearchResult
}

// searchVM 管理一个搜索框的「防抖 + 远程搜索 + 取消」,Popover 与主窗口「添加自选」共用。
type searchVM struct {
	m      *Model
	query  *ui.Signal[string]
	state  *ui.Signal[searchState]
	cancel context.CancelFunc
	timer  func()
	seq    int
}

// searchDebounce 输入停顿多久后发起远程搜索。
const searchDebounce = 250 * time.Millisecond

// newSearchVM 在视图构造期调用:监听 query,停顿后搜索。
func (m *Model) newSearchVM(query *ui.Signal[string]) *searchVM {
	v := &searchVM{m: m, query: query}
	v.state = ui.NewSignalFunc(searchState{}, func(a, b searchState) bool { return false })
	c := ui.Current()
	ui.Watch(func() string { return strings.TrimSpace(query.Get()) }, func(q, _ string) {
		v.run(c, q)
	})
	return v
}

func (v *searchVM) run(c *ui.Context, q string) {
	if v.timer != nil {
		v.timer()
		v.timer = nil
	}
	if v.cancel != nil {
		v.cancel()
		v.cancel = nil
	}
	v.seq++
	seq := v.seq
	if q == "" {
		v.state.Set(searchState{})
		return
	}
	v.state.Set(searchState{Query: q, Loading: true})
	start := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		v.cancel = cancel
		go func() {
			res, err := v.m.Searcher.Search(ctx, q)
			v.m.post(func() {
				if seq != v.seq {
					return
				}
				st := searchState{Query: q, Results: res}
				if err != nil && len(res) == 0 {
					st.Err = "搜索失败,请检查网络后重试"
				}
				v.state.Set(st)
			})
		}()
	}
	if c == nil {
		start()
		return
	}
	v.timer = c.After(searchDebounce, start)
}

// localMatches 本地自选即时匹配(拼音首字母 / 名称 / 代码),去重,最多 4 条。
func (m *Model) localMatches(keyword string) []core.WatchItem {
	seen := map[data.Symbol]bool{}
	var out []core.WatchItem
	for _, g := range m.GroupsSig.Get() {
		for _, it := range g.Items {
			if core.MatchItem(it, keyword) && !seen[it.Symbol] {
				seen[it.Symbol] = true
				out = append(out, it)
			}
		}
	}
	if len(out) > 4 {
		out = out[:4]
	}
	return out
}

// searchResults 搜索结果列表:自选中(本地即时)+ 搜索结果(远程),点 + 加入目标分组。
// groupID 返回要加入的分组;onAdded 在加入成功后回调(用于提示)。
func (m *Model) searchResults(v *searchVM, groupID func() string, onAdded func(name, group string, added bool)) {
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Dynamic(func() {
			q := strings.TrimSpace(v.query.Get())
			st := v.state.Get()
			groups := m.GroupsSig.Get()
			local := m.localMatches(q)
			inList := map[data.Symbol]bool{}
			for _, g := range groups {
				for _, it := range g.Items {
					inList[it.Symbol] = true
				}
			}
			var remote []data.SearchResult
			if st.Query == q {
				for _, r := range st.Results {
					if !inList[r.Symbol] {
						remote = append(remote, r)
					}
				}
			}
			if len(remote) > 6 {
				remote = remote[:6]
			}
			if len(local) > 0 {
				sectionLabel("自选中")
				for _, it := range local {
					searchRow(it.Name, it.Symbol, true, nil)
				}
			}
			if len(remote) > 0 {
				sectionLabel("搜索结果(腾讯 / 新浪 / 东财)")
				for _, r := range remote {
					searchRow(r.Name, r.Symbol, false, func() {
						gid := groupID()
						added := m.AddSymbol(r, gid)
						name := ""
						for _, g := range m.Watch.Groups() {
							if gid == "" || g.ID == gid {
								name = g.Name
								break
							}
						}
						onAdded(r.Name, name, added)
					})
				}
			}
			if len(local) == 0 && len(remote) == 0 {
				switch {
				case st.Query == q && st.Loading:
					emptyHint("search", "搜索中…", "")
				case st.Query == q && st.Err != "":
					emptyHint("warn", st.Err, "")
				default:
					emptyHint("search", "没有找到「"+q+"」", "试试拼音首字母(GZMT)、中文名或 6 位代码")
				}
			}
		})
	})
}

func sectionLabel(t string) {
	ui.Text(t).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colT2), s.PaddingX(14), s.PaddingTop(8), s.PaddingBottom(2))
}

// searchRow 一条搜索结果:名称 + 板块标签、市场与代码;右侧 ✓(已在自选)或 + 按钮。
func searchRow(name string, sym data.Symbol, done bool, add func()) {
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.PaddingX(14), s.PaddingY(5), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Medium), s.SingleLine(true))
				kindTag(sym.Kind())
			})
			ui.Text(sym.MarketTag()+" "+sym.DisplayCode()).Style(s.FontSize(10.5), s.TextColor(colT2), tnum)
		})
		if done {
			ui.Icon(icon("check")).Style(s.Width(14), s.Height(14), s.TextColor(colT3))
			return
		}
		ui.ButtonBase().Label("添加到自选").Tooltip("添加到自选").OnClick(add).Style(
			s.Width(22), s.Height(22), s.Radius(11), s.Align(s.Center), s.Justify(s.Center),
			s.Background(colAccentSoft), s.TextColor(colAccent), fadeColors, s.Hover(s.Background(colAccent), s.TextColor(colWhite)),
			s.Cursor(s.CursorPointer),
		).Children(func() { ui.Icon(icon("plus")).Style(s.Width(12), s.Height(12)) })
	})
}

// emptyHint 居中的空状态:图标 + 文案(+ 次级提示)。
func emptyHint(iconName, text, sub string) {
	ui.Column().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.TextColor(colT2)).Children(func() {
		ui.Icon(icon(iconName)).Style(s.Width(22), s.Height(22), s.TextColor(colT3))
		ui.Text(text).Style(s.FontSize(12), s.TextAlign(s.Center))
		if sub != "" {
			ui.Text(sub).Style(s.FontSize(12), s.TextAlign(s.Center), s.TextColor(colT3))
		}
	})
}

package gui

import (
	"strings"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 主窗口「分类」的数据层:全部 / 分组 / 智能分类的内容、汇总与排序。
// 这些函数会读取信号(偏好、分组、行情),在绑定里调用时自动订阅它们。

// catDef 一个分类的展示信息。
type catDef struct {
	ID, Name, Icon string
	Smart          bool
}

// pctOf 标的当前涨跌幅(%);没有有效行情时 ok=false。
func (m *Model) pctOf(it core.WatchItem) (float64, bool) {
	vm := m.Quote(it.Symbol.Full()).Get()
	if !vm.OK || vm.Q.PrevClose <= 0 {
		return 0, false
	}
	return vm.Q.ChangePercent(), true
}

// categories 分类栏里的全部分类(全部 → 各分组 → 智能分类)。
func (m *Model) categories() []catDef {
	out := []catDef{{ID: core.CatAll, Name: "全部", Icon: "grid"}}
	for _, g := range m.GroupsSig.Get() {
		out = append(out, catDef{ID: g.ID, Name: g.Name, Icon: "folder"})
	}
	if m.PrefsSig.Get().SmartCats {
		all := core.UniqueItems(m.GroupsSig.Get())
		for _, sc := range core.SmartRankCategories {
			out = append(out, catDef{ID: sc.ID, Name: sc.Name, Icon: sc.Icon, Smart: true})
		}
		for _, sc := range core.SmartTypeCategories {
			if len(core.SmartItems(sc.ID, all, nil, nil, m.pctOf)) == 0 {
				continue
			}
			out = append(out, catDef{ID: sc.ID, Name: sc.Name, Icon: sc.Icon, Smart: true})
		}
	}
	return out
}

// resolveCat 把可能已失效的分类 ID(分组被删、智能分类被关)回落为「全部」。
func (m *Model) resolveCat(id string) string {
	if id == "" || id == core.CatAll {
		return core.CatAll
	}
	for _, c := range m.categories() {
		if c.ID == id {
			return id
		}
	}
	return core.CatAll
}

// catName 分类名称。
func (m *Model) catName(id string) string {
	for _, c := range m.categories() {
		if c.ID == id {
			return c.Name
		}
	}
	return "全部"
}

// catItems 某分类的全部标的(未排序、未过滤)。「全部」按首次出现去重;智能分类由规则生成。
func (m *Model) catItems(id string) []core.WatchItem {
	groups := m.GroupsSig.Get()
	switch {
	case id == core.CatAll:
		return core.UniqueItems(groups)
	case core.IsSmartCategory(id):
		p := m.PrefsSig.Get()
		return core.SmartItems(id, core.UniqueItems(groups), p.Pinned, p.Recent, m.pctOf)
	}
	for _, g := range groups {
		if g.ID == id {
			return g.Items
		}
	}
	return nil
}

// catStat 某分类的汇总(涨跌平家数与平均涨幅)。
func (m *Model) catStat(id string) core.CatStat {
	items := m.catItems(id)
	pcts := make([]float64, 0, len(items))
	for _, it := range items {
		if p, ok := m.pctOf(it); ok {
			pcts = append(pcts, p)
		}
	}
	return core.ComputeCatStat(len(items), pcts)
}

// sortedItems 按当前排序方式排列;智能分类的顺序由规则决定,不再二次排序。
func (m *Model) sortedItems(id string, items []core.WatchItem) []core.WatchItem {
	if core.IsSmartCategory(id) {
		return items
	}
	return core.SortItems(items, m.PrefsSig.Get().SortBy, m.pctOf)
}

// listEntry 标的列表里的一行:分组标题或自选条目。
type listEntry struct {
	Header  bool
	GroupID string
	Name    string // 分组标题文字
	Count   int    // 分组标题的标的数
	ItemID  string
}

func entriesEqual(a, b []listEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// listEntries 当前分类 + 过滤词下要展示的行。「全部」且为自定义排序时按分组分段(带分组标题),
// 其余情况是一张平铺的列表。key 为已去空白的过滤词。
func (m *Model) listEntries(cat, key string) []listEntry {
	match := func(it core.WatchItem) bool { return m.matchFilter(key, it) }
	sortBy := m.PrefsSig.Get().SortBy
	var out []listEntry
	if cat == core.CatAll && sortBy == core.SortCustom {
		for _, g := range m.GroupsSig.Get() {
			var rows []listEntry
			for _, it := range g.Items {
				if match(it) {
					rows = append(rows, listEntry{GroupID: g.ID, ItemID: it.ID})
				}
			}
			if len(rows) == 0 {
				continue
			}
			out = append(out, listEntry{Header: true, GroupID: g.ID, Name: g.Name, Count: len(g.Items)})
			out = append(out, rows...)
		}
		return out
	}
	items := m.catItems(cat)
	var filtered []core.WatchItem
	for _, it := range items {
		if match(it) {
			filtered = append(filtered, it)
		}
	}
	for _, it := range m.sortedItems(cat, filtered) {
		gid := ""
		if g, ok := m.Watch.GroupOf(it.Symbol); ok {
			gid = g.ID
		}
		if !core.IsSmartCategory(cat) && cat != core.CatAll {
			gid = cat
		}
		out = append(out, listEntry{GroupID: gid, ItemID: it.ID})
	}
	return out
}

// itemByID 在当前分组里找条目及其所在分组与序号。
func (m *Model) itemByID(id string) (core.WatchItem, core.WatchGroup, int, bool) {
	for _, g := range m.GroupsSig.Peek() {
		for i, it := range g.Items {
			if it.ID == id {
				return it, g, i, true
			}
		}
	}
	return core.WatchItem{}, core.WatchGroup{}, 0, false
}

// matchOutside 过滤词在「全部」里的匹配数(当前分类无匹配时给出「在全部中查看」)。
func (m *Model) matchOutside(key string) int {
	n := 0
	for _, it := range core.UniqueItems(m.GroupsSig.Peek()) {
		if m.matchFilter(key, it) {
			n++
		}
	}
	return n
}

// pickSymbol 选中一只标的,并记入「最近查看」。
func (m *Model) pickSymbol(full string) {
	m.View.Set(ViewList)
	m.Settings.Set(false)
	// 先登记「最近查看」再切换选中项:选中项校验以自选 + 最近查看为准,顺序反了会被当成无效选择而回退。
	if full != "" {
		if cur := m.Prefs.Get().Recent; len(cur) == 0 || cur[0] != full {
			m.UpdatePrefs(func(p *core.PrefsData) { p.Recent = core.PushRecent(p.Recent, full) })
		}
	}
	m.Sel.Set(full)
}

// shortCatName 窄轨道上的分类简称:纯 ASCII 取前 3 个字符,否则取前 2 个汉字。
func shortCatName(name string) string {
	ascii := true
	for _, r := range name {
		if r > 127 {
			ascii = false
			break
		}
	}
	rs := []rune(strings.TrimSpace(name))
	n := 2
	if ascii {
		n = 3
	}
	if len(rs) > n {
		rs = rs[:n]
	}
	return string(rs)
}

var _ = data.Symbol{}

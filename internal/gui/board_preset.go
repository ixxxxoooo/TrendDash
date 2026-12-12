package gui

import (
	"slices"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

var (
	boardAIdxByID    map[string]data.BoardPreset
	boardGlobalByID  map[string]data.BoardPreset
	boardCommodity   []data.BoardPreset
	globalGroupOrder = []string{"港股", "美股", "日韩", "欧洲", "其他亚太"}
)

func init() {
	boardAIdxByID = map[string]data.BoardPreset{}
	for _, p := range data.BoardAIndexPresets() {
		boardAIdxByID[p.ID] = p
	}
	boardGlobalByID = map[string]data.BoardPreset{}
	for _, p := range data.BoardGlobalPresets() {
		boardGlobalByID[p.ID] = p
	}
	boardCommodity = data.BoardCommodityPresets()
}

// boardQuoteSymbols 看板需要的全部行情代码(指数 / 海外 / 商品)。
func (m *Model) boardQuoteSymbols() []data.Symbol {
	p := m.Prefs.Get() // 可能在刷新协程里调用,不能读界面信号
	seen := map[string]bool{}
	var out []data.Symbol
	add := func(full string) {
		if seen[full] {
			return
		}
		if sym, ok := data.ParseSymbol(full); ok {
			seen[full] = true
			out = append(out, sym)
		}
	}
	if boardModOn(p.BoardMods, "aidx") {
		for _, id := range p.BoardAIdx {
			add(id)
		}
	}
	if boardModOn(p.BoardMods, "global") {
		for _, id := range p.BoardGlobal {
			add(id)
		}
	}
	if boardModOn(p.BoardMods, "commodity") {
		for _, pr := range boardCommodity {
			add(pr.ID)
		}
	}
	return out
}

func boardPresetName(full string) string {
	if p, ok := boardAIdxByID[full]; ok {
		return p.Name
	}
	if p, ok := boardGlobalByID[full]; ok {
		return p.Name
	}
	for _, p := range boardCommodity {
		if p.ID == full {
			return p.Name
		}
	}
	return full
}

// toggleBoardMod 切换看板模块 id 的显示(返回新列表,供设置页使用)。
func toggleBoardMod(mods []string, id string) []string {
	return toggleStringInPrefs(mods, id, 0)
}

func toggleStringInPrefs(list []string, id string, max int) []string {
	if i := slices.Index(list, id); i >= 0 {
		return slices.Delete(list, i, i+1)
	}
	out := append(slices.Clone(list), id)
	if max > 0 && len(out) > max {
		out = out[len(out)-max:]
	}
	return out
}

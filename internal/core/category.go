package core

import (
	"math"
	"slices"
	"sort"
	"strings"
)

// 主窗口「分类 → 标的」相关的纯逻辑:分类栏样式、汇总、智能分类、排序。
// 与界面无关,便于单元测试。

// CatStyle 分类栏的呈现方式。
type CatStyle string

const (
	CatFull  CatStyle = "full"  // 三栏:完整分类栏
	CatRail  CatStyle = "rail"  // 窄轨道
	CatChips CatStyle = "chips" // 顶部分类胶囊条
	CatTitle CatStyle = "title" // 仅标题下拉(只能作为「收起后」样式)
)

// CatSummary 分类汇总信息的显示方式。
type CatSummary string

const (
	CatSummaryFull CatSummary = "full" // 涨跌家数 + 平均涨幅(家数只在三栏样式显示)
	CatSummaryAvg  CatSummary = "avg"  // 仅平均涨幅
	CatSummaryNone CatSummary = "none" // 不显示
)

// SortMode 列表排序方式。
type SortMode string

const (
	SortCustom  SortMode = "custom"   // 自定义(可拖拽)
	SortPctDesc SortMode = "pct_desc" // 涨幅 高→低
	SortPctAsc  SortMode = "pct_asc"  // 涨幅 低→高
	SortName    SortMode = "name"
	SortCode    SortMode = "code"
)

// AllSortModes 排序菜单的展示顺序。
var AllSortModes = []SortMode{SortCustom, SortPctDesc, SortPctAsc, SortName, SortCode}

// Title 排序方式的中文名。
func (m SortMode) Title() string {
	switch m {
	case SortPctDesc:
		return "涨幅 高→低"
	case SortPctAsc:
		return "涨幅 低→高"
	case SortName:
		return "名称"
	case SortCode:
		return "代码"
	}
	return "自定义顺序"
}

// 特殊分类 ID。
const (
	CatAll         = "all"
	CatSmartPinned = "smart:pinned"
	CatSmartUp     = "smart:up"
	CatSmartDown   = "smart:down"
	CatSmartRecent = "smart:recent"
	// RecentMax 「最近查看」与榜单的长度上限。
	RecentMax = 10
	TopN      = 10
)

// SmartCategory 一个智能分类的定义。
type SmartCategory struct {
	ID, Name, Icon string
}

// SmartCategories 智能分类(按展示顺序)。
var SmartCategories = []SmartCategory{
	{CatSmartPinned, "已固定", "pin"},
	{CatSmartUp, "涨幅榜", "bolt"},
	{CatSmartDown, "跌幅榜", "bolt"},
	{CatSmartRecent, "最近查看", "clock"},
}

// IsSmartCategory id 是否为智能分类。
func IsSmartCategory(id string) bool { return strings.HasPrefix(id, "smart:") }

// KIndicator K 线副图指标。
type KIndicator string

const (
	KIndVolume KIndicator = "vol"
	KIndMACD   KIndicator = "macd"
	KIndKDJ    KIndicator = "kdj"
	KIndRSI    KIndicator = "rsi"
	KIndBOLL   KIndicator = "boll"
)

// KAdjust 复权方式。
type KAdjust string

const (
	KAdjNone KAdjust = "none"
	KAdjQFQ  KAdjust = "qfq" // 前复权
)

// normalizeCategoryPrefs 校验归一分类栏 / 图表偏好,非法值回落默认。
func normalizeCategoryPrefs(d *PrefsData) {
	switch d.CatStyle {
	case CatFull, CatRail, CatChips:
	default:
		d.CatStyle = CatFull
	}
	switch d.CatCollapsedStyle {
	case CatRail, CatChips, CatTitle:
	default:
		d.CatCollapsedStyle = CatRail
	}
	switch d.CatSummary {
	case CatSummaryFull, CatSummaryAvg, CatSummaryNone:
	default:
		d.CatSummary = CatSummaryFull
	}
	if !slices.Contains(AllSortModes, d.SortBy) {
		d.SortBy = SortCustom
	}
	switch d.KInd {
	case KIndVolume, KIndMACD, KIndKDJ, KIndRSI, KIndBOLL:
	default:
		d.KInd = KIndVolume
	}
	if d.KAdj != KAdjNone && d.KAdj != KAdjQFQ {
		d.KAdj = KAdjNone
	}
	d.Recent = dedupeStrings(d.Recent)
	if len(d.Recent) > RecentMax {
		d.Recent = d.Recent[:RecentMax]
	}
}

// EffectiveCatStyle 当前生效的分类栏样式:收起时用「收起后样式」。
func (d PrefsData) EffectiveCatStyle() CatStyle {
	if d.CatCollapsed {
		return d.CatCollapsedStyle
	}
	return d.CatStyle
}

// CatStat 一个分类的汇总:标的数、涨跌平家数、平均涨幅(%)。
type CatStat struct {
	N, Up, Down, Flat int
	Avg               float64
}

// flatEps 涨跌幅绝对值小于它视为平盘(%)。
const flatEps = 0.005

// ComputeCatStat 按各标的涨跌幅(%)汇总;pcts 只含有行情的标的,N 以 total 为准。
func ComputeCatStat(total int, pcts []float64) CatStat {
	st := CatStat{N: total}
	if len(pcts) == 0 {
		return st
	}
	var sum float64
	for _, p := range pcts {
		if math.IsNaN(p) || math.IsInf(p, 0) {
			continue
		}
		sum += p
		switch {
		case p > flatEps:
			st.Up++
		case p < -flatEps:
			st.Down++
		default:
			st.Flat++
		}
	}
	if n := st.Up + st.Down + st.Flat; n > 0 {
		st.Avg = sum / float64(n)
	}
	return st
}

// SortItems 按排序方式返回新切片;custom 保持原顺序。pct 返回涨跌幅(%)与是否有行情,
// 无行情的标的排在末尾。
func SortItems(items []WatchItem, mode SortMode, pct func(WatchItem) (float64, bool)) []WatchItem {
	out := slices.Clone(items)
	switch mode {
	case SortPctDesc, SortPctAsc:
		sort.SliceStable(out, func(i, j int) bool {
			pi, oki := pct(out[i])
			pj, okj := pct(out[j])
			if oki != okj {
				return oki
			}
			if mode == SortPctDesc {
				return pi > pj
			}
			return pi < pj
		})
	case SortName:
		sort.SliceStable(out, func(i, j int) bool {
			return strings.ToLower(out[i].Pinyin+out[i].Name) < strings.ToLower(out[j].Pinyin+out[j].Name)
		})
	case SortCode:
		sort.SliceStable(out, func(i, j int) bool { return out[i].Symbol.DisplayCode() < out[j].Symbol.DisplayCode() })
	}
	return out
}

// SmartItems 计算智能分类的内容。all 是按分组顺序去重后的全部自选;
// pinned / recent 是标的完整代码列表;pct 同 SortItems。
func SmartItems(id string, all []WatchItem, pinned, recent []string, pct func(WatchItem) (float64, bool)) []WatchItem {
	byFull := make(map[string]WatchItem, len(all))
	for _, it := range all {
		byFull[it.Symbol.Full()] = it
	}
	pick := func(fulls []string) []WatchItem {
		var out []WatchItem
		for _, f := range fulls {
			if it, ok := byFull[f]; ok {
				out = append(out, it)
			}
		}
		return out
	}
	switch id {
	case CatSmartPinned:
		return pick(pinned)
	case CatSmartRecent:
		out := pick(recent)
		if len(out) > RecentMax {
			out = out[:RecentMax]
		}
		return out
	case CatSmartUp, CatSmartDown:
		var withQ []WatchItem
		for _, it := range all {
			if _, ok := pct(it); ok {
				withQ = append(withQ, it)
			}
		}
		mode := SortPctDesc
		if id == CatSmartDown {
			mode = SortPctAsc
		}
		out := SortItems(withQ, mode, pct)
		if len(out) > TopN {
			out = out[:TopN]
		}
		return out
	}
	return nil
}

// PushRecent 把 full 放到最近查看列表最前并去重截断。
func PushRecent(recent []string, full string) []string {
	if full == "" {
		return recent
	}
	out := make([]string, 0, len(recent)+1)
	out = append(out, full)
	for _, r := range recent {
		if r != full {
			out = append(out, r)
		}
	}
	if len(out) > RecentMax {
		out = out[:RecentMax]
	}
	return out
}

// UniqueItems 全部分组的标的按首次出现去重(同一标的可能在多个分组)。
func UniqueItems(groups []WatchGroup) []WatchItem {
	seen := map[string]bool{}
	var out []WatchItem
	for _, g := range groups {
		for _, it := range g.Items {
			if f := it.Symbol.Full(); !seen[f] {
				seen[f] = true
				out = append(out, it)
			}
		}
	}
	return out
}

package core

import (
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func mkItem(t *testing.T, full, name string) WatchItem {
	t.Helper()
	sym, ok := data.ParseSymbol(full)
	if !ok {
		t.Fatalf("非法代码 %s", full)
	}
	return WatchItem{ID: full, Symbol: sym, Name: name, Pinyin: PinyinInitials(name)}
}

func TestComputeCatStat(t *testing.T) {
	st := ComputeCatStat(5, []float64{1, 2, -3, 0, 0.001})
	if st.Up != 2 || st.Down != 1 || st.Flat != 2 || st.N != 5 {
		t.Fatalf("家数不对: %+v", st)
	}
	if want := (1 + 2 - 3 + 0 + 0.001) / 5; st.Avg < want-1e-9 || st.Avg > want+1e-9 {
		t.Fatalf("平均涨幅 %v want %v", st.Avg, want)
	}
	if empty := ComputeCatStat(3, nil); empty.Avg != 0 || empty.N != 3 {
		t.Fatalf("无行情应只保留总数: %+v", empty)
	}
}

func TestSortItems(t *testing.T) {
	a, b, c := mkItem(t, "sh600519", "贵州茅台"), mkItem(t, "sz000858", "五粮液"), mkItem(t, "sh600036", "招商银行")
	pcts := map[string]float64{a.ID: 1.5, b.ID: -2, c.ID: 0.3}
	pct := func(it WatchItem) (float64, bool) { v, ok := pcts[it.ID]; return v, ok }
	got := SortItems([]WatchItem{a, b, c}, SortPctDesc, pct)
	if got[0].ID != a.ID || got[1].ID != c.ID || got[2].ID != b.ID {
		t.Fatalf("涨幅降序不对: %v", []string{got[0].ID, got[1].ID, got[2].ID})
	}
	got = SortItems([]WatchItem{a, b, c}, SortPctAsc, pct)
	if got[0].ID != b.ID {
		t.Fatalf("涨幅升序第一应是跌最多的: %v", got[0].ID)
	}
	got = SortItems([]WatchItem{a, b, c}, SortCode, pct)
	if got[0].ID != c.ID { // 600036 < 600519 < 000858? 按字符串:000858 最小
		// DisplayCode 为 6 位数字,000858 排最前
		if got[0].ID != b.ID {
			t.Fatalf("按代码升序不对: %v", got[0].ID)
		}
	}
	orig := []WatchItem{a, b, c}
	if got := SortItems(orig, SortCustom, pct); got[0].ID != a.ID || got[2].ID != c.ID {
		t.Fatal("自定义顺序应保持原样")
	}
	// 无行情的排在末尾。
	delete(pcts, a.ID)
	if got := SortItems([]WatchItem{a, b, c}, SortPctDesc, pct); got[2].ID != a.ID {
		t.Fatalf("无行情应排末尾: %v", got[2].ID)
	}
}

func TestSmartItems(t *testing.T) {
	var all []WatchItem
	pcts := map[string]float64{}
	for i := 0; i < 14; i++ {
		it := mkItem(t, "sh6000"+string(rune('0'+i/10))+string(rune('0'+i%10)), "标的")
		all = append(all, it)
		pcts[it.ID] = float64(i) - 6
	}
	pct := func(it WatchItem) (float64, bool) { v, ok := pcts[it.ID]; return v, ok }
	up := SmartItems(CatSmartUp, all, nil, nil, pct)
	if len(up) != TopN || up[0].ID != all[13].ID {
		t.Fatalf("涨幅榜应取前 %d 且最高在前: len=%d", TopN, len(up))
	}
	down := SmartItems(CatSmartDown, all, nil, nil, pct)
	if len(down) != TopN || down[0].ID != all[0].ID {
		t.Fatal("跌幅榜最低在前")
	}
	pin := SmartItems(CatSmartPinned, all, []string{all[2].Symbol.Full(), "sh999999"}, nil, pct)
	if len(pin) != 1 || pin[0].ID != all[2].ID {
		t.Fatalf("已固定应只含存在于自选的: %v", pin)
	}
	rec := SmartItems(CatSmartRecent, all, nil, []string{all[5].Symbol.Full(), all[1].Symbol.Full()}, pct)
	if len(rec) != 2 || rec[0].ID != all[5].ID {
		t.Fatal("最近查看保持传入顺序")
	}
	stock := mkItem(t, "sh600519", "茅台")
	etf := mkItem(t, "sh510300", "300ETF")
	idx := mkItem(t, "sh000001", "上证")
	mix := []WatchItem{stock, etf, idx}
	if got := SmartItems(CatSmartStock, mix, nil, nil, pct); len(got) != 1 || got[0].ID != stock.ID {
		t.Fatalf("个股智能分类: %v", got)
	}
	if got := SmartItems(CatSmartETF, mix, nil, nil, pct); len(got) != 1 || got[0].ID != etf.ID {
		t.Fatalf("ETF 智能分类: %v", got)
	}
	if got := SmartItems(CatSmartIndex, mix, nil, nil, pct); len(got) != 1 || got[0].ID != idx.ID {
		t.Fatalf("指数智能分类: %v", got)
	}
}

func TestPushRecent(t *testing.T) {
	var r []string
	for _, s := range []string{"a", "b", "c", "a"} {
		r = PushRecent(r, s)
	}
	if len(r) != 3 || r[0] != "a" || r[1] != "c" {
		t.Fatalf("去重并置顶: %v", r)
	}
	for i := 0; i < 20; i++ {
		r = PushRecent(r, string(rune('A'+i)))
	}
	if len(r) != RecentMax {
		t.Fatalf("应截断到 %d: %d", RecentMax, len(r))
	}
}

func TestEffectiveCatStyle(t *testing.T) {
	d := defaultPrefsData()
	if d.EffectiveCatStyle() != CatFull {
		t.Fatal("默认三栏")
	}
	d.CatCollapsed = true
	if d.EffectiveCatStyle() != CatRail {
		t.Fatal("收起后默认窄轨道")
	}
	d.CatCollapsedStyle = CatTitle
	if d.EffectiveCatStyle() != CatTitle {
		t.Fatal("收起后可为仅标题下拉")
	}
	d.CatStyle, d.CatSummary, d.SortBy = "bad", "bad", "bad"
	normalizeCategoryPrefs(&d)
	if d.CatStyle != CatFull || d.CatSummary != CatSummaryFull || d.SortBy != SortCustom {
		t.Fatal("非法值应回落默认")
	}
}

// 旧版(schema 2)偏好升级到 3:新开关取默认值,而不是 false;且不重置菜单栏标识。
func TestPrefsSchema3Migration(t *testing.T) {
	old := PrefsData{Schema: 2, RefreshInterval: 5, MenuBarLabel: LabelName, TrayContent: TrayContentSymbol, TrayMetric: TrayMetricPricePct, TrayArrow: true, FloatingStyle: StyleList, FloatingOpacity: .85}
	normalizePrefs(&old)
	if old.Schema != 5 || !old.SmartCats || !old.AlertsOn || !old.SessionMark || old.CatStyle != CatFull {
		t.Fatalf("schema 3 默认值未写入: %+v", old)
	}
	if old.MenuBarLabel != LabelName || !old.TrayArrow {
		t.Fatal("从 schema 2 升级不应重置菜单栏设置")
	}
	again := old
	again.SmartCats = false
	normalizePrefs(&again)
	if again.SmartCats {
		t.Fatal("schema 3 的用户选择不应被再次覆盖")
	}
}

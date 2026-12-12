package gui

import (
	"context"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/tags"
)

// listTagStore 列表行技术标签的懒加载缓存(串行拉取日 K,避免同时打满自选)。
type listTagStore struct {
	mu      sync.Mutex
	tags    map[string][]tags.Tag
	queued  map[string]bool
	order   []string
	working bool
	ver     int
	signal  *ui.Signal[int]
}

func newListTagStore() *listTagStore {
	return &listTagStore{
		tags:   map[string][]tags.Tag{},
		queued: map[string]bool{},
		signal: ui.NewSignal(0),
	}
}

func (st *listTagStore) snapshot(full string) []tags.Tag {
	st.mu.Lock()
	defer st.mu.Unlock()
	return append([]tags.Tag(nil), st.tags[full]...)
}

func (st *listTagStore) bump() {
	st.ver++
	st.signal.Set(st.ver)
}

// Ensure 为可见行排队计算标签;已在缓存或队列中则跳过。
func (st *listTagStore) Ensure(m *Model, sym data.Symbol) {
	if !tagEligible(sym) {
		return
	}
	full := sym.Full()
	st.mu.Lock()
	if _, ok := st.tags[full]; ok || st.queued[full] {
		st.mu.Unlock()
		return
	}
	st.queued[full] = true
	st.order = append(st.order, full)
	st.mu.Unlock()
	st.pump(m)
}

func (st *listTagStore) pump(m *Model) {
	st.mu.Lock()
	if st.working {
		st.mu.Unlock()
		return
	}
	st.working = true
	st.mu.Unlock()
	go st.run(m)
}

func (st *listTagStore) run(m *Model) {
	for {
		var full string
		st.mu.Lock()
		if len(st.order) == 0 {
			st.working = false
			st.mu.Unlock()
			return
		}
		full = st.order[0]
		st.order = st.order[1:]
		st.mu.Unlock()

		computed := m.computeStockTags(full)
		st.mu.Lock()
		delete(st.queued, full)
		st.tags[full] = computed
		st.mu.Unlock()
		m.post(func() { st.bump() })
	}
}

func tagEligible(sym data.Symbol) bool {
	switch sym.Kind() {
	case data.KindMain, data.KindGem, data.KindStar, data.KindBeijing, data.KindETF:
		return true
	default:
		return false
	}
}

// stockTags 详情 / 列表共用的标签快照(另一位 agent 可在 detail_tags 复用)。
func (m *Model) stockTags(sym data.Symbol) []tags.Tag {
	if m.tagList == nil {
		return nil
	}
	return m.tagList.snapshot(sym.Full())
}

func (m *Model) computeStockTags(full string) []tags.Tag {
	sym, ok := data.ParseSymbol(full)
	if !ok || !tagEligible(sym) {
		return nil
	}
	var bars []data.KLineBar
	if m.svc != nil && m.svc.History != nil {
		if ser, ok := m.svc.History.Local(sym, data.PeriodDay, data.AdjustQFQ); ok && len(ser.Bars) > 0 {
			bars = ser.Bars
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			if ser, err := m.svc.History.Series(ctx, sym, data.PeriodDay, data.AdjustQFQ); err == nil {
				bars = ser.Bars
			}
		}
	}
	p := m.Prefs.Get()
	off := map[string]bool{}
	for _, id := range p.TagsOff {
		off[id] = true
	}
	opts := tags.Options{
		Enabled: func(id string) bool { return p.TagsOn && !off[id] },
		Max:     6,
	}
	vm := m.readQuote(sym)
	if vm.OK {
		ch := vm.Q.ChangePercent()
		if ch >= 9.85 {
			opts.LimitUp = true
		}
		if ch <= -9.85 {
			opts.LimitDown = true
		}
	}
	return tags.Compute(bars, opts)
}

func (m *Model) matchFilter(key string, it core.WatchItem) bool {
	k := strings.TrimSpace(key)
	if k == "" {
		return true
	}
	if strings.HasPrefix(k, "#") {
		if m.tagList == nil {
			return false
		}
		m.tagList.Ensure(m, it.Symbol)
		return tags.Match(m.stockTags(it.Symbol), k)
	}
	return m.matchKey(k, it)
}

func (m *Model) prefetchListTags(es []listEntry) {
	if m.tagList == nil || !m.PrefsSig.Peek().TagsOn || !m.PrefsSig.Peek().TagsInList {
		return
	}
	n := 30
	for _, e := range es {
		if e.Header {
			continue
		}
		if it, _, _, ok := m.itemByID(e.ItemID); ok {
			m.tagList.Ensure(m, it.Symbol)
		}
		n--
		if n <= 0 {
			break
		}
	}
}

// listRowTag 名称行后内联展示最重要的一条标签。
func (m *Model) listRowTag(sym data.Symbol) {
	if !m.PrefsSig.Peek().TagsOn || !m.PrefsSig.Peek().TagsInList || !tagEligible(sym) {
		return
	}
	if m.tagList == nil {
		return
	}
	m.tagList.Ensure(m, sym)
	ui.DynamicOn(m.tagList.signal.Get, func(_ int) {
		lbl := primaryListTagLabel(m.stockTags(sym))
		if lbl == "" {
			return
		}
		tone := primaryListTagTone(m.stockTags(sym))
		colFn := m.tagToneColor(tone)
		ui.Text(lbl).Style(
			s.FontSize(10), s.PaddingX(5), s.PaddingY(1), s.Radius(4), s.NoShrink(true), s.SingleLine(true),
			s.MaxWidth(72), s.TextColor(colFn), s.Background(func() s.Color { return colFn().Alpha(.12) }),
		)
	})
}

func (m *Model) tagToneColor(t tags.Tone) func() s.Color {
	switch t {
	case tags.ToneUp:
		return func() s.Color { return m.UpColor.Get() }
	case tags.ToneDown:
		return func() s.Color { return m.DownColor.Get() }
	case tags.ToneWarn:
		return func() s.Color { return colWarn }
	default:
		return func() s.Color { return colT2 }
	}
}

func primaryListTagLabel(ts []tags.Tag) string {
	for _, t := range ts {
		if t.ID == "trend" || t.ID == "trend_up" || t.ID == "trend_down" {
			continue
		}
		name := t.Name
		if i := strings.Index(name, "("); i > 0 {
			name = strings.TrimSpace(name[:i])
		}
		return name
	}
	return ""
}

func primaryListTagTone(ts []tags.Tag) tags.Tone {
	for _, t := range ts {
		if t.ID == "trend" || t.ID == "trend_up" || t.ID == "trend_down" {
			continue
		}
		return t.Tone
	}
	return tags.ToneFlat
}

func tagFilterHint(key string) string {
	k := strings.TrimSpace(key)
	if !strings.HasPrefix(k, "#") {
		return ""
	}
	names := make([]string, 0, 4)
	for _, r := range tags.AllRules {
		if len(names) >= 4 {
			break
		}
		names = append(names, "#"+r.ID)
	}
	return "标签过滤:输入名称或规则 id,例如 " + strings.Join(names, " ")
}

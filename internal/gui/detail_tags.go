package gui

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/tags"
)

type stockTagHolder struct {
	memo *ui.Memo[[]tags.Tag]
	stop func()
}

// DetailTagMemo 详情页技术标签(带 Memo 与异步刷新);离开详情页时 stopStockTags。
func (m *Model) DetailTagMemo(sym data.Symbol) *ui.Memo[[]tags.Tag] {
	return m.detailTagMemo(sym)
}

func (m *Model) detailTagMemo(sym data.Symbol) *ui.Memo[[]tags.Tag] {
	full := sym.Full()
	m.tagMu.Lock()
	defer m.tagMu.Unlock()
	if m.tagCache == nil {
		m.tagCache = map[string]*stockTagHolder{}
	}
	if h, ok := m.tagCache[full]; ok {
		return h.memo
	}
	sig := ui.NewSignalFunc([]tags.Tag(nil), tagsEqual)
	memo := ui.NewMemoFunc(func() []tags.Tag { return sig.Get() }, tagsEqual)
	ctx, cancel := context.WithCancel(context.Background())
	q := m.Quote(full)
	stop := func() {
		cancel()
		m.tagMu.Lock()
		delete(m.tagCache, full)
		m.tagMu.Unlock()
	}
	m.tagCache[full] = &stockTagHolder{memo: memo, stop: stop}
	go m.runStockTags(ctx, sym, q, sig)
	return memo
}

func (m *Model) stopStockTags(sym data.Symbol) {
	full := sym.Full()
	m.tagMu.Lock()
	h, ok := m.tagCache[full]
	m.tagMu.Unlock()
	if ok && h.stop != nil {
		h.stop()
	}
}

func tagsEqual(a, b []tags.Tag) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Name != b[i].Name {
			return false
		}
	}
	return true
}

func (m *Model) runStockTags(ctx context.Context, sym data.Symbol, q *ui.Signal[QuoteVM], out *ui.Signal[[]tags.Tag]) {
	if !tagEligible(sym) {
		return
	}
	var lhb bool
	refreshLHB := func() {
		if m.svc == nil || m.svc.LHB == nil {
			return
		}
		go func() {
			ok, _ := m.svc.LHB.Has(ctx, sym.Full(), "")
			m.post(func() { lhb = ok })
		}()
	}
	refreshLHB()
	tick := func() {
		series, err := m.Store.KLine(data.WithKLineAdjust(ctx, data.AdjustQFQ), sym, data.PeriodDay)
		if err != nil || len(series.Bars) == 0 {
			return
		}
		vm := q.Peek()
		opts := m.tagOptions(sym, vm, lhb)
		computed := tags.Compute(series.Bars, opts)
		m.post(func() { out.Set(computed) })
	}
	tick()
	for {
		interval := 5 * time.Minute
		if m.visible.Load() > 0 && m.Clock.SessionAt(m.now()).Live() {
			interval = 60 * time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
			refreshLHB()
			tick()
		}
	}
}

func (m *Model) tagOptions(sym data.Symbol, vm QuoteVM, onLHB bool) tags.Options {
	off := map[string]bool{}
	for _, id := range m.PrefsSig.Peek().TagsOff {
		off[id] = true
	}
	up, down := false, false
	if vm.OK {
		up, down = quoteLimitFlags(sym, vm.Q)
	}
	return tags.Options{
		OnLHB:     onLHB,
		LimitUp:   up,
		LimitDown: down,
		ST:        strings.Contains(strings.ToUpper(vm.Q.Name), "ST"),
		Enabled:   func(id string) bool { return !off[id] },
		Max:       0,
	}
}

func quoteLimitFlags(sym data.Symbol, q data.Quote) (up, down bool) {
	if q.PrevClose <= 0 || q.Price <= 0 {
		return false, false
	}
	r := tagLimitRatio(sym, q.Name)
	limitUp, limitDown := tagLimitPrices(q.PrevClose, r)
	pct := q.ChangePercent()
	if nearTagPrice(q.Price, limitUp) && pct >= r*100-0.15 {
		up = true
	}
	if nearTagPrice(q.Price, limitDown) && pct <= -r*100+0.15 {
		down = true
	}
	return up, down
}

func tagLimitRatio(sym data.Symbol, name string) float64 {
	up := strings.ToUpper(name)
	if strings.Contains(up, "ST") {
		return 0.05
	}
	switch sym.Kind() {
	case data.KindGem, data.KindStar:
		return 0.20
	case data.KindBeijing:
		return 0.30
	default:
		return 0.10
	}
}

func tagLimitPrices(prev, ratio float64) (up, down float64) {
	up = math.Round(prev*(1+ratio)*100) / 100
	down = math.Round(prev*(1-ratio)*100) / 100
	return up, down
}

func nearTagPrice(a, b float64) bool {
	if a <= 0 || b <= 0 {
		return false
	}
	return math.Abs(a-b) <= 0.01
}

// TagPill 技术标签圆角 pill,供详情与列表行复用;first 为首个标签时 tooltip 底部带规则提示。
func (m *Model) TagPill(t tags.Tag, first bool) {
	m.tagPill(t, first)
}

func (m *Model) tagPill(t tags.Tag, first bool) {
	bg, fg := m.tagColors(t.Tone)
	el := ui.Text(t.Name).Style(
		s.FontSize(10.5), s.PaddingX(7), s.PaddingY(2), s.Radius(6),
		s.NoWrap(true), s.NoShrink(true), s.Background(bg), s.TextColor(fg), s.LineHeight(1.3),
	)
	ui.TooltipBase(el, t.Name, func(tip ui.Element) { tagHintBody(tip, t, first) })
}

func (m *Model) tagColors(tone tags.Tone) (bg, fg s.Color) {
	switch tone {
	case tags.ToneUp:
		return m.UpColor.Get().Alpha(.16), m.UpColor.Get()
	case tags.ToneDown:
		return m.DownColor.Get().Alpha(.16), m.DownColor.Get()
	case tags.ToneWarn:
		return colWarn.Alpha(.18), colWarn
	default:
		return colChip, colT2
	}
}

// detailInlineTags 名称行后面的内联标签(TagShow +「+N」)。
func (m *Model) detailInlineTags(sym data.Symbol) {
	ui.Show(func() bool {
		if !m.PrefsSig.Get().TagsOn {
			return false
		}
		return tagEligible(sym)
	}, func() {
		mem := m.detailTagMemo(sym)
		ui.Row().Style(s.Gap(4), s.Align(s.Baseline), s.MinWidth(0), s.NoShrink(true)).Children(func() {
			ui.Dynamic(func() {
				all := mem.Get()
				if len(all) == 0 {
					return
				}
				max := m.PrefsSig.Get().TagShow
				if max < 1 {
					max = 2
				}
				show := all
				if len(show) > max {
					show = show[:max]
				}
				for i, tg := range show {
					m.tagPill(tg, i == 0)
				}
				if extra := len(all) - len(show); extra > 0 {
					more := ui.Text("+"+itoa(extra)).Style(
						s.FontSize(10.5), s.PaddingX(6), s.PaddingY(2), s.Radius(6),
						s.Background(colChip), s.TextColor(colT2), s.NoWrap(true), s.NoShrink(true),
					)
					ui.TooltipBase(more, "更多标签", func(tip ui.Element) {
						tip.Style(s.MaxWidth(280), s.Padding(10), s.Gap(6), s.Radius(10),
							s.Background(colCard), s.BorderWidth(.5), s.BorderColor(colSep))
						ui.Row().Style(s.Gap(4), s.Wrap(true)).Children(func() {
							for _, tg := range all {
								m.tagPill(tg, false)
							}
						})
						ui.Text("技术指标判定 · 悬停看规则").Style(s.FontSize(10), s.TextColor(colT3), s.MarginTop(4))
					})
				}
			})
		})
	})
}

func itoa(n int) string { return strconv.Itoa(n) }

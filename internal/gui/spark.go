package gui

import (
	"context"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// sparkVM 是迷你走势线的数据:分时序列 + 加载状态。
type sparkVM struct {
	Series *data.MinuteSeries
	Failed bool
}

func sparkVMEqual(a, b sparkVM) bool {
	if a.Failed != b.Failed {
		return false
	}
	if a.Series == nil || b.Series == nil {
		return a.Series == b.Series
	}
	x, y := a.Series, b.Series
	if len(x.Bars) != len(y.Bars) || x.PrevClose != y.PrevClose {
		return false
	}
	if len(x.Bars) == 0 {
		return true
	}
	lx, ly := x.Bars[len(x.Bars)-1], y.Bars[len(y.Bars)-1]
	return lx.Index == ly.Index && lx.Price == ly.Price
}

type sparkEntry struct {
	sig      *ui.Signal[sparkVM]
	loading  bool
	lastLoad time.Time
}

// sparkStore 缓存各标的的迷你分时,按需加载(展开行 / 悬浮窗行 / 卡片)。
type sparkStore struct {
	mu sync.Mutex
	m  map[string]*sparkEntry
}

// Spark 返回某标的迷你分时的信号;不触发加载。
func (m *Model) Spark(full string) *ui.Signal[sparkVM] {
	m.sparks.mu.Lock()
	defer m.sparks.mu.Unlock()
	return m.sparkEntryLocked(full).sig
}

func (m *Model) sparkEntryLocked(full string) *sparkEntry {
	if m.sparks.m == nil {
		m.sparks.m = map[string]*sparkEntry{}
	}
	e := m.sparks.m[full]
	if e == nil {
		e = &sparkEntry{sig: ui.NewSignalFunc(sparkVM{}, sparkVMEqual)}
		m.sparks.m[full] = e
	}
	return e
}

// LoadSpark 触发某标的迷你分时的加载(并发去重;近 6 秒内加载过则跳过)。
func (m *Model) LoadSpark(full string) {
	sym, ok := data.ParseSymbol(full)
	if !ok {
		return
	}
	m.sparks.mu.Lock()
	e := m.sparkEntryLocked(full)
	if e.loading || time.Since(e.lastLoad) < 6*time.Second {
		m.sparks.mu.Unlock()
		return
	}
	e.loading = true
	m.sparks.mu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		series, got := m.Store.Minute(ctx, sym, 0)
		m.post(func() {
			m.sparks.mu.Lock()
			e.loading = false
			e.lastLoad = time.Now()
			m.sparks.mu.Unlock()
			if got {
				e.sig.Set(sparkVM{Series: &series})
			} else if e.sig.Peek().Series == nil {
				e.sig.Set(sparkVM{Failed: true})
			}
		})
	}()
}

// sparkline 构造迷你走势线元素;宽度由样式决定,高度固定。
func (m *Model) sparkline(full string, height float32, lineWidth float32, baseline, fill bool, st ...s.Attr) ui.Element {
	sig := m.Spark(full)
	var box ui.Element
	el := ui.Box().Ref(&box).Style(s.Of(s.Height(height), s.Of(st...))).Draw(func(p *ui.Painter, r ui.Rect) {
		drawSparkline(p, r, sig.Peek().Series, m.newPalette(p), lineWidth, baseline, fill)
	})
	ui.Effect(func() {
		sig.Get()
		m.UpColor.Get()
		m.DownColor.Get()
		box.Repaint()
	})
	return el
}

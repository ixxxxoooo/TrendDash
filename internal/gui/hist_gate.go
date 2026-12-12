package gui

import (
	"context"
	"errors"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/history"
)

// histArchiveGate 按偏好 HistAuto 决定是否触发 history 的自动全量同步。
type histArchiveGate struct {
	svc  *history.Service
	auto func() bool
}

func (g *histArchiveGate) Series(ctx context.Context, sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust) (data.KLineSeries, error) {
	if ser, ok := g.svc.Local(sym, period, adj); ok && len(ser.Bars) > 0 {
		// 本地已有则照常走增量逻辑
		return g.svc.Series(ctx, sym, period, adj)
	}
	if g.auto != nil && !g.auto() {
		return data.KLineSeries{}, errors.New("history: 未开启自动补全")
	}
	return g.svc.Series(ctx, sym, period, adj)
}

// Local 只读本地已存的 K 线(不发请求)。
func (g *histArchiveGate) Local(sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust) (data.KLineSeries, bool) {
	return g.svc.Local(sym, period, adj)
}

func (g *histArchiveGate) Merge(sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust, fresh data.KLineSeries) (data.KLineSeries, error) {
	return g.svc.Merge(sym, period, adj, fresh)
}

var _ core.KLineArchive = (*histArchiveGate)(nil)

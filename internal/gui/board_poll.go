package gui

import (
	"context"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/history"
	"github.com/ixxxxoooo/TrendDash/internal/market"
)

type boardState struct {
	editOpen    *ui.Signal[bool]
	sectorTab   *ui.Signal[string] // ind | con
	flowTab     *ui.Signal[string] // in | out
	stockTab    *ui.Signal[string]
	globalTab   *ui.Signal[string]
	rankHideETF *ui.Signal[bool]
	snap        *ui.Signal[market.Snapshot] // 用 NewSignalFunc+anyChanged 承载
	busy        *ui.Signal[bool]
	updatedAt   *ui.Signal[time.Time]
	retry       *ui.Signal[int]
}

func newBoardState() *boardState {
	st := &boardState{
		editOpen:    ui.NewSignal(false),
		sectorTab:   ui.NewSignal("ind"),
		flowTab:     ui.NewSignal("in"),
		stockTab:    ui.NewSignal("in"),
		globalTab:   ui.NewSignal("all"),
		rankHideETF: ui.NewSignal(true),
		snap:        ui.NewSignalFunc(market.Snapshot{}, anyChanged[market.Snapshot]),
		busy:        ui.NewSignal(false),
		updatedAt:   ui.NewSignal(time.Time{}),
		retry:       ui.NewSignal(0),
	}
	return st
}

func (m *Model) boardPollInterval() time.Duration {
	now := m.now()
	trading := m.Clock.Phase(now) == core.PhaseTrading
	sec := m.PrefsSig.Peek().BoardRefresh
	if sec <= 0 {
		sec = 60
	}
	if !trading {
		return 5 * time.Minute
	}
	return time.Duration(sec) * time.Second
}

func (m *Model) boardAShareSession() string {
	switch m.Clock.Phase(m.now()) {
	case core.PhaseTrading:
		return "交易中"
	case core.PhaseLunch:
		return "午间休市"
	default:
		return "已收盘"
	}
}

func (m *Model) boardStartPoll(c *ui.Context, st *boardState) {
	var cancelTimer func()
	var schedule func()
	fetch := func() {
		gen := st.retry.Peek()
		st.busy.Set(true)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			snap := m.boardFetchSnapshot(ctx)
			m.post(func() {
				if gen != st.retry.Peek() {
					return
				}
				st.snap.Set(snap)
				st.updatedAt.Set(m.now())
				st.busy.Set(false)
			})
		}()
	}
	schedule = func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
		cancelTimer = c.After(m.boardPollInterval(), func() {
			if m.View.Peek() != ViewBoard {
				return
			}
			fetch()
			schedule()
		})
	}
	ui.Effect(func() {
		m.View.Get()
		m.PrefsSig.Get()
		st.retry.Get()
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
		if m.View.Peek() != ViewBoard {
			return
		}
		m.Sched.RefreshOnDemand()
		m.Sched.Reschedule()
		fetch()
		schedule()
	})
}

func (m *Model) boardFetchSnapshot(ctx context.Context) market.Snapshot {
	if m.svc == nil || m.svc.Market == nil {
		return market.Snapshot{}
	}
	now := m.now()
	trading := m.Clock.Phase(now) == core.PhaseTrading
	p := m.PrefsSig.Peek()
	opt := market.SnapshotOpts{
		Trading:        trading,
		SectorTop:      6,
		StockRankTop:   6,
		IncludeBreadth: boardModOn(p.BoardMods, "sentiment"),
		IncludeFlows:   boardModOn(p.BoardMods, "flow"),
	}
	snap := m.svc.Market.Snapshot(ctx, opt)
	if boardModOn(p.BoardMods, "sentiment") && m.svc.Market != nil {
		todayYi := sumBoardAmount(snap.Breadth.Value)
		today := chinatime.In(now).Format("2006-01-02")
		m.idxDailyOnce.Do(func() { m.idxDaily = newIndexDailyReader(m) })
		m.idxDaily.prefetch(ctx, []string{"sh000001", "sz399001", "bj899050"})
		var reader market.DailyBarsReader = m.idxDaily
		ti := m.svc.Market.TurnoverInsight(reader, market.TurnoverParams{
			TodayYi: todayYi, Intraday: trading, TodayDate: today, IncludeBJ: true,
		})
		snap.Turnover = market.ModuleResult[market.TurnoverInsight]{Value: ti, UpdatedAt: now}
	}
	if boardModOn(p.BoardMods, "rank") {
		sin, e1 := m.svc.Market.StockFlowRank(ctx, market.FlowIn, 6)
		snap.StockIn = market.ModuleResult[market.StockFlowRank]{Value: sin, Err: e1, UpdatedAt: sin.UpdatedAt}
		sout, e2 := m.svc.Market.StockFlowRank(ctx, market.FlowOut, 6)
		snap.StockOut = market.ModuleResult[market.StockFlowRank]{Value: sout, Err: e2, UpdatedAt: sout.UpdatedAt}
	}
	return snap
}

type historyDaily struct{ h *history.Service }

func (h historyDaily) DailyBars(sym data.Symbol) ([]data.KLineBar, bool) {
	if h.h == nil {
		return nil, false
	}
	ser, ok := h.h.Local(sym, data.PeriodDay, data.AdjustNone)
	if !ok || len(ser.Bars) == 0 {
		return nil, false
	}
	return ser.Bars, true
}

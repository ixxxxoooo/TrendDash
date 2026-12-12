package gui

import (
	"context"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/intraday"
)

type fiveDayState struct {
	FD      intraday.FiveDay
	Loading bool
	Failed  bool
}

func (m *Model) watchFiveDay(sym data.Symbol, minuteSt *ui.Signal[core.MinuteState], on func(fiveDayState)) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	var gen uint64
	run := func() {
		g := gen + 1
		gen = g
		on(fiveDayState{Loading: true})
		go func() {
			fd, err := m.FiveDay(ctx, sym)
			if g != gen {
				return
			}
			if err != nil {
				m.post(func() { on(fiveDayState{Failed: true}) })
				return
			}
			if st := minuteSt.Peek(); st.Series != nil && len(st.Series.Bars) > 0 {
				fd = fd.Merge(*st.Series)
			}
			m.post(func() { on(fiveDayState{FD: fd}) })
		}()
	}
	run()
	tick := time.NewTicker(30 * time.Second)
	go func() {
		for {
			select {
			case <-ctx.Done():
				tick.Stop()
				return
			case <-tick.C:
				run()
			}
		}
	}()
	return cancel
}

func (m *Model) wrapAuctionMinute(sym data.Symbol, base *minuteChart, vm QuoteVM) chartContent {
	date := chinatime.StripDash(chinatime.DayString(m.now()))
	var auc *intraday.Auction
	if vm.OK && vm.Q.Open > 0 && vm.Q.PrevClose > 0 {
		auc = &intraday.Auction{
			Date: date, Open: vm.Q.Open, Volume: vm.Q.Volume,
			GapPct: (vm.Q.Open/vm.Q.PrevClose - 1) * 100,
		}
		if vm.Q.Amount > 0 {
			auc.Amount = vm.Q.Amount
		}
	}
	if auc == nil && len(base.series.Bars) > 0 {
		b0 := base.series.Bars[0]
		prev := base.series.PrevClose
		if prev > 0 {
			auc = &intraday.Auction{Date: date, Open: b0.Price, Volume: b0.Volume,
				GapPct: (b0.Price/prev - 1) * 100}
		}
	}
	curve := intraday.ResultCurve(intraday.DayMinutes{Date: date, PrevClose: base.series.PrevClose, Auction: auc},
		m.svc.Auction.Day(sym, date))
	return wrapMinuteAuction(base, auc, curve)
}

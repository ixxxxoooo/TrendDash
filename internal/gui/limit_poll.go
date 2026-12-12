package gui

import (
	"context"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/market"
)

type limitViewState struct {
	tab     *ui.Signal[string]
	loading *ui.Signal[bool]
	failed  *ui.Signal[bool]
	retry   *ui.Signal[int]
	rev     *ui.Signal[int]
	pools   market.LimitPools
}

func newLimitViewState() *limitViewState {
	return &limitViewState{
		tab:     ui.NewSignal("up"),
		loading: ui.NewSignal(true),
		failed:  ui.NewSignal(false),
		retry:   ui.NewSignal(0),
		rev:     ui.NewSignal(0),
	}
}

func (m *Model) limitPollInterval() time.Duration {
	now := m.now()
	if m.Clock.Phase(now) == core.PhaseTrading {
		sec := m.PrefsSig.Peek().BoardRefresh
		if sec <= 0 {
			sec = 60
		}
		return time.Duration(sec) * time.Second
	}
	return 5 * time.Minute
}

func (m *Model) limitStartPoll(c *ui.Context, st *limitViewState) {
	var cancelTimer func()
	var schedule func()
	fetch := func() {
		gen := st.retry.Peek()
		st.loading.Set(true)
		st.failed.Set(false)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			trading := m.Clock.Phase(m.now()) == core.PhaseTrading
			var pools market.LimitPools
			var err error
			if m.svc != nil && m.svc.Market != nil {
				pools, err = m.svc.Market.LimitPools(ctx, trading)
			} else {
				err = context.Canceled
			}
			m.post(func() {
				if gen != st.retry.Peek() {
					return
				}
				st.loading.Set(false)
				if err != nil {
					st.failed.Set(true)
					st.pools = market.LimitPools{}
					st.rev.Update(func(n int) int { return n + 1 })
					return
				}
				st.pools = pools
				st.failed.Set(false)
				st.rev.Update(func(n int) int { return n + 1 })
			})
		}()
	}
	schedule = func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
		cancelTimer = c.After(m.limitPollInterval(), func() {
			if m.View.Peek() != ViewLimit {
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
		if m.View.Peek() != ViewLimit {
			return
		}
		fetch()
		schedule()
	})
}

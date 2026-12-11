package core

import (
	"math"
	"time"
)

// RefreshDecision 调度决策:Poll 为立即刷新并在 Wait 后再决策,否则空闲 Wait。
type RefreshDecision struct {
	Poll bool
	Wait time.Duration
}

// Decide 纯函数,与 Swift RefreshScheduler.decide 一致。
func Decide(now time.Time, clock TradingClock, suspended, hasConsumers, marketClosedToday bool,
	interval int, conserving, watchingFutures bool) RefreshDecision {
	if suspended || !hasConsumers {
		return RefreshDecision{Poll: false, Wait: 600 * time.Second}
	}
	base := decideAShare(now, clock, marketClosedToday, interval, conserving)
	if watchingFutures && clock.FuturesMayBeOpen(now) {
		cap := float64(max(interval, 5))
		if conserving {
			cap *= 2
		}
		if base.Poll && base.Wait <= time.Duration(cap*float64(time.Second)) {
			return base
		}
		return RefreshDecision{Poll: true, Wait: time.Duration(cap * float64(time.Second))}
	}
	return base
}

func decideAShare(now time.Time, clock TradingClock, marketClosedToday bool,
	interval int, conserving bool) RefreshDecision {
	mult := 1.0
	if conserving {
		mult = 2
	}
	switch clock.Phase(now) {
	case PhaseTrading:
		if marketClosedToday {
			return RefreshDecision{Poll: true, Wait: 300 * time.Second}
		}
		return RefreshDecision{Poll: true, Wait: time.Duration(float64(interval) * mult * float64(time.Second))}
	case PhaseLunch:
		if marketClosedToday {
			sec := clock.SecondsToNextBoundary(now).Seconds() + 1
			return RefreshDecision{Poll: false, Wait: time.Duration(math.Min(sec, 1800) * float64(time.Second))}
		}
		return RefreshDecision{Poll: true, Wait: 60 * time.Second}
	default:
		sec := clock.SecondsToNextBoundary(now).Seconds() + 1
		wait := math.Min(math.Max(sec, 1), 1800)
		return RefreshDecision{Poll: false, Wait: time.Duration(wait * float64(time.Second))}
	}
}

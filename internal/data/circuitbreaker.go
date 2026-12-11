package data

import "time"

// CircuitBreaker 熔断器:连续失败达到阈值后打开一段时间,到期半开探测单请求。
type CircuitBreaker struct {
	FailureThreshold int
	OpenDuration     time.Duration

	state              BreakerState
	consecutiveFailure int
	openUntil          time.Time
	probeInFlight      bool
}

// NewCircuitBreaker 构造熔断器;阈值为 0 时使用 3 次失败、打开 30 秒。
func NewCircuitBreaker(threshold int, open time.Duration) *CircuitBreaker {
	if threshold <= 0 {
		threshold = 3
	}
	if open <= 0 {
		open = 30 * time.Second
	}
	return &CircuitBreaker{
		FailureThreshold: threshold,
		OpenDuration:     open,
		state:            BreakerClosed,
	}
}

// State 当前熔断状态。
func (b *CircuitBreaker) State() BreakerState { return b.state }

// IsAvailable 当前是否允许发起请求(不改变状态)。
func (b *CircuitBreaker) IsAvailable(now time.Time) bool {
	switch b.state {
	case BreakerClosed:
		return true
	case BreakerOpen:
		return !now.Before(b.openUntil)
	case BreakerHalfOpen:
		return !b.probeInFlight
	}
	return true
}

// BeginAttempt 真正发起请求前调用:打开态到期转半开并占用探测名额。
func (b *CircuitBreaker) BeginAttempt(now time.Time) {
	switch b.state {
	case BreakerClosed:
		return
	case BreakerOpen:
		if !now.Before(b.openUntil) {
			b.state = BreakerHalfOpen
			b.probeInFlight = true
		}
	case BreakerHalfOpen:
		b.probeInFlight = true
	}
}

// RecordSuccess 记录成功并关闭熔断。
func (b *CircuitBreaker) RecordSuccess() {
	b.state = BreakerClosed
	b.consecutiveFailure = 0
	b.probeInFlight = false
}

// RecordFailure 记录失败;半开失败立即重新打开,闭合态累计达阈值后打开。
func (b *CircuitBreaker) RecordFailure(now time.Time) {
	b.probeInFlight = false
	b.consecutiveFailure++
	if b.state == BreakerHalfOpen || b.consecutiveFailure >= b.FailureThreshold {
		b.state = BreakerOpen
		b.openUntil = now.Add(b.OpenDuration)
	}
}

package core

import (
	"testing"
	"time"
)

func decideAt(clock TradingClock, t time.Time, suspended, consumers, closedToday bool, interval int, conserving, futures bool) RefreshDecision {
	return Decide(t, clock, suspended, consumers, closedToday, interval, conserving, futures)
}

func TestDecide交易时段轮询(t *testing.T) {
	c := NewTradingClock()
	if d := decideAt(c, cn(2026, 10, 16, 10, 0, 0), false, true, false, 3, false, false); !d.Poll || d.Wait != 3*time.Second {
		t.Fatalf("3s 交易=%+v", d)
	}
	if d := decideAt(c, cn(2026, 10, 16, 14, 0, 0), false, true, false, 10, false, false); !d.Poll || d.Wait != 10*time.Second {
		t.Fatalf("10s 交易=%+v", d)
	}
}

func TestDecide低电量翻倍(t *testing.T) {
	c := NewTradingClock()
	d := decideAt(c, cn(2026, 10, 16, 10, 0, 0), false, true, false, 5, true, false)
	if !d.Poll || d.Wait != 10*time.Second {
		t.Fatalf("conserving=%+v", d)
	}
}

func TestDecide午休一分钟(t *testing.T) {
	c := NewTradingClock()
	d := decideAt(c, cn(2026, 10, 16, 12, 0, 0), false, true, false, 3, false, false)
	if !d.Poll || d.Wait != 60*time.Second {
		t.Fatalf("lunch=%+v", d)
	}
}

func TestDecide盘后夜间不轮询(t *testing.T) {
	c := NewTradingClock()
	for _, tt := range []time.Time{
		cn(2026, 10, 16, 20, 0, 0),
		cn(2026, 10, 17, 10, 0, 0),
	} {
		d := decideAt(c, tt, false, true, false, 3, false, false)
		if d.Poll {
			t.Fatalf("%v 不应 poll", tt)
		}
	}
}

func TestDecide盘后空闲不超过半小时(t *testing.T) {
	c := NewTradingClock()
	d := decideAt(c, cn(2026, 10, 16, 20, 0, 0), false, true, false, 3, false, false)
	if d.Poll || d.Wait < time.Second || d.Wait > 30*time.Minute {
		t.Fatalf("idle=%+v", d)
	}
}

func TestDecide休眠或无界面(t *testing.T) {
	c := NewTradingClock()
	tm := cn(2026, 10, 16, 10, 0, 0)
	for _, d := range []RefreshDecision{
		decideAt(c, tm, true, true, false, 3, false, false),
		decideAt(c, tm, false, false, false, 3, false, false),
	} {
		if d.Poll || d.Wait != 600*time.Second {
			t.Fatalf("pause=%+v", d)
		}
	}
}

func TestDecide休市日低频(t *testing.T) {
	c := NewTradingClock()
	d := decideAt(c, cn(2026, 10, 16, 10, 0, 0), false, true, true, 3, false, false)
	if !d.Poll || d.Wait != 300*time.Second {
		t.Fatalf("closedToday=%+v", d)
	}
}

func TestDecide含期货夜间轮询(t *testing.T) {
	c := NewTradingClock()
	night := cn(2026, 10, 14, 22, 0, 0)
	off := decideAt(c, night, false, true, false, 3, false, false)
	if off.Poll {
		t.Fatal("无期货应 idle")
	}
	on := decideAt(c, night, false, true, false, 3, false, true)
	if !on.Poll || on.Wait != 5*time.Second {
		t.Fatalf("期货夜间=%+v", on)
	}
}

func TestDecide含期货周日空闲(t *testing.T) {
	c := NewTradingClock()
	d := decideAt(c, cn(2026, 10, 18, 12, 0, 0), false, true, false, 3, false, true)
	if d.Poll {
		t.Fatal("周日应 idle")
	}
}

func TestDecide期货不覆盖交易时段间隔(t *testing.T) {
	c := NewTradingClock()
	d := decideAt(c, cn(2026, 10, 14, 10, 0, 0), false, true, false, 10, false, true)
	if !d.Poll || d.Wait != 10*time.Second {
		t.Fatalf("交易时段=%+v", d)
	}
}

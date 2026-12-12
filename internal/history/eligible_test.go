package history

import (
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestEligible(t *testing.T) {
	if !Eligible(mustSym(t, "sh600519")) {
		t.Fatal()
	}
	if !Eligible(mustSym(t, "sh000001")) {
		t.Fatal()
	}
	if Eligible(data.Symbol{Market: data.MarketFuture, Code: "113.cum"}) {
		t.Fatal("期货应 false")
	}
}

package news

import (
	"fmt"
	"testing"
	"time"
)

func TestAlertPolicyWants(t *testing.T) {
	imp := Item{Sources: []SourceID{SourceCLS}, Level: LevelImportant, Title: "宏观"}
	rel := Item{Sources: []SourceID{SourceSina}, Level: LevelNormal, Stocks: []string{"sh600519"}}
	kw := Item{Sources: []SourceID{SourceCLS}, Level: LevelNormal, Title: "回购进展"}

	tests := []struct {
		name string
		p    AlertPolicy
		it   Item
		want bool
	}{
		{"off", AlertPolicy{On: false, Scope: ScopeBoth}, imp, false},
		{"important_hit", AlertPolicy{On: true, Scope: ScopeImportant}, imp, true},
		{"important_miss", AlertPolicy{On: true, Scope: ScopeImportant}, rel, false},
		{"critical_threshold", AlertPolicy{On: true, Scope: ScopeImportant, MinLevel: LevelCritical}, imp, false},
		{"related", AlertPolicy{On: true, Scope: ScopeRelated}, rel, true},
		{"both", AlertPolicy{On: true, Scope: ScopeBoth}, rel, true},
		{"source_filter", AlertPolicy{On: true, Scope: ScopeImportant, Sources: map[SourceID]bool{SourceSina: true}}, imp, false},
		{"source_ok", AlertPolicy{On: true, Scope: ScopeImportant, Sources: map[SourceID]bool{SourceCLS: true}}, imp, true},
		{"keyword", AlertPolicy{On: true, Scope: ScopeImportant, Keywords: []string{"回购"}}, kw, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.p.Wants(tc.it); got != tc.want {
				t.Fatalf("got %v", got)
			}
		})
	}
}

func TestPlanNotificationsRateLimit(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	p := AlertPolicy{On: true, Scope: ScopeImportant, MaxPerMinute: 2}
	var added []Item
	for i := 0; i < 4; i++ {
		added = append(added, Item{
			ID:      fmt.Sprintf("id-%d", i),
			Sources: []SourceID{SourceCLS},
			Time:    now.Add(time.Duration(i) * time.Second),
			Level:   LevelCritical,
			Title:   "重要",
		})
	}
	out := PlanNotifications(p, added, now, nil)
	if len(out) != 1 || out[0].Title != "4 条重要快讯" {
		t.Fatalf("%+v", out)
	}
}

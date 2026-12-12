package news

import (
	"testing"
	"time"
)

func TestParseCLSFixture(t *testing.T) {
	items, err := parseCLSBody(fixtureBytes(t, "cls_roll.json"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) < 2 {
		t.Fatalf("len=%d", len(items))
	}
	if items[0].ID == "" || items[0].Sources[0] != SourceCLS {
		t.Fatal(items[0])
	}
	if items[0].Title == "" {
		t.Fatal("expected title")
	}
}

func TestParseSinaFixture(t *testing.T) {
	items, err := parseSinaBody(fixtureBytes(t, "sina_feed.json"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 {
		t.Fatal("empty")
	}
	if items[0].Level < LevelImportant {
		t.Fatalf("tag level=%v", items[0].Level)
	}
}

func TestParseJQKAFixture(t *testing.T) {
	items, err := parseJQKABody(fixtureBytes(t, "jqka_push.json"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 {
		t.Fatal("empty")
	}
	if items[0].Sources[0] != SourceJQKA {
		t.Fatal(items[0].Sources)
	}
}

func TestParseWSCNFixture(t *testing.T) {
	items, err := parseWSCNBody(fixtureBytes(t, "wscn_lives.json"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 {
		t.Fatal("empty")
	}
	if items[0].Time.IsZero() {
		t.Fatal("time")
	}
}

func TestLevelKeywords(t *testing.T) {
	kw := NewKeywordMatcher([]string{"降息"})
	lv, hits := kw.LevelFor("", "央行宣布降息")
	if lv != LevelImportant || len(hits) != 1 {
		t.Fatalf("%v %v", lv, hits)
	}
}

func TestItemRoundTripJSON(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	s := tempStore(t, func() time.Time { return now })
	added := s.Merge([]Item{{
		ID: "cls:1", Sources: []SourceID{SourceCLS}, Time: now,
		Title: "t", Content: "降息", Level: LevelImportant,
	}})
	if len(added) != 1 {
		t.Fatal(added)
	}
	s2, err := NewStore(s.path, func() time.Time { return now }, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	list := s2.List(Filter{})
	if len(list) != 1 || list[0].Content != "降息" {
		t.Fatal(list)
	}
}

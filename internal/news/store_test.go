package news

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreDedupAndCrossMerge(t *testing.T) {
	now := time.Date(2026, 12, 12, 18, 0, 0, 0, time.UTC)
	s := tempStore(t, func() time.Time { return now })
	t1 := now
	t2 := t1.Add(2 * time.Minute)
	body := "财联社12月12日电，沙特民防部门发布警报"
	a := Item{ID: "cls:1", Sources: []SourceID{SourceCLS}, Time: t1, Content: body, Level: LevelNormal}
	b := Item{ID: "sina:9", Sources: []SourceID{SourceSina}, Time: t2, Content: body, Level: LevelImportant}
	added := s.Merge([]Item{a})
	if len(added) != 1 {
		t.Fatal(added)
	}
	added = s.Merge([]Item{b})
	if len(added) != 0 {
		t.Fatal("cross merge should not add", added)
	}
	list := s.List(Filter{})
	if len(list) != 1 {
		t.Fatal(list)
	}
	if list[0].Level != LevelImportant {
		t.Fatal(list[0].Level)
	}
	if len(list[0].Sources) != 2 {
		t.Fatal(list[0].Sources)
	}
}

func TestStoreRetentionAndCap(t *testing.T) {
	now := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	path := filepath.Join(dir, "n.json")
	s, _ := NewStore(path, func() time.Time { return now }, 24*time.Hour, 2)
	old := Item{ID: "a", Sources: []SourceID{SourceSina}, Time: now.Add(-48 * time.Hour), Content: "旧"}
	mid := Item{ID: "b", Sources: []SourceID{SourceSina}, Time: now.Add(-1 * time.Hour), Content: "中"}
	newest := Item{ID: "c", Sources: []SourceID{SourceSina}, Time: now, Content: "新"}
	s.Merge([]Item{old, mid, newest})
	list := s.List(Filter{})
	if len(list) != 2 {
		t.Fatalf("cap/retention len=%d", len(list))
	}
}

func TestStoreCorruptRecover(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "n.json")
	if err := os.WriteFile(path, []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	s, err := NewStore(path, func() time.Time { return now }, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".corrupt"); err != nil {
		t.Fatal("corrupt backup missing")
	}
	s.Merge([]Item{{ID: "x", Sources: []SourceID{SourceCLS}, Time: now, Content: "ok"}})
	if s.Unread() != 1 {
		t.Fatal()
	}
}

func TestStoreUnreadCursor(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	s := tempStore(t, func() time.Time { return now })
	s.Merge([]Item{
		{ID: "1", Sources: []SourceID{SourceCLS}, Time: now.Add(-time.Hour), Content: "a"},
		{ID: "2", Sources: []SourceID{SourceCLS}, Time: now, Content: "b"},
	})
	if s.Unread() != 2 {
		t.Fatal(s.Unread())
	}
	s.MarkAllRead()
	if s.Unread() != 0 || s.IsNew("2") {
		t.Fatal()
	}
	s.Merge([]Item{{ID: "3", Sources: []SourceID{SourceCLS}, Time: now.Add(time.Minute), Content: "c"}})
	if s.Unread() != 1 || !s.IsNew("3") {
		t.Fatal()
	}
}

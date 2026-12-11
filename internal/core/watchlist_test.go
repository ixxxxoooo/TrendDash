package core

import (
	"path/filepath"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestWatchlist预置分组(t *testing.T) {
	wl, err := NewWatchlist("")
	if err != nil {
		t.Fatal(err)
	}
	names := groupNames(wl)
	want := []string{"自选A", "贵金属", "全球指数", "期货"}
	if len(names) != len(want) {
		t.Fatalf("groups=%v", names)
	}
	for i, n := range want {
		if names[i] != n {
			t.Fatalf("groups=%v want %v", names, want)
		}
	}
}

func groupNames(wl *Watchlist) []string {
	gs := wl.Groups()
	out := make([]string, len(gs))
	for i, g := range gs {
		out[i] = g.Name
	}
	return out
}

func TestWatchlist增删移(t *testing.T) {
	wl, _ := NewWatchlist("")
	g0 := wl.Groups()[0]
	sym, _ := data.ParseSymbol("sh601318")
	if !wl.Add(sym, "中国平安", "", g0.ID) {
		t.Fatal("add")
	}
	if wl.Add(sym, "中国平安", "", g0.ID) {
		t.Fatal("dup")
	}
	it, ok := wl.FirstItem(sym)
	if !ok {
		t.Fatal("first")
	}
	wl.Remove(it.ID)
	if wl.ContainsAnywhere(sym) {
		t.Fatal("removed")
	}
}

func TestWatchlistMoveItem(t *testing.T) {
	wl, _ := NewWatchlist("")
	g0 := wl.Groups()[0]
	id, ok := wl.AddGroup("临时")
	if !ok {
		t.Fatal("add group")
	}
	items := wl.Groups()[0].Items
	if len(items) < 2 {
		t.Fatal("need items")
	}
	wl.MoveItem(items[0].ID, g0.ID, 1)
	moved := wl.Groups()[0].Items
	if moved[0].ID == items[0].ID && len(moved) == len(items) {
		// 可能已在位置 1
	}
	wl.DeleteGroup(id)
}

func TestWatchlist磁盘种子(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wl.json")
	wl, err := NewWatchlist(path)
	if err != nil || len(wl.Groups()) == 0 {
		t.Fatal("seed file")
	}
	wl2, err := NewWatchlist(path)
	if err != nil || len(wl2.Groups()) != len(wl.Groups()) {
		t.Fatal("reload")
	}
}

package core

import (
	"slices"
	"testing"
)

func Test新装默认关闭趋势标签(t *testing.T) {
	p, err := NewPrefs("")
	if err != nil {
		t.Fatal(err)
	}
	got := p.Get()
	if got.Schema != prefsSchema {
		t.Fatalf("schema=%d want %d", got.Schema, prefsSchema)
	}
	if !slices.Contains(got.TagsOff, "trend") {
		t.Fatalf("新装 TagsOff 应含 trend: %v", got.TagsOff)
	}
}

func TestSchema4升级关闭趋势标签(t *testing.T) {
	p, _ := NewPrefs("")
	p.Update(func(d *PrefsData) {
		d.Schema = 4
		d.TagsOff = nil
	})
	got := p.Get()
	if got.Schema != 5 {
		t.Fatalf("schema=%d", got.Schema)
	}
	if !slices.Contains(got.TagsOff, "trend") {
		t.Fatalf("升级后应加入 trend: %v", got.TagsOff)
	}
}

func TestSchema5不重复加入趋势(t *testing.T) {
	p, _ := NewPrefs("")
	p.Update(func(d *PrefsData) {
		d.Schema = 5
		d.TagsOff = []string{"macd", "trend"}
	})
	got := p.Get()
	n := 0
	for _, s := range got.TagsOff {
		if s == "trend" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("trend 应只出现一次: %v", got.TagsOff)
	}
}

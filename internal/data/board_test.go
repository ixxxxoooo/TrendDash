package data

import "testing"

func Test看板预置可解析(t *testing.T) {
	all := [][]BoardPreset{BoardAIndexPresets(), BoardGlobalPresets(), BoardCommodityPresets()}
	for _, presets := range all {
		for _, p := range presets {
			if _, ok := ParseSymbol(p.ID); !ok {
				t.Fatalf("无法解析 %s", p.ID)
			}
			if p.Name == "" || p.Group == "" {
				t.Fatalf("缺字段 %+v", p)
			}
		}
	}
}

func Test看板全球预置数量(t *testing.T) {
	if n := len(BoardGlobalPresets()); n != 14 {
		t.Fatalf("全球预置应为 14 个,得 %d", n)
	}
	if n := len(BoardCommodityPresets()); n != 6 {
		t.Fatalf("大宗预置应为 6 个,得 %d", n)
	}
}

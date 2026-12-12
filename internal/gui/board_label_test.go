package gui

import "testing"

func TestBoardByCode(t *testing.T) {
	cases := []struct{ code, full, kind string }{
		{"600519", "沪主板", boardMain},
		{"000001", "深主板", boardMain},
		{"002594", "深主板", boardMain},
		{"300750", "创业板", boardCY},
		{"301288", "创业板", boardCY},
		{"688262", "科创板", boardKC},
		{"689009", "科创板", boardKC},
		{"832000", "北交所", boardBJ},
		{"430047", "北交所", boardBJ},
		{"920001", "北交所", boardBJ},
	}
	for _, c := range cases {
		full, _, kind := boardByCode(c.code)
		if full != c.full || kind != c.kind {
			t.Errorf("%s: got %s/%s want %s/%s", c.code, full, kind, c.full, c.kind)
		}
	}
}

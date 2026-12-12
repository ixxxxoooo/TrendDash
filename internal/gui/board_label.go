package gui

import (
	"strings"

	"github.com/ixxxxoooo/TrendDash/internal/data"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 板块类别:按 A 股代码段判断标的所在板块。
const (
	boardMain = "zb" // 沪 / 深主板
	boardCY   = "cy" // 创业板
	boardKC   = "kc" // 科创板
	boardBJ   = "bj" // 北交所
)

// boardByCode 由 6 位代码返回 (全称, 徽章文字, 类别)。主板的徽章文字为空(主板不显示);科创「科」、创业「创」、北交所「北」。
// 60 开头沪主板;688/689 科创板;300/301/302 创业板;8 / 4 / 920 开头北交所;其余(00 开头等)深主板。
// 只对 A 股个股有意义,调用方需自行排除指数、ETF、期货。
func boardByCode(code string) (full, short, kind string) {
	code = strings.TrimSpace(code)
	switch {
	case strings.HasPrefix(code, "688"), strings.HasPrefix(code, "689"):
		return "科创板", "科", boardKC
	case strings.HasPrefix(code, "300"), strings.HasPrefix(code, "301"), strings.HasPrefix(code, "302"):
		return "创业板", "创", boardCY
	case strings.HasPrefix(code, "920"), strings.HasPrefix(code, "8"), strings.HasPrefix(code, "4"):
		return "北交所", "北", boardBJ
	case strings.HasPrefix(code, "60"):
		return "沪主板", "", boardMain
	default:
		return "深主板", "", boardMain
	}
}

// boardChipColors 各板块标签的 (文字色, 底色)。
func boardChipColors(kind string) (fg, bg s.Color) {
	switch kind {
	case boardCY:
		return s.LightDark(s.Hex("#d97a00"), s.Hex("#ffa733")), s.LightDark(rgba(255, 149, 0, .16), rgba(255, 159, 10, .22))
	case boardKC:
		return s.LightDark(s.Hex("#a14bd6"), s.Hex("#c984f0")), s.LightDark(rgba(175, 82, 222, .16), rgba(191, 90, 242, .24))
	case boardBJ:
		return s.LightDark(s.Hex("#1d98ad"), s.Hex("#4fd0e6")), s.LightDark(rgba(48, 176, 199, .18), rgba(64, 200, 224, .24))
	default:
		return colT2, colChip
	}
}

// isAShare 是否为 A 股个股(主板 / 创业板 / 科创板 / 北交所),ETF、指数、期货不算。
func isAShare(sym data.Symbol) bool {
	switch sym.Kind() {
	case data.KindMain, data.KindGem, data.KindStar, data.KindBeijing:
		return true
	default:
		return false
	}
}

// boardChipFor 仅对 A 股个股渲染板块标签,其它品种什么都不画。
func boardChipFor(sym data.Symbol, mini bool) {
	if isAShare(sym) {
		boardChip(sym.Code, mini)
	}
}

// boardChip 渲染板块徽章:只有 科 / 创 / 北 三种,主板不显示。mini=true 用于列表 / 表格(更小),
// 否则用于详情页标题行。徽章放在标的名称后面;悬停可看全称(创业板 / 科创板 / 北交所)。
func boardChip(code string, mini bool) {
	full, short, kind := boardByCode(code)
	if short == "" {
		return
	}
	fg, bg := boardChipColors(kind)
	size, fs := float32(16), float32(10.5)
	if mini {
		size, fs = 14, 9.5
	}
	ui.Text(short).Style(
		s.Width(size+2), s.Height(size), s.Radius(size/3), s.FontSize(fs), s.FontWeight(s.Medium), s.LineHeight(1.0),
		s.TextAlign(s.Center), s.NoWrap(true), s.NoShrink(true),
		s.TextColor(fg), s.Background(bg),
	).Tooltip(full)
}

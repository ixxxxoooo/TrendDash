// Package gui 是 TrendDash 的原生界面层(基于 MyGO 原生 UI),
// 视觉与交互按 prototype/ 原型 1:1 还原。
package gui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 说明:颜色全部以「浅色 / 深色」成对的 s.LightDark 给出,
// 窗口跟随系统外观(或偏好中指定的外观)时自动切换,无需重建界面。

func rgba(r, g, b uint8, a float32) s.Color { return s.RGBA(r, g, b, a) }

// 设计令牌:与 prototype/css/app.css 的 :root / body[data-theme] 逐项对应。
var (
	// 窗口内容背景(--win)。
	colWin = s.LightDark(s.Hex("#ffffff"), s.Hex("#1e1e20"))
	// 侧栏背景(--side)。
	colSide = s.LightDark(s.Hex("#ececef"), s.Hex("#2a2a2d"))
	// 卡片 / 统计格底色(--card)。
	colCard = s.LightDark(rgba(0, 0, 0, .04), rgba(255, 255, 255, .06))
	// 小控件底色(--chip)。
	colChip = s.LightDark(rgba(0, 0, 0, .06), rgba(255, 255, 255, .09))
	// 悬停底色(--hover)。
	colHover = s.LightDark(rgba(0, 0, 0, .07), rgba(255, 255, 255, .10))
	// 失焦选中底色(--sel)。
	colSel = s.LightDark(rgba(0, 0, 0, .09), rgba(255, 255, 255, .14))
	// 分隔线(--sep)。
	colSep = s.LightDark(rgba(0, 0, 0, .10), rgba(255, 255, 255, .12))
	// 文字三级(--t1/--t2/--t3)。
	colT1 = s.LightDark(s.Hex("#1d1d1f"), s.Hex("#f5f5f7"))
	colT2 = s.LightDark(rgba(60, 60, 67, .62), rgba(235, 235, 245, .62))
	colT3 = s.LightDark(rgba(60, 60, 67, .32), rgba(235, 235, 245, .32))
	// 强调色及柔和底色。
	colAccent     = s.LightDark(s.Hex("#007aff"), s.Hex("#0a84ff"))
	colAccentSoft = s.LightDark(rgba(0, 122, 255, .14), rgba(10, 132, 255, .22))
	// 警告 / 均价线、危险、成功。
	colWarn   = s.LightDark(s.Hex("#ff9500"), s.Hex("#ff9f0a"))
	colDanger = s.LightDark(s.Hex("#ff3b30"), s.Hex("#ff453a"))
	colOk     = s.LightDark(s.Hex("#28a745"), s.Hex("#32d74b"))
	// 平盘徽章底色、系统绿(开关/状态点)、K 线 MA20 紫。
	colFlatBadge = s.Hex("#8e8e93")
	colSysGreen  = s.Hex("#34c759")
	colPurple    = s.Hex("#af52de")
	// 毛玻璃近似底色(--glass),无原生材质时使用。
	colGlass = s.LightDark(rgba(255, 255, 255, .72), rgba(40, 40, 44, .72))
	// 吐司底色。
	colToast = rgba(30, 30, 32, .92)
	// 白色(徽章 / 选中行文字)。
	colWhite = s.Hex("#ffffff")
)

// 涨跌色(红 / 绿),按「红涨绿跌」与摸鱼模式组合得到。
func redColor(stealth bool) s.Color {
	if stealth {
		return s.LightDark(s.Hex("#9e7a7a"), s.Hex("#9e8585"))
	}
	return s.LightDark(s.Hex("#e02d33"), s.Hex("#ff5e57"))
}

func greenColor(stealth bool) s.Color {
	if stealth {
		return s.LightDark(s.Hex("#758f80"), s.Hex("#80998a"))
	}
	return s.LightDark(s.Hex("#14a154"), s.Hex("#33d178"))
}

// appThemes 返回应用使用的浅色 / 深色主题:在 MyGO 默认主题上换成原型的令牌。
func appThemes() (light, dark *ui.Theme) {
	light = ui.LightTheme()
	dark = ui.DarkTheme()
	apply := func(t *ui.Theme, win, side s.Color, text, muted s.Color, accent s.Color, sep, chip s.Color) {
		t.Background = win
		t.Surface = chip
		t.SurfaceHover = colHover
		t.SurfacePressed = colSel
		t.Border = sep
		t.Text = text
		t.TextMuted = muted
		t.Accent = accent
		t.Danger = colDanger
		t.Warning = colWarn
		t.Success = colOk
		t.FontSize = 13
		t.Radius = 7
		_ = side
	}
	apply(light, s.Hex("#ffffff"), s.Hex("#ececef"), s.Hex("#1d1d1f"), rgba(60, 60, 67, .62), s.Hex("#007aff"), rgba(0, 0, 0, .10), rgba(0, 0, 0, .06))
	apply(dark, s.Hex("#1e1e20"), s.Hex("#2a2a2d"), s.Hex("#f5f5f7"), rgba(235, 235, 245, .62), s.Hex("#0a84ff"), rgba(255, 255, 255, .12), rgba(255, 255, 255, .09))
	return light, dark
}

// 常用字体特性:数字等宽对齐,价格跳动时不抖动。
var tnum = s.FontFeatures("tnum")

// 通用文字样式。
var (
	stMuted = s.TextColor(colT2)
	stFaint = s.TextColor(colT3)
)

// 小工具:按像素大小 / 字重构造文字样式。
func fs(size float32, weight ...s.Weight) s.Attr {
	if len(weight) > 0 {
		return s.Of(s.FontSize(size), s.FontWeight(weight[0]))
	}
	return s.FontSize(size)
}

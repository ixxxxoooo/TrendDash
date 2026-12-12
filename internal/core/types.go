package core

// FloatingStyle 悬浮窗形态:"capsule" | "list" | "card"。
type FloatingStyle string

// LabelMode 菜单栏标识显示:"name" | "code" | "none"。
type LabelMode string

// TrayContent 菜单栏显示内容:"symbol" 指定标的 | "rotate" 轮播 | "icon" 仅图标。
// 文字模式(symbol / rotate)不带图标,仅图标模式不带文字。
type TrayContent string

// TrayMetric 文字模式下显示哪些行情信息。
type TrayMetric string

const (
	StyleCapsule FloatingStyle = "capsule"
	StyleList    FloatingStyle = "list"
	StyleCard    FloatingStyle = "card"

	LabelName LabelMode = "name"
	LabelCode LabelMode = "code"
	LabelNone LabelMode = "none"

	TrayContentSymbol TrayContent = "symbol"
	TrayContentRotate TrayContent = "rotate"
	TrayContentIcon   TrayContent = "icon"

	TrayMetricPricePct  TrayMetric = "price_pct" // 价格 + 涨跌幅
	TrayMetricPrice     TrayMetric = "price"     // 仅价格
	TrayMetricPct       TrayMetric = "pct"       // 仅涨跌幅
	TrayMetricChangePct TrayMetric = "chg_pct"   // 涨跌额 + 涨跌幅
)

// MaxPinned 菜单栏标的(轮播池)最多固定的只数。
const MaxPinned = 5

// AllowedIntervals 允许的刷新间隔(秒)。
var AllowedIntervals = []int{3, 5, 10}

// ImportMode 备份导入方式。
type ImportMode int

const (
	// ImportMerge 合并:保留现有,补充缺失。
	ImportMerge ImportMode = iota
	// ImportReplace 替换:清空后恢复备份。
	ImportReplace
)

// MarketPhase A 股市场阶段。
type MarketPhase int

const (
	PhaseTrading MarketPhase = iota
	PhaseLunch
	PhaseClosed
)

// Health 行情数据健康状态。
type Health int

const (
	HealthOK Health = iota
	HealthStale
	HealthOffline
)

// RefreshReason 刷新触发原因。
type RefreshReason int

const (
	ReasonLaunch RefreshReason = iota
	ReasonTimer
	ReasonManual
	ReasonWake
	// ReasonForce 用户点「刷新」:不受节流限制,并且在途刷新结束后再来一次(保证拿到点击之后的新数据)。
	ReasonForce
)

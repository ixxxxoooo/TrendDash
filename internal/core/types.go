package core

// FloatingStyle 悬浮窗形态:"capsule" | "list" | "card"。
type FloatingStyle string

// LabelMode 菜单栏标识显示:"name" | "code"。
type LabelMode string

const (
	StyleCapsule FloatingStyle = "capsule"
	StyleList    FloatingStyle = "list"
	StyleCard    FloatingStyle = "card"

	LabelName LabelMode = "name"
	LabelCode LabelMode = "code"
)

// MaxPinned 菜单栏最多固定的标的数。
const MaxPinned = 2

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
)

package market

import (
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// BoardKind 分板块广度口径(与新浪 node 及代码规则对应)。
type BoardKind int

const (
	BoardSHMain  BoardKind = iota // 沪市主板
	BoardSZMain                   // 深市主板
	BoardChiNext                  // 创业板
	BoardSTAR                     // 科创板
	BoardBJ                       // 北交所
)

// Title 板块中文名。
func (b BoardKind) Title() string {
	switch b {
	case BoardSHMain:
		return "沪市主板"
	case BoardSZMain:
		return "深市主板"
	case BoardChiNext:
		return "创业板"
	case BoardSTAR:
		return "科创板"
	case BoardBJ:
		return "北交所"
	default:
		return "未知"
	}
}

// HistBin 涨跌分布 13 档标签顺序(与 UI 一致)。
var HistBinLabels = [13]string{
	"跌停", "<-7", "-7~-5", "-5~-3", "-3~-1", "-1~0", "平",
	"0~1", "1~3", "3~5", "5~7", ">7", "涨停",
}

// BoardStats 单板块涨跌与成交。
type BoardStats struct {
	Kind   BoardKind
	Up     int
	Down   int
	Flat   int
	Total  int
	Amount float64 // 成交额,单位:亿元
}

// Breadth 全市场广度统计。
type Breadth struct {
	Up, Down, Flat int
	Suspended      int
	LimitUp        int
	LimitDown      int
	Histogram      [13]int // 与 HistBinLabels 一一对应
	Boards         []BoardStats
	Total          int // 纳入统计的标的数(不含停牌)
	UpdatedAt      time.Time
}

// FlowTiers 分档净流入,单位:亿元(新浪 MoneyFlow 原字段为「元」,已换算)。
type FlowTiers struct {
	ExtraLarge float64 // 超大单净额
	Large      float64 // 大单净额
	Medium     float64 // 中单净额
	Small      float64 // 小单净额
}

// MainNet 主力净额(超大+大单),单位:亿元。
func (f FlowTiers) MainNet() float64 { return f.ExtraLarge + f.Large }

// StockFlow 个股/ETF 资金流向快照。
type StockFlow struct {
	Symbol data.Symbol
	Today  FlowTiers
	// Turnover 当日成交额,单位:亿元(来自 zjlrqs.turnover)。
	Turnover float64
	// MainPct 主力净额占成交额百分比(绝对值/成交额×100)。
	MainPct float64
	// MainSeries 近若干交易日主力净额,单位:亿元,按日期从旧到新。
	MainSeries5  []float64
	MainSeries10 []float64
	UpdatedAt    time.Time
}

// SectorKind 板块资金榜分类。
type SectorKind int

const (
	SectorIndustry SectorKind = iota
	SectorConcept
)

// FlowDirection 净流入/净流出榜。
type FlowDirection int

const (
	FlowIn  FlowDirection = iota // 净流入榜
	FlowOut                      // 净流出榜
)

// SectorFlowRow 板块资金榜一行。
type SectorFlowRow struct {
	Name      string
	ChangePct float64 // 板块涨跌幅(小数,如 0.01=1%)
	MainNet   float64 // 主力净额,单位:亿元(接口 netamount 为元)
}

// SectorFlows 板块榜单结果。
type SectorFlows struct {
	Kind      SectorKind
	Direction FlowDirection
	Rows      []SectorFlowRow
	UpdatedAt time.Time
}

// StockFlowRankRow 个股主力榜一行(已剔除 ETF)。
type StockFlowRankRow struct {
	Symbol    data.Symbol
	Name      string
	ChangePct float64
	MainNet   float64 // 亿元
}

// StockFlowRank 个股主力榜。
type StockFlowRank struct {
	Direction FlowDirection
	Rows      []StockFlowRankRow
	UpdatedAt time.Time
}

// MarketFlow 全市场主力资金(由行业板块合计)。
type MarketFlow struct {
	MainNet float64   // 主力净额合计,亿元
	Tiers   FlowTiers // 若接口无分档字段则为全零,见 LimitNote
	// MainSeries5 近 5 日全市场主力序列;当前新浪无可靠合计日序列,可能为空。
	MainSeries5 []float64
	LimitNote   string
	UpdatedAt   time.Time
}

// ModuleResult 看板子模块结果,失败不影响其它模块。
type ModuleResult[T any] struct {
	Value     T
	Err       error
	UpdatedAt time.Time
}

// Snapshot 看板一次快照。
type Snapshot struct {
	Breadth      ModuleResult[Breadth]
	Turnover     ModuleResult[TurnoverInsight]
	MarketFlow   ModuleResult[MarketFlow]
	SectorIndIn  ModuleResult[SectorFlows]
	SectorIndOut ModuleResult[SectorFlows]
	SectorConIn  ModuleResult[SectorFlows]
	SectorConOut ModuleResult[SectorFlows]
	StockIn      ModuleResult[StockFlowRank]
	StockOut     ModuleResult[StockFlowRank]
}

// SnapshotOpts 快照拉取选项。
type SnapshotOpts struct {
	Trading        bool // 是否交易时段(影响缓存 TTL)
	SectorTop      int  // 板块榜条数,默认 6
	StockRankTop   int  // 个股榜条数,默认 6
	IncludeBreadth bool
	IncludeFlows   bool
}

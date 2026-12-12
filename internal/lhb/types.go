package lhb

// Seat 营业部席位。
type Seat struct {
	Name        string
	Buy, Sell   float64 // 万元
	Institution bool    // 机构专用 / 机构席位
	Hot         bool    // 知名游资席位(关键词匹配,可选)
}

// Entry 单条上榜记录(同一交易日、同一标的可因不同原因有多条)。
type Entry struct {
	Date            string // yyyy-MM-dd
	Code, Name      string
	Full            string  // sh600519;无法识别交易所时为空
	Close           float64 // 收盘价(元)
	ChangePct       float64 // 涨跌幅,百分数(5.2 表示 5.2%)
	TurnoverAmount  float64 // 总成交额,万元
	NetBuy          float64 // 龙虎榜净买额,万元
	BuyAmt, SellAmt float64
	Reason          string
	HasInstitution  bool
	Buyers, Sellers []Seat

	// ListKind 新浪上榜类型码(02/03/05 等),拉取席位明细时使用;列表接口会填充。
	ListKind string
}

// Day 某一交易日的全部上榜记录。
type Day struct {
	Date    string
	Entries []Entry
	Source  string // sina | jqka
}

package tags

// AllRules 设置页可开关的规则(顺序与文案同 prototype TD.TAG_RULES)。
var AllRules = []Rule{
	{ID: "vol", Name: "放量 / 缩量", Group: "量能", Tone: ToneFlat, Desc: "成交量÷前 5 日均量>1.8 / <0.6;颜色按当日涨跌"},
	{ID: "macd", Name: "MACD 金叉 / 死叉", Group: "动量", Tone: ToneFlat, Desc: "最近 3 根内 DIF 上穿 / 下穿 DEA"},
	{ID: "kdj", Name: "KDJ 金叉 / 死叉 / 超买 / 超卖", Group: "动量", Tone: ToneFlat, Desc: "最近 3 根内 K 上穿 / 下穿 D;K>80 且 J>100 超买,K<20 超卖"},
	{ID: "macross", Name: "均线金叉 / 死叉", Group: "趋势", Tone: ToneFlat, Desc: "最近 3 根内 MA5 上穿 / 下穿 MA10"},
	{ID: "ma", Name: "均线多头 / 空头排列", Group: "趋势", Tone: ToneFlat, Desc: "MA5>MA10>MA20 且收盘在 MA20 上方(空头相反),均线近 5 日向同侧倾斜"},
	{ID: "ma20", Name: "站上 / 跌破 20 日线", Group: "趋势", Tone: ToneFlat, Desc: "最近 3 根内收盘价上穿 / 下穿 MA20"},
	{ID: "high", Name: "创新高 / 新低(60 日 / 250 日)", Group: "形态", Tone: ToneFlat, Desc: "收盘价创 60 日或 250 日新高 / 新低"},
	{ID: "boll", Name: "触及布林上 / 下轨", Group: "形态", Tone: ToneFlat, Desc: "收盘价突破 BOLL(20,2) 上轨或跌破下轨"},
	{ID: "rsi", Name: "RSI 超买 / 超卖", Group: "动量", Tone: ToneFlat, Desc: "RSI(14)>70 / <30"},
	{ID: "limit", Name: "涨停 / 跌停", Group: "事件", Tone: ToneFlat, Desc: "涨跌幅达到涨跌停限制(由行情层传入)"},
	{ID: "streak", Name: "连阳 / 连阴", Group: "形态", Tone: ToneFlat, Desc: "连续≥4 根阳线 / 阴线"},
	{ID: "lhb", Name: "近 5 日龙虎榜", Group: "事件", Tone: ToneWarn, Desc: "近 5 个交易日有龙虎榜记录(由数据层传入)"},
	{ID: "trend", Name: "趋势(上升 / 下降 / 震荡)", Group: "趋势", Tone: ToneFlat, Desc: "收盘价与 MA20 的位置 + MA20 近 5 日斜率(只是位置描述,默认关闭)"},
}

package tags

import (
	"math"
	"sort"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

const (
	macdLookback   = 3
	ma20Lookback   = 3
	maSlopeDays    = 5
	volCompareDays = 5
	volHighRatio   = 1.8
	volLowRatio    = 0.6
	kdjOverK       = 80
	kdjOverJ       = 100
	kdjUnderK      = 20
	rsiOver        = 70
	rsiUnder       = 30
	streakMin      = 4
	win60          = 60
	win250         = 250
)

type tagCandidate struct {
	seq  int
	rule string
	prio int
	Tag  Tag
}

// Compute 根据升序日 K 计算技术标签,按重要程度稳定排序。
func Compute(bars []data.KLineBar, o Options) []Tag {
	n := len(bars)
	if n == 0 {
		return nil
	}
	enabled := o.Enabled
	if enabled == nil {
		enabled = func(string) bool { return true }
	}

	closes := Closes(bars)
	ma5 := SMA(closes, 5)
	ma10 := SMA(closes, 10)
	ma20 := SMA(closes, 20)
	dif, dea, _ := MACD(closes)
	k, kd, j := KDJ(bars)
	rsi := RSI(closes, 14)
	bu, _, bl := BOLL(closes, 20, 2)

	last := n - 1
	lastC := closes[last]
	m5, m10, m20v := ma5[last], ma10[last], ma20[last]

	var cands []tagCandidate
	seq := 0
	add := func(rule string, t Tag) {
		if !enabled(rule) {
			return
		}
		prio := rulePriority(rule)
		cands = append(cands, tagCandidate{seq: seq, rule: rule, prio: prio, Tag: t})
		seq++
	}

	// 趋势
	if !math.IsNaN(m20v) && last >= maSlopeDays {
		m20p := ma20[last-maSlopeDays]
		if !math.IsNaN(m20p) {
			var tone Tone
			var name, why string
			if lastC > m20v && m20v > m20p {
				tone, name = ToneUp, "上升趋势"
				why = "收盘价 " + fmt2(lastC) + " 高于 MA20(" + fmt2(m20v) + "),且 MA20 近 5 日向上。"
			} else if lastC < m20v && m20v < m20p {
				tone, name = ToneDown, "下降趋势"
				why = "收盘价 " + fmt2(lastC) + " 低于 MA20(" + fmt2(m20v) + "),且 MA20 近 5 日向下。"
			} else {
				tone, name = ToneFlat, "震荡"
				dir := "走平"
				if m20v > m20p {
					dir = "向上"
				} else if m20v < m20p {
					dir = "向下"
				}
				pos := "低于"
				if lastC > m20v {
					pos = "高于"
				}
				why = "收盘价 " + fmt2(lastC) + " " + pos + " MA20(" + fmt2(m20v) + "),且 MA20 近 5 日" + dir + "。"
			}
			add("trend", Tag{
				ID: "trend", Name: name, Tone: tone, Group: "趋势", Why: why,
				How: "趋势标签只是对当前位置的描述;顺势的信号更可靠。",
			})
		}
	}

	// 均线排列(含近 5 日均线同向)
	if !math.IsNaN(m5) && !math.IsNaN(m10) && !math.IsNaN(m20v) && last >= maSlopeDays {
		m5p, m10p, m20p := ma5[last-maSlopeDays], ma10[last-maSlopeDays], ma20[last-maSlopeDays]
		if !math.IsNaN(m5p) && !math.IsNaN(m10p) && !math.IsNaN(m20p) {
			if m5 > m10 && m10 > m20v && lastC > m20v && m5 > m5p && m10 > m10p && m20v > m20p {
				add("ma", Tag{
					ID: "ma_bull", Name: "多头排列", Tone: ToneUp, Group: "趋势",
					Why: "MA5(" + fmt2(m5) + ")>MA10(" + fmt2(m10) + ")>MA20(" + fmt2(m20v) + "),收盘在 MA20 上方且三线近 5 日向上。",
					How: "多头排列时回踩 MA10/MA20 不破,常被当作趋势延续的观察点。",
				})
			} else if m5 < m10 && m10 < m20v && lastC < m20v && m5 < m5p && m10 < m10p && m20v < m20p {
				add("ma", Tag{
					ID: "ma_bear", Name: "空头排列", Tone: ToneDown, Group: "趋势",
					Why: "MA5(" + fmt2(m5) + ")<MA10(" + fmt2(m10) + ")<MA20(" + fmt2(m20v) + "),收盘在 MA20 下方且三线近 5 日向下。",
					How: "空头排列时反弹到 MA10/MA20 附近容易受压。",
				})
			}
		}
	}

	// MACD 金叉 / 死叉(近 3 根,先命中者优先)
	for ago := 0; ago < macdLookback; ago++ {
		i := last - ago
		if i < 1 {
			break
		}
		if dif[i-1] <= dea[i-1] && dif[i] > dea[i] {
			dayNote := "今日"
			if ago > 0 {
				dayNote = itoa(ago) + " 个交易日前"
			}
			add("macd", Tag{
				ID: crossID("macd", "gold", ago), Name: crossName("MACD", "金叉", ago), Tone: ToneUp, Group: "动量",
				Why: "DIF(" + fmt2(dif[i]) + ")在 " + dayNote + "上穿 DEA(" + fmt2(dea[i]) + ")。",
				How: "零轴上方的金叉更有参考价值;横盘时容易是假信号。",
			})
			break
		}
		if dif[i-1] >= dea[i-1] && dif[i] < dea[i] {
			dayNote := "今日"
			if ago > 0 {
				dayNote = itoa(ago) + " 个交易日前"
			}
			add("macd", Tag{
				ID: crossID("macd", "dead", ago), Name: crossName("MACD", "死叉", ago), Tone: ToneDown, Group: "动量",
				Why: "DIF(" + fmt2(dif[i]) + ")在 " + dayNote + "下穿 DEA(" + fmt2(dea[i]) + ")。",
				How: "零轴下方的死叉说明空头动能更强;结合成交量确认。",
			})
			break
		}
	}

	// KDJ 金叉 / 死叉(近 3 根,与超买超卖可同时出现)
	for ago := 0; ago < macdLookback; ago++ {
		i := last - ago
		if i < 1 {
			break
		}
		if k[i-1] <= kd[i-1] && k[i] > kd[i] {
			dayNote := "今日"
			if ago > 0 {
				dayNote = itoa(ago) + " 个交易日前"
			}
			add("kdj", Tag{
				ID: crossID("kdj", "gold", ago), Name: crossName("KDJ", "金叉", ago), Tone: ToneUp, Group: "动量",
				Why: "K(" + fmt1(k[i]) + ")在 " + dayNote + "上穿 D(" + fmt1(kd[i]) + ")。",
				How: "低位(K<30)的金叉更有参考价值;高位金叉容易钝化。",
			})
			break
		}
		if k[i-1] >= kd[i-1] && k[i] < kd[i] {
			dayNote := "今日"
			if ago > 0 {
				dayNote = itoa(ago) + " 个交易日前"
			}
			add("kdj", Tag{
				ID: crossID("kdj", "dead", ago), Name: crossName("KDJ", "死叉", ago), Tone: ToneDown, Group: "动量",
				Why: "K(" + fmt1(k[i]) + ")在 " + dayNote + "下穿 D(" + fmt1(kd[i]) + ")。",
				How: "高位(K>70)的死叉更值得警惕;低位死叉往往是下跌末段。",
			})
			break
		}
	}

	// 均线金叉 / 死叉 MA5 与 MA10(近 3 根)
	for ago := 0; ago < macdLookback; ago++ {
		i := last - ago
		if i < 1 {
			break
		}
		if math.IsNaN(ma5[i-1]) || math.IsNaN(ma10[i-1]) || math.IsNaN(ma5[i]) || math.IsNaN(ma10[i]) {
			continue
		}
		if ma5[i-1] <= ma10[i-1] && ma5[i] > ma10[i] {
			dayNote := "今日"
			if ago > 0 {
				dayNote = itoa(ago) + " 个交易日前"
			}
			add("macross", Tag{
				ID: crossID("macross", "gold", ago), Name: crossName("均线", "金叉", ago), Tone: ToneUp, Group: "趋势",
				Why: "MA5(" + fmt2(ma5[i]) + ")在 " + dayNote + "上穿 MA10(" + fmt2(ma10[i]) + ")。",
				How: "短期均线上穿中期均线说明短线转强;震荡市里假信号多。",
			})
			break
		}
		if ma5[i-1] >= ma10[i-1] && ma5[i] < ma10[i] {
			dayNote := "今日"
			if ago > 0 {
				dayNote = itoa(ago) + " 个交易日前"
			}
			add("macross", Tag{
				ID: crossID("macross", "dead", ago), Name: crossName("均线", "死叉", ago), Tone: ToneDown, Group: "趋势",
				Why: "MA5(" + fmt2(ma5[i]) + ")在 " + dayNote + "下穿 MA10(" + fmt2(ma10[i]) + ")。",
				How: "短线转弱的提示,要结合 MA20 位置判断。",
			})
			break
		}
	}

	// KDJ 超买 / 超卖(互斥)
	if k[last] > kdjOverK && j[last] > kdjOverJ {
		add("kdj", Tag{
			ID: "kdj_over", Name: "KDJ超买", Tone: ToneDown, Group: "动量",
			Why: "K " + fmt1(k[last]) + "、J " + fmt1(j[last]) + " 处于超买区。",
			How: "超买是风险提示而不是卖出信号,强势股可能钝化。",
		})
	} else if k[last] < kdjUnderK {
		add("kdj", Tag{
			ID: "kdj_under", Name: "KDJ超卖", Tone: ToneUp, Group: "动量",
			Why: "K " + fmt1(k[last]) + " 低于 20,处于超卖区。",
			How: "超卖后需要看到止跌(如放量阳线)再考虑。",
		})
	}

	// RSI
	if rsi[last] > rsiOver {
		add("rsi", Tag{
			ID: "rsi_over", Name: "RSI超买", Tone: ToneDown, Group: "动量",
			Why: "RSI(14) = " + fmt1(rsi[last]) + ",高于 70。",
			How: "连续在 70 上方运行属于强势特征。",
		})
	} else if rsi[last] < rsiUnder {
		add("rsi", Tag{
			ID: "rsi_under", Name: "RSI超卖", Tone: ToneUp, Group: "动量",
			Why: "RSI(14) = " + fmt1(rsi[last]) + ",低于 30。",
			How: "下跌趋势中 RSI 可以长期低于 30。",
		})
	}

	// BOLL
	if !math.IsNaN(bu[last]) {
		if lastC > bu[last] {
			add("boll", Tag{
				ID: "boll_up", Name: "破布林上轨", Tone: ToneUp, Group: "形态",
				Why: "收盘价 " + fmt2(lastC) + " 高于上轨 " + fmt2(bu[last]) + "。",
				How: "突破上轨伴随放量属于强势;缩量突破容易回落。",
			})
		} else if lastC < bl[last] {
			add("boll", Tag{
				ID: "boll_dn", Name: "破布林下轨", Tone: ToneDown, Group: "形态",
				Why: "收盘价 " + fmt2(lastC) + " 低于下轨 " + fmt2(bl[last]) + "。",
				How: "跌破下轨是极端偏弱,但也可能出现反弹。",
			})
		}
	}

	// 站上 / 跌破 MA20
	for k := 0; k < ma20Lookback; k++ {
		i := last - k
		if i < 1 || math.IsNaN(ma20[i]) || math.IsNaN(ma20[i-1]) {
			continue
		}
		if closes[i-1] < ma20[i-1] && closes[i] > ma20[i] {
			add("ma20", Tag{
				ID: ma20ID("up", k), Name: ma20Name("站上", k), Tone: ToneUp, Group: "趋势",
				Why: ma20CrossWhy("上穿", k, ma20[i]),
				How: "站上后能连续 2–3 天不跌回,有效性更高。",
			})
			break
		}
		if closes[i-1] > ma20[i-1] && closes[i] < ma20[i] {
			add("ma20", Tag{
				ID: ma20ID("dn", k), Name: ma20Name("跌破", k), Tone: ToneDown, Group: "趋势",
				Why: ma20CrossWhy("下穿", k, ma20[i]),
				How: "跌破后反抽无力,趋势才算转弱。",
			})
			break
		}
	}

	// 放量 / 缩量
	if n >= volCompareDays+1 {
		var sum float64
		for i := n - volCompareDays - 1; i < n-1; i++ {
			sum += bars[i].Volume
		}
		v5 := sum / float64(volCompareDays)
		if v5 > 0 {
			vr := bars[last].Volume / v5
			if vr > volHighRatio {
				upDay := bars[last].Close >= bars[last].Open
				name, tone := "放量下跌", ToneDown
				if upDay {
					name, tone = "放量上涨", ToneUp
				}
				add("vol", Tag{
					ID: "vol_up", Name: name, Tone: tone, Group: "量能",
					Why: "今日成交量是前 5 日均量的 " + fmt2(vr) + " 倍。",
					How: "放量上涨更健康;放量下跌/放量滞涨要小心。",
				})
			} else if vr < volLowRatio {
				add("vol", Tag{
					ID: "vol_dn", Name: "缩量", Tone: ToneFlat, Group: "量能",
					Why: "今日成交量仅为前 5 日均量的 " + fmt2(vr) + " 倍。",
					How: "缩量上涨说明追涨意愿不足;缩量回调往往是良性调整。",
				})
			}
		}
	}

	// 新高 / 新低
	if tag := evalHighLow(closes, lastC); tag != nil {
		add("high", *tag)
	}

	// 涨跌停(外部)
	if o.LimitUp {
		chg := pctChg(bars, last)
		add("limit", Tag{
			ID: "zt", Name: "涨停", Tone: ToneUp, Group: "事件",
			Why: "今日涨幅 " + fmt2(chg) + "%,触及涨停价。",
			How: "看封单量与是否反复打开(炸板)判断强弱。",
		})
	} else if o.LimitDown {
		chg := pctChg(bars, last)
		add("limit", Tag{
			ID: "dt", Name: "跌停", Tone: ToneDown, Group: "事件",
			Why: "今日跌幅 " + fmt2(math.Abs(chg)) + "%,触及跌停价。",
			How: "跌停封单越大越难打开,慎抢反弹。",
		})
	}

	// 连阳 / 连阴
	st, sd := countStreak(bars)
	if st >= streakMin {
		add("streak", Tag{
			ID: "streak_up", Name: itoa(st) + "连阳", Tone: ToneUp, Group: "形态",
			Why: "最近连续 " + itoa(st) + " 个交易日收阳线(收盘≥开盘)。",
			How: "连阳之后的缩量整理更稳;长上影线是减速信号。",
		})
	} else if sd >= streakMin {
		add("streak", Tag{
			ID: "streak_dn", Name: itoa(sd) + "连阴", Tone: ToneDown, Group: "形态",
			Why: "最近连续 " + itoa(sd) + " 个交易日收阴线。",
			How: "连阴后关注是否出现放量止跌阳线。",
		})
	}

	if o.OnLHB {
		add("lhb", Tag{
			ID: "lhb", Name: "龙虎榜", Tone: ToneWarn, Group: "事件",
			Why: "近 5 个交易日登上龙虎榜。",
			How: "在「龙虎榜」页点开可以看买卖席位明细。",
		})
	}

	_ = o.ST // 预留 ST 涨跌幅口径,涨跌停由 Limit* 传入

	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].prio != cands[j].prio {
			return cands[i].prio < cands[j].prio
		}
		return cands[i].seq < cands[j].seq
	})

	out := make([]Tag, len(cands))
	for i, c := range cands {
		out[i] = c.Tag
	}
	if o.Max > 0 && len(out) > o.Max {
		out = out[:o.Max]
	}
	return out
}

func rulePriority(rule string) int {
	switch rule {
	case "limit":
		return 0
	case "lhb":
		return 1
	case "vol":
		return 2
	case "macd", "kdj", "macross":
		return 3
	case "ma":
		return 4
	case "ma20", "high":
		return 5
	case "boll":
		return 6
	case "rsi":
		return 7
	case "streak":
		return 8
	case "trend":
		return 9
	default:
		return 9
	}
}

func evalHighLow(closes []float64, lastC float64) *Tag {
	n := len(closes)
	start60 := max(0, n-win60)
	start250 := max(0, n-win250)
	hi60, lo60 := maxIn(closes[start60:n]), minIn(closes[start60:n])
	hi250, lo250 := maxIn(closes[start250:n]), minIn(closes[start250:n])

	const eps = 1e-9
	if n >= win250 && lastC >= hi250-eps {
		return &Tag{ID: "h250", Name: "250日新高", Tone: ToneUp, Group: "形态",
			Why: "收盘价创近 250 个交易日(约 1 年)新高。", How: "创新高意味着上方没有套牢盘,但需要成交量配合。"}
	}
	if lastC >= hi60-eps && n >= win60 {
		return &Tag{ID: "h60", Name: "60日新高", Tone: ToneUp, Group: "形态",
			Why: "收盘价创近 60 个交易日(约 3 个月)新高。", How: "突破前期平台后回踩确认,是常见的观察点。"}
	}
	if n >= win250 && lastC <= lo250+eps {
		return &Tag{ID: "l250", Name: "250日新低", Tone: ToneDown, Group: "形态",
			Why: "收盘价创近 250 个交易日新低。", How: "创新低说明趋势仍在向下,抄底需要等待企稳信号。"}
	}
	if lastC <= lo60+eps && n >= win60 {
		return &Tag{ID: "l60", Name: "60日新低", Tone: ToneDown, Group: "形态",
			Why: "收盘价创近 60 个交易日新低。", How: "短周期新低需结合大盘与基本面,不宜盲目抄底。"}
	}
	return nil
}

func countStreak(bars []data.KLineBar) (up, down int) {
	for i := len(bars) - 1; i > 0; i-- {
		if bars[i].Close >= bars[i].Open {
			up++
		} else {
			break
		}
	}
	for i := len(bars) - 1; i > 0; i-- {
		if bars[i].Close < bars[i].Open {
			down++
		} else {
			break
		}
	}
	return up, down
}

func pctChg(bars []data.KLineBar, i int) float64 {
	if i < 1 {
		return 0
	}
	prev := bars[i-1].Close
	if prev == 0 {
		return 0
	}
	return (bars[i].Close/prev - 1) * 100
}

func maxIn(a []float64) float64 {
	m := math.Inf(-1)
	for _, v := range a {
		m = math.Max(m, v)
	}
	return m
}

func minIn(a []float64) float64 {
	m := math.Inf(1)
	for _, v := range a {
		m = math.Min(m, v)
	}
	return m
}

func crossID(rule, kind string, daysAgo int) string {
	if daysAgo == 0 {
		return rule + "_" + kind
	}
	return rule + "_" + kind + "_" + itoa(daysAgo)
}

func crossName(prefix, cn string, daysAgo int) string {
	if daysAgo == 0 {
		return prefix + cn
	}
	return prefix + cn + "(" + itoa(daysAgo) + "日前)"
}

func ma20ID(kind string, daysAgo int) string {
	if daysAgo == 0 {
		return "ma20_" + kind
	}
	return "ma20_" + kind + "_" + itoa(daysAgo)
}

func ma20Name(verb string, daysAgo int) string {
	if daysAgo == 0 {
		if verb == "站上" {
			return "站上20日线"
		}
		return "跌破20日线"
	}
	return verb + "20日线"
}

func ma20CrossWhy(cross string, daysAgo int, ma float64) string {
	when := "今日"
	if daysAgo > 0 {
		when = itoa(daysAgo) + " 个交易日前"
	}
	return "收盘价在 " + when + cross + " MA20(" + fmt2(ma) + ")。"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

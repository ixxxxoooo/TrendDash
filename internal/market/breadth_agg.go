package market

// binIndex 涨跌分布档(不含涨跌停专用档的判定顺序由 aggregate 处理)。
func binIndex(pct float64) int {
	switch {
	case pct < -7:
		return 1
	case pct < -5:
		return 2
	case pct < -3:
		return 3
	case pct < -1:
		return 4
	case pct < 0:
		return 5
	case pct == 0:
		return 6
	case pct <= 1:
		return 7
	case pct <= 3:
		return 8
	case pct <= 5:
		return 9
	case pct <= 7:
		return 10
	default:
		return 11
	}
}

// AggregateBreadth 由全市场行统计广度(纯函数,便于单测)。
func AggregateBreadth(rows []quoteLite) Breadth {
	var b Breadth
	boardIdx := map[BoardKind]int{}
	for i := BoardSHMain; i <= BoardBJ; i++ {
		b.Boards = append(b.Boards, BoardStats{Kind: BoardKind(i)})
		boardIdx[BoardKind(i)] = len(b.Boards) - 1
	}

	for _, q := range rows {
		if isSuspended(q.Trade, q.Volume, q.Pct) {
			b.Suspended++
			continue
		}
		b.Total++

		lu := isLimitUp(q.Sym, q.Name, q.Prev, q.Trade, q.Pct)
		ld := isLimitDown(q.Sym, q.Name, q.Prev, q.Trade, q.Pct)

		if lu {
			b.LimitUp++
			b.Histogram[12]++
			b.Up++
		} else if ld {
			b.LimitDown++
			b.Histogram[0]++
			b.Down++
		} else if q.Pct > 0 {
			b.Up++
			b.Histogram[binIndex(q.Pct)]++
		} else if q.Pct < 0 {
			b.Down++
			b.Histogram[binIndex(q.Pct)]++
		} else {
			b.Flat++
			b.Histogram[6]++
		}

		idx := boardIdx[q.Board]
		bs := &b.Boards[idx]
		bs.Total++
		bs.Amount += yuanToYi(q.AmountY)
		if lu || (!ld && q.Pct > 0) {
			bs.Up++
		} else if ld || q.Pct < 0 {
			bs.Down++
		} else {
			bs.Flat++
		}
	}
	return b
}

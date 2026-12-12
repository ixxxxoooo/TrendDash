package intraday

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// ParseFiveDay 解析腾讯 5 日分时 JSON。
func ParseFiveDay(body []byte, sym data.Symbol) (FiveDay, error) {
	if sym.IsFuture() {
		return FiveDay{}, data.ErrUnsupported
	}
	var root map[string]any
	if err := json.Unmarshal(body, &root); err != nil {
		return FiveDay{}, &data.InvalidDataError{Reason: "5日分时结构"}
	}
	dataNode, _ := root["data"].(map[string]any)
	node, _ := dataNode[sym.Full()].(map[string]any)
	if node == nil {
		return FiveDay{}, &data.InvalidDataError{Reason: "5日分时为空"}
	}
	rawDays, _ := node["data"].([]any)
	if len(rawDays) == 0 {
		return FiveDay{}, &data.InvalidDataError{Reason: "5日分时为空"}
	}
	qtPrev := 0.0
	if qt, ok := node["qt"].(map[string]any); ok {
		if arr, ok := qt[sym.Full()].([]any); ok && len(arr) > 4 {
			qtPrev, _ = parseDouble(arr[4])
		}
	}
	isIndex := sym.Kind() == data.KindIndex

	days := make([]DayMinutes, 0, len(rawDays))
	var prevDayAmount float64
	// 接口日期降序,先按原顺序解析再反转为升序。
	for i := len(rawDays) - 1; i >= 0; i-- {
		item, _ := rawDays[i].(map[string]any)
		if item == nil {
			continue
		}
		date, _ := item["date"].(string)
		if date == "" {
			continue
		}
		lineAny, _ := item["data"].([]any)
		lines := make([]string, 0, len(lineAny))
		for _, ln := range lineAny {
			if s, ok := ln.(string); ok && s != "" {
				lines = append(lines, s)
			}
		}
		prevClose := parsePrevClose(item, qtPrev, days, i == 0)
		auction, bars, dayAmount, err := parseDayLines(lines, date, isIndex, prevClose, prevDayAmount)
		if err != nil {
			return FiveDay{}, err
		}
		if len(bars) == 0 && auction == nil {
			continue
		}
		days = append(days, DayMinutes{Date: date, PrevClose: prevClose, Bars: bars, Auction: auction})
		prevDayAmount = dayAmount
	}
	if len(days) == 0 {
		return FiveDay{}, &data.InvalidDataError{Reason: "5日分时为空"}
	}
	return FiveDay{Symbol: sym, Days: days, Source: data.ProviderTencent}, nil
}

func parsePrevClose(item map[string]any, qtPrev float64, ascDays []DayMinutes, isNewest bool) float64 {
	if p, ok := item["prec"].(string); ok {
		if v, err := strconv.ParseFloat(strings.TrimSpace(p), 64); err == nil && v > 0 {
			return v
		}
	}
	if v, ok := parseDouble(item["prec"]); ok && v > 0 {
		return v
	}
	if len(ascDays) > 0 {
		if last, ok := lastBarPrice(ascDays[len(ascDays)-1].Bars); ok {
			return last
		}
	}
	if isNewest && qtPrev > 0 {
		return qtPrev
	}
	return 0
}

func lastBarPrice(bars []data.MinuteBar) (float64, bool) {
	if len(bars) == 0 {
		return 0, false
	}
	p := bars[len(bars)-1].Price
	return p, p > 0
}

func parseDayLines(lines []string, date string, isIndex bool, prevClose, prevDayAmount float64) (*Auction, []data.MinuteBar, float64, error) {
	var auction *Auction
	var bars []data.MinuteBar
	lastCum := 0.0
	lastAmt := 0.0
	dayAmount := 0.0

	for _, line := range lines {
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}
		hhmm, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		price, _ := strconv.ParseFloat(parts[1], 64)
		if price <= 0 {
			continue
		}
		cum, _ := strconv.ParseFloat(parts[2], 64)
		if cum == 0 {
			cum = lastCum
		}
		var amount float64
		if len(parts) >= 4 {
			amount, _ = strconv.ParseFloat(parts[3], 64)
		}
		if amount == 0 && lastAmt > 0 && cum == lastCum {
			amount = lastAmt
		}

		if hhmm == 930 {
			vol := cum
			amt := amount
			gap := 0.0
			if prevClose > 0 {
				gap = (price - prevClose) / prevClose * 100
			}
			ratio := 0.0
			if prevDayAmount > 0 && amt > 0 {
				ratio = amt / prevDayAmount * 100
			}
			auction = &Auction{
				Date: date, Open: price, Volume: vol, Amount: amt,
				GapPct: gap, Ratio: ratio,
			}
			lastCum = cum
			lastAmt = amt
			dayAmount = amt
			var avg *float64
			if !isIndex && vol > 0 && amt > 0 {
				a := amt / (vol * 100)
				avg = &a
			}
			bars = append(bars, data.MinuteBar{Index: 0, Price: price, Volume: 0, AvgPrice: avg})
			continue
		}

		idx, ok := data.AShareMinuteIndex(hhmm/100, hhmm%100)
		if !ok {
			continue
		}
		vol := cum - lastCum
		if vol < 0 {
			vol = 0
		}
		if cum > lastCum {
			lastCum = cum
		}
		if amount > lastAmt {
			lastAmt = amount
			dayAmount = amount
		}
		var avg *float64
		if !isIndex && amount > 0 && cum > 0 {
			a := amount / (cum * 100)
			avg = &a
		}
		if len(bars) > 0 && bars[len(bars)-1].Index == idx {
			bars = bars[:len(bars)-1]
		}
		bars = append(bars, data.MinuteBar{Index: idx, Price: price, Volume: vol, AvgPrice: avg})
	}
	return auction, bars, dayAmount, nil
}

func parseDouble(v any) (float64, bool) {
	if v == nil {
		return 0, false
	}
	switch x := v.(type) {
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return 0, false
		}
		return x, true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	case string:
		s := strings.TrimSpace(x)
		if s == "" || s == "-" {
			return 0, false
		}
		f, err := strconv.ParseFloat(s, 64)
		return f, err == nil
	default:
		return 0, false
	}
}

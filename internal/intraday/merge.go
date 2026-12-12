package intraday

import "github.com/ixxxxoooo/TrendDash/internal/data"

// Merge 用当日分时替换 FiveDay 中同一天,或在末尾补充(腾讯 5 日接口当日可能略滞后)。
func (f FiveDay) Merge(today data.MinuteSeries) FiveDay {
	if today.Date == "" || len(today.Bars) == 0 {
		return f
	}
	day := DayMinutes{
		Date:      today.Date,
		PrevClose: today.PrevClose,
		Bars:      append([]data.MinuteBar(nil), today.Bars...),
	}
	if day.PrevClose <= 0 {
		if p, ok := today.LastPrice(); ok {
			day.PrevClose = p
		}
	}
	out := f
	out.Symbol = today.Symbol
	if out.Source == "" {
		out.Source = today.Source
	}
	for i := range out.Days {
		if out.Days[i].Date == today.Date {
			auc := out.Days[i].Auction
			out.Days[i] = day
			out.Days[i].Auction = auc
			return out
		}
	}
	if len(out.Days) == 0 {
		out.Days = []DayMinutes{day}
		return out
	}
	last := out.Days[len(out.Days)-1].Date
	if today.Date > last {
		out.Days = append(out.Days, day)
		if len(out.Days) > 5 {
			out.Days = out.Days[len(out.Days)-5:]
		}
	} else {
		out.Days[len(out.Days)-1] = day
	}
	return out
}

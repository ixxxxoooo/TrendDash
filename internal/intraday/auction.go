package intraday

import (
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

// Point 集合竞价过程采样点(虚拟匹配价/量)。
type Point struct {
	T      time.Time // 精确到秒
	Price  float64
	Volume float64
}

const (
	auctionStartMinute = 9*60 + 15
	auctionEndMinute   = 9*60 + 25
	auctionEndSecond   = 30
)

// InAuctionWindow 是否处于 A 股集合竞价采样窗口(东八区 09:15–09:25,含 09:25:30)。
func InAuctionWindow(t time.Time) bool {
	l := chinatime.In(t)
	mod := chinatime.MinuteOfDay(l)
	if mod < auctionStartMinute || mod > auctionEndMinute {
		return false
	}
	if mod == auctionEndMinute && l.Second() > auctionEndSecond {
		return false
	}
	return true
}

// ResultCurve 将本机过程采样与官方撮合结果拼成曲线:过程点升序,末尾补 09:25 官方结果(若有)。
func ResultCurve(fd DayMinutes, pts []Point) []Point {
	out := make([]Point, 0, len(pts)+1)
	for _, p := range pts {
		if p.Price <= 0 {
			continue
		}
		out = append(out, p)
	}
	if fd.Auction == nil || fd.Auction.Open <= 0 {
		return out
	}
	if t, ok := chinatime.ParseCompact(fd.Date + "092500"); ok {
		end := Point{T: t, Price: fd.Auction.Open, Volume: fd.Auction.Volume}
		if n := len(out); n == 0 || !out[n-1].T.Equal(end.T) {
			out = append(out, end)
		}
	}
	return out
}

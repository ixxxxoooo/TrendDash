package intraday

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

func tradingMorning(t *testing.T, y int, m time.Month, d, hour, min, sec int) time.Time {
	t.Helper()
	return chinatime.Date(y, m, d, hour, min, sec)
}

func TestInAuctionWindow(t *testing.T) {
	t1 := tradingMorning(t, 2026, 12, 11, 9, 16, 0)
	if !InAuctionWindow(t1) {
		t.Fatal("应在窗口内")
	}
	t2 := tradingMorning(t, 2026, 12, 11, 9, 25, 31)
	if InAuctionWindow(t2) {
		t.Fatal("09:25:31 应排除")
	}
	t3 := tradingMorning(t, 2026, 12, 11, 9, 25, 30)
	if !InAuctionWindow(t3) {
		t.Fatal("09:25:30 应收")
	}
	t4 := tradingMorning(t, 2026, 12, 13, 9, 20, 0) // 周日,窗口仅看时刻
	if !InAuctionWindow(t4) {
		t.Fatal("周末 9:20 仍属时刻窗口,是否落盘由 Recorder 判交易日")
	}
}

func TestRecorder往返与去重(t *testing.T) {
	dir := t.TempDir()
	now := tradingMorning(t, 2026, 12, 11, 9, 20, 0)
	r := NewRecorder(dir, func() time.Time { return now })
	sym := mustSym(t, "sh600519")
	ts := tradingMorning(t, 2026, 12, 11, 9, 16, 10)
	if !r.Add(sym, ts, 100, 50) {
		t.Fatal("应记录")
	}
	if r.Add(sym, ts, 101, 51) {
		t.Fatal("同秒应去重")
	}
	if r.Add(sym, tradingMorning(t, 2026, 12, 11, 9, 30, 0), 1, 1) {
		t.Fatal("竞价后不应记")
	}
	if err := r.Flush(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, auctionSubdir, "20261211.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	r2 := NewRecorder(dir, func() time.Time { return now })
	pts := r2.Day(sym, "20261211")
	if len(pts) != 1 || pts[0].Price != 100 {
		t.Fatalf("%+v", pts)
	}
}

func TestRecorder清理五日(t *testing.T) {
	dir := t.TempDir()
	aucDir := filepath.Join(dir, auctionSubdir)
	if err := os.MkdirAll(aucDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"20261101.json", "20261102.json", "20261103.json", "20261104.json", "20261105.json", "20261106.json", "20261107.json"} {
		if err := os.WriteFile(filepath.Join(aucDir, d), []byte(`{"points":{}}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// 2026-12-11 为周四,往前 5 个交易日应保留 12-11,10,09,08,05(周末跳过)
	now := tradingMorning(t, 2026, 12, 11, 10, 0, 0)
	r := NewRecorder(dir, func() time.Time { return now })
	if err := r.Flush(); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(aucDir)
	if len(entries) > 6 {
		t.Fatalf("应清理老文件,剩余 %d", len(entries))
	}
}

func TestRecorder并发(t *testing.T) {
	dir := t.TempDir()
	now := tradingMorning(t, 2026, 12, 11, 9, 20, 0)
	r := NewRecorder(dir, func() time.Time { return now })
	sym := mustSym(t, "sh600519")
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ts := tradingMorning(t, 2026, 12, 11, 9, 16, i%10)
			r.Add(sym, ts, float64(100+i), float64(i))
		}(i)
	}
	wg.Wait()
	if err := r.Flush(); err != nil {
		t.Fatal(err)
	}
	pts := r.Day(sym, "20261211")
	if len(pts) == 0 {
		t.Fatal("应有数据")
	}
}

func TestResultCurve(t *testing.T) {
	fd := DayMinutes{
		Date:    "20261211",
		Auction: &Auction{Open: 10, Volume: 100},
	}
	pts := []Point{{T: tradingMorning(t, 2026, 12, 11, 9, 16, 0), Price: 9.8, Volume: 50}}
	curve := ResultCurve(fd, pts)
	if len(curve) != 2 || curve[1].Price != 10 || curve[1].Volume != 100 {
		t.Fatalf("%+v", curve)
	}
}

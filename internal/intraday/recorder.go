package intraday

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

const auctionSubdir = "auction"

type dayFile struct {
	Points map[string][]Point `json:"points"` // key: sym.Full()
}

// Recorder 盘前集合竞价过程本机采样写入器。
type Recorder struct {
	dir   string
	now   func() time.Time
	clock core.TradingClock

	mu    sync.Mutex
	dirty map[string]bool // yyyyMMdd
	cache map[string]dayFile
}

// NewRecorder 创建采样器;数据存 <dir>/auction/<yyyyMMdd>.json,每文件最多保留最近 5 个交易日并自动清理。
func NewRecorder(dir string, now func() time.Time) *Recorder {
	if now == nil {
		now = func() time.Time { return time.Now() }
	}
	return &Recorder{
		dir:   dir,
		now:   now,
		clock: core.NewTradingClock(),
		dirty: make(map[string]bool),
		cache: make(map[string]dayFile),
	}
}

// Add 在竞价窗口内记录一点;同一秒同标的去重。返回是否写入。
func (r *Recorder) Add(sym data.Symbol, t time.Time, price, volume float64) bool {
	if sym.IsFuture() || price <= 0 {
		return false
	}
	t = chinatime.In(t).Truncate(time.Second)
	if !r.clock.IsTradingDay(t) || !InAuctionWindow(t) {
		return false
	}
	date := chinatime.StripDash(chinatime.DayString(t))
	key := sym.Full()
	pt := Point{T: t, Price: price, Volume: volume}

	r.mu.Lock()
	defer r.mu.Unlock()
	df := r.loadDayLocked(date)
	list := df.Points[key]
	if n := len(list); n > 0 && list[n-1].T.Equal(t) {
		return false
	}
	list = append(list, pt)
	df.Points[key] = list
	r.cache[date] = df
	r.dirty[date] = true
	return true
}

// Day 返回某交易日某标的的采样点(升序)。
func (r *Recorder) Day(sym data.Symbol, date string) []Point {
	r.mu.Lock()
	defer r.mu.Unlock()
	df := r.loadDayLocked(date)
	list := df.Points[sym.Full()]
	out := append([]Point(nil), list...)
	sort.Slice(out, func(i, j int) bool { return out[i].T.Before(out[j].T) })
	return out
}

// Flush 将脏数据原子落盘并清理过期文件。
func (r *Recorder) Flush() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := os.MkdirAll(filepath.Join(r.dir, auctionSubdir), 0o755); err != nil {
		return err
	}
	for date := range r.dirty {
		if err := r.writeDayLocked(date); err != nil {
			return err
		}
	}
	r.dirty = make(map[string]bool)
	if err := r.cleanupLocked(); err != nil {
		return err
	}
	return nil
}

func (r *Recorder) loadDayLocked(date string) dayFile {
	if df, ok := r.cache[date]; ok {
		if df.Points == nil {
			df.Points = make(map[string][]Point)
		}
		return df
	}
	path := r.dayPath(date)
	raw, err := os.ReadFile(path)
	if err != nil {
		return dayFile{Points: make(map[string][]Point)}
	}
	var df dayFile
	if err := json.Unmarshal(raw, &df); err != nil || df.Points == nil {
		return dayFile{Points: make(map[string][]Point)}
	}
	r.cache[date] = df
	return df
}

func (r *Recorder) writeDayLocked(date string) error {
	df := r.cache[date]
	if len(df.Points) == 0 {
		return nil
	}
	raw, err := json.Marshal(df)
	if err != nil {
		return err
	}
	dir := filepath.Join(r.dir, auctionSubdir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(dir, date+".json.tmp")
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, r.dayPath(date))
}

func (r *Recorder) dayPath(date string) string {
	return filepath.Join(r.dir, auctionSubdir, date+".json")
}

func (r *Recorder) cleanupLocked() error {
	dir := filepath.Join(r.dir, auctionSubdir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	keep := keepAuctionDates(r.now(), 5)
	for _, ent := range entries {
		if ent.IsDir() || filepath.Ext(ent.Name()) != ".json" {
			continue
		}
		date := ent.Name()[:len(ent.Name())-len(".json")]
		if keep[date] {
			continue
		}
		if err := os.Remove(filepath.Join(dir, ent.Name())); err != nil && !os.IsNotExist(err) {
			return err
		}
		delete(r.cache, date)
	}
	return nil
}

func keepAuctionDates(now time.Time, n int) map[string]bool {
	clock := core.NewTradingClock()
	out := make(map[string]bool)
	t := chinatime.In(now)
	for scanned := 0; len(out) < n && scanned < 30; scanned++ {
		if clock.IsTradingDay(t) {
			out[chinatime.StripDash(chinatime.DayString(t))] = true
		}
		t = t.AddDate(0, 0, -1)
	}
	return out
}

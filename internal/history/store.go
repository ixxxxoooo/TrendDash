package history

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

const storeVersion = 1

type dayStore struct {
	Dates      []string
	Open       []float64
	High       []float64
	Low        []float64
	Close      []float64
	Volume     []float64
	Factor     []float64
	Source     data.ProviderID
	UpdatedAt  time.Time
	LastIncrAt time.Time
	SyncedDay  string // 收盘后已完成增量的交易日 yyyy-MM-dd
}

type periodStore struct {
	Dates  []string
	Open   []float64
	High   []float64
	Low    []float64
	Close  []float64
	Volume []float64
	Amount []float64
	Adjust string
	Source string
}

type diskRecord struct {
	V       int                    `json:"v"`
	Sym     string                 `json:"sym"`
	Mode    string                 `json:"mode"` // daily | merged
	Daily   *diskDaily             `json:"daily,omitempty"`
	Periods map[string]periodStore `json:"periods,omitempty"`
}

type diskDaily struct {
	Dates      []string        `json:"d"`
	O          []float64       `json:"o"`
	H          []float64       `json:"h"`
	L          []float64       `json:"l"`
	C          []float64       `json:"c"`
	V          []float64       `json:"v"`
	F          []float64       `json:"f"`
	Source     data.ProviderID `json:"src"`
	UpdatedAt  time.Time       `json:"uat"`
	LastIncrAt time.Time       `json:"iat"`
	SyncedDay  string          `json:"sdy"`
}

type memCache struct {
	mu      sync.RWMutex
	daily   map[string]*dayStore
	periods map[string]map[data.KLinePeriod]*periodStore
}

func newMemCache() *memCache {
	return &memCache{
		daily:   make(map[string]*dayStore),
		periods: make(map[string]map[data.KLinePeriod]*periodStore),
	}
}

func safeFilename(sym data.Symbol) string {
	full := sym.Full()
	full = strings.ReplaceAll(full, ".", "_")
	full = strings.ReplaceAll(full, "/", "_")
	return full
}

func (s *Service) filePath(sym data.Symbol) string {
	return filepath.Join(s.dir, "history", safeFilename(sym)+".json.gz")
}

func loadDisk(path string) (*diskRecord, error) {
	dataBytes, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	gr, err := gzip.NewReader(bytes.NewReader(dataBytes))
	if err != nil {
		backupCorrupt(path)
		return nil, err
	}
	raw, err := io.ReadAll(gr)
	_ = gr.Close()
	if err != nil {
		backupCorrupt(path)
		return nil, err
	}
	var rec diskRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		backupCorrupt(path)
		return nil, err
	}
	return &rec, nil
}

func backupCorrupt(path string) {
	_ = os.Rename(path, path+".corrupt")
}

func saveDisk(path string, rec *diskRecord) error {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	enc, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if _, err := zw.Write(enc); err != nil {
		_ = zw.Close()
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	ok := false
	defer func() {
		tmp.Close()
		if !ok {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	ok = true
	return os.Rename(tmpPath, path)
}

func dailyFromDisk(d *diskDaily) *dayStore {
	if d == nil {
		return nil
	}
	return &dayStore{
		Dates: d.Dates, Open: d.O, High: d.H, Low: d.L, Close: d.C, Volume: d.V, Factor: d.F,
		Source: d.Source, UpdatedAt: d.UpdatedAt, LastIncrAt: d.LastIncrAt, SyncedDay: d.SyncedDay,
	}
}

func dailyToDisk(d *dayStore) *diskDaily {
	if d == nil {
		return nil
	}
	return &diskDaily{
		Dates: d.Dates, O: d.Open, H: d.High, L: d.Low, C: d.Close, V: d.Volume, F: d.Factor,
		Source: d.Source, UpdatedAt: d.UpdatedAt, LastIncrAt: d.LastIncrAt, SyncedDay: d.SyncedDay,
	}
}

func (s *Service) loadLocal(sym data.Symbol) (*dayStore, map[data.KLinePeriod]*periodStore) {
	key := sym.Full()
	s.cache.mu.RLock()
	if d, ok := s.cache.daily[key]; ok {
		pm := s.cache.periods[key]
		s.cache.mu.RUnlock()
		return cloneDay(d), clonePeriods(pm)
	}
	s.cache.mu.RUnlock()

	rec, err := loadDisk(s.filePath(sym))
	if err != nil || rec == nil {
		return nil, nil
	}
	var day *dayStore
	periods := make(map[data.KLinePeriod]*periodStore)
	if rec.Mode == "daily" || rec.Daily != nil {
		day = dailyFromDisk(rec.Daily)
	}
	if rec.Periods != nil {
		for k, p := range rec.Periods {
			periods[data.KLinePeriod(k)] = &p
		}
	}
	s.cache.mu.Lock()
	if day != nil {
		s.cache.daily[key] = cloneDay(day)
	}
	if len(periods) > 0 {
		s.cache.periods[key] = clonePeriods(periods)
	}
	s.cache.mu.Unlock()
	return day, periods
}

func cloneDay(d *dayStore) *dayStore {
	if d == nil {
		return nil
	}
	cp := *d
	cp.Dates = append([]string(nil), d.Dates...)
	cp.Open = append([]float64(nil), d.Open...)
	cp.High = append([]float64(nil), d.High...)
	cp.Low = append([]float64(nil), d.Low...)
	cp.Close = append([]float64(nil), d.Close...)
	cp.Volume = append([]float64(nil), d.Volume...)
	cp.Factor = append([]float64(nil), d.Factor...)
	return &cp
}

func clonePeriods(m map[data.KLinePeriod]*periodStore) map[data.KLinePeriod]*periodStore {
	if m == nil {
		return nil
	}
	out := make(map[data.KLinePeriod]*periodStore, len(m))
	for k, v := range m {
		if v == nil {
			continue
		}
		cp := *v
		cp.Dates = append([]string(nil), v.Dates...)
		cp.Open = append([]float64(nil), v.Open...)
		cp.High = append([]float64(nil), v.High...)
		cp.Low = append([]float64(nil), v.Low...)
		cp.Close = append([]float64(nil), v.Close...)
		cp.Volume = append([]float64(nil), v.Volume...)
		cp.Amount = append([]float64(nil), v.Amount...)
		out[k] = &cp
	}
	return out
}

func (s *Service) persistDaily(sym data.Symbol, d *dayStore) error {
	if d == nil {
		return nil
	}
	d.UpdatedAt = s.now()
	path := s.filePath(sym)
	rec, _ := loadDisk(path)
	if rec == nil {
		rec = &diskRecord{V: storeVersion, Sym: sym.Full(), Mode: "daily"}
	}
	rec.Mode = "daily"
	rec.Daily = dailyToDisk(d)
	if err := saveDisk(path, rec); err != nil {
		return err
	}
	s.cache.mu.Lock()
	s.cache.daily[sym.Full()] = cloneDay(d)
	s.cache.mu.Unlock()
	return nil
}

func (s *Service) persistPeriod(sym data.Symbol, period data.KLinePeriod, p *periodStore) error {
	path := s.filePath(sym)
	rec, _ := loadDisk(path)
	if rec == nil {
		rec = &diskRecord{V: storeVersion, Sym: sym.Full(), Mode: "merged"}
	}
	if rec.Periods == nil {
		rec.Periods = make(map[string]periodStore)
	}
	rec.Mode = "merged"
	rec.Periods[string(period)] = *p
	if err := saveDisk(path, rec); err != nil {
		return err
	}
	s.cache.mu.Lock()
	pm := s.cache.periods[sym.Full()]
	if pm == nil {
		pm = make(map[data.KLinePeriod]*periodStore)
		s.cache.periods[sym.Full()] = pm
	}
	cp := *p
	pm[period] = &cp
	s.cache.mu.Unlock()
	return nil
}

func periodFromBars(bars []data.KLineBar, src data.ProviderID, adj data.KLineAdjust) *periodStore {
	ps := &periodStore{Adjust: string(adj), Source: string(src)}
	for _, b := range bars {
		ps.Dates = append(ps.Dates, b.Date)
		ps.Open = append(ps.Open, b.Open)
		ps.High = append(ps.High, b.High)
		ps.Low = append(ps.Low, b.Low)
		ps.Close = append(ps.Close, b.Close)
		ps.Volume = append(ps.Volume, b.Volume)
		ps.Amount = append(ps.Amount, b.Amount)
	}
	return ps
}

func (ps *periodStore) toBars() []data.KLineBar {
	n := len(ps.Dates)
	out := make([]data.KLineBar, n)
	for i := 0; i < n; i++ {
		out[i] = data.KLineBar{
			Date: ps.Dates[i], Open: ps.Open[i], High: ps.High[i], Low: ps.Low[i],
			Close: ps.Close[i], Volume: ps.Volume[i], Amount: ps.Amount[i],
		}
	}
	return out
}

func (s *Service) fileBytes(sym data.Symbol) int64 {
	st, err := os.Stat(s.filePath(sym))
	if err != nil {
		return 0
	}
	return st.Size()
}

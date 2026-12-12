package news

import (
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	defaultRetention = 72 * time.Hour
	defaultMaxItems  = 3000
	dedupTimeWindow  = 5 * time.Minute
)

type storeFile struct {
	ReadAt time.Time `json:"read_at"`
	Items  []Item    `json:"items"`
}

// Store 本地快讯存储。
type Store struct {
	path      string
	now       func() time.Time
	retention time.Duration
	maxItems  int

	mu     sync.RWMutex
	readAt time.Time
	items  []Item
	subs   []func()
}

// NewStore 打开或创建 JSON 存储;retention/maxItems 为 0 时用默认 3 天 / 3000 条。
func NewStore(path string, now func() time.Time, retention time.Duration, maxItems int) (*Store, error) {
	if now == nil {
		now = time.Now
	}
	if retention <= 0 {
		retention = defaultRetention
	}
	if maxItems <= 0 {
		maxItems = defaultMaxItems
	}
	s := &Store{
		path:      path,
		now:       now,
		retention: retention,
		maxItems:  maxItems,
	}
	var file storeFile
	exists, err := loadJSONFile(path, &file)
	if err != nil {
		return s, nil // 损坏已备份,从空库开始
	}
	if exists {
		s.readAt = file.ReadAt
		s.items = file.Items
		s.pruneLocked()
	}
	return s, nil
}

// Merge 合并条目:按 ID 去重;跨源相似合并;返回真正新增的条目。
func (s *Store) Merge(incoming []Item) (added []Item) {
	if len(incoming) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, it := range incoming {
		it.Sources = uniqueSources(it.Sources)
		if it.ID == "" {
			continue
		}
		if idx := s.indexByID(it.ID); idx >= 0 {
			s.items[idx] = s.mergeItem(s.items[idx], it)
			continue
		}
		if idx := s.indexByFuzzy(it); idx >= 0 {
			merged := s.mergeCrossSource(s.items[idx], it)
			if merged.ID != s.items[idx].ID {
				// 保留已有 ID
				merged.ID = s.items[idx].ID
			}
			s.items[idx] = merged
			continue
		}
		s.items = append(s.items, it)
		added = append(added, it)
	}
	s.sortLocked()
	s.pruneLocked()
	s.persistLocked()
	s.notifyLocked()
	return added
}

func (s *Store) mergeItem(old, neu Item) Item {
	out := old
	out.Sources = mergeSourceLists(old.Sources, neu.Sources)
	out.Level = maxLevel(old.Level, neu.Level)
	t, c, _ := pickPreferredBody(old, neu)
	out.Title, out.Content = t, c
	out.Stocks = mergeStockLists(old.Stocks, neu.Stocks)
	if old.URL == "" {
		out.URL = neu.URL
	}
	return out
}

func (s *Store) mergeCrossSource(old, neu Item) Item {
	out := old
	out.Sources = mergeSourceLists(old.Sources, neu.Sources)
	out.Level = maxLevel(old.Level, neu.Level)
	t, c, _ := pickPreferredBody(old, neu)
	out.Title, out.Content = t, c
	out.Stocks = mergeStockLists(old.Stocks, neu.Stocks)
	if out.Time.Before(neu.Time) {
		out.Time = neu.Time
	}
	if old.URL == "" {
		out.URL = neu.URL
	}
	return out
}

func (s *Store) indexByID(id string) int {
	for i := range s.items {
		if s.items[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) indexByFuzzy(it Item) int {
	key := normalizeDedupKey(it.Title, it.Content)
	if key == "" {
		return -1
	}
	for i := range s.items {
		o := s.items[i]
		if normalizeDedupKey(o.Title, o.Content) != key {
			continue
		}
		dt := o.Time.Sub(it.Time)
		if dt < 0 {
			dt = -dt
		}
		if dt <= dedupTimeWindow {
			return i
		}
	}
	return -1
}

func (s *Store) sortLocked() {
	sort.Slice(s.items, func(i, j int) bool {
		return s.items[i].Time.After(s.items[j].Time)
	})
}

func (s *Store) pruneLocked() {
	cutoff := s.now().Add(-s.retention)
	n := 0
	for _, it := range s.items {
		if !it.Time.Before(cutoff) {
			s.items[n] = it
			n++
		}
	}
	s.items = s.items[:n]
	if len(s.items) > s.maxItems {
		s.items = s.items[:s.maxItems]
	}
}

func (s *Store) persistLocked() {
	_ = saveJSONFile(s.path, storeFile{ReadAt: s.readAt, Items: s.items})
}

// List 按筛选条件返回,最新在前。
func (s *Store) List(f Filter) []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	srcSet := sourceSet(f.Sources)
	stockSet := stringSet(f.OnlyStocks)
	q := strings.TrimSpace(strings.ToLower(f.Query))
	var out []Item
	for _, it := range s.items {
		if f.MinLevel > 0 && it.Level < f.MinLevel {
			continue
		}
		if len(srcSet) > 0 && !itemHasSource(it, srcSet) {
			continue
		}
		if len(stockSet) > 0 && !itemHasStock(it, stockSet) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(it.Title+" "+it.Content), q) {
			continue
		}
		out = append(out, it)
		if f.Limit > 0 && len(out) >= f.Limit {
			break
		}
	}
	return slices.Clone(out)
}

// Unread 未读条数(read 游标之后)。
func (s *Store) Unread() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.readAt.IsZero() {
		return len(s.items)
	}
	n := 0
	for _, it := range s.items {
		if it.Time.After(s.readAt) {
			n++
		}
	}
	return n
}

// MarkAllRead 将全部标为已读并落盘游标。
func (s *Store) MarkAllRead() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.items) == 0 {
		s.readAt = s.now()
	} else {
		s.readAt = s.items[0].Time
	}
	s.persistLocked()
	s.notifyLocked()
}

// IsNew 条目时间是否晚于已读游标。
func (s *Store) IsNew(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.itemByID(id)
	if !ok {
		return false
	}
	if s.readAt.IsZero() {
		return true
	}
	return it.Time.After(s.readAt)
}

func (s *Store) itemByID(id string) (Item, bool) {
	for _, it := range s.items {
		if it.ID == id {
			return it, true
		}
	}
	return Item{}, false
}

// Subscribe 订阅变更;返回取消函数。
func (s *Store) Subscribe(fn func()) (cancel func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subs = append(s.subs, fn)
	i := len(s.subs) - 1
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if i < len(s.subs) && s.subs[i] != nil {
			s.subs[i] = nil
		}
	}
}

func (s *Store) notifyLocked() {
	for _, fn := range s.subs {
		if fn != nil {
			fn()
		}
	}
}

func uniqueSources(src []SourceID) []SourceID {
	return mergeSourceLists(nil, src)
}

func sourceSet(src []SourceID) map[SourceID]bool {
	if len(src) == 0 {
		return nil
	}
	m := make(map[SourceID]bool, len(src))
	for _, s := range src {
		m[s] = true
	}
	return m
}

func stringSet(ss []string) map[string]bool {
	if len(ss) == 0 {
		return nil
	}
	m := make(map[string]bool, len(ss))
	for _, s := range ss {
		m[s] = true
	}
	return m
}

func itemHasSource(it Item, set map[SourceID]bool) bool {
	for _, s := range it.Sources {
		if set[s] {
			return true
		}
	}
	return false
}

func itemHasStock(it Item, set map[string]bool) bool {
	for _, s := range it.Stocks {
		if set[s] {
			return true
		}
	}
	return false
}

package core

import (
	"context"
	"strings"
	"sync"
	"unicode"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// Searcher 搜索联想(带结果缓存)。
type Searcher struct {
	router data.Router
	mu     sync.Mutex
	cache  map[string][]data.SearchResult
}

// NewSearcher 创建搜索器。
func NewSearcher(router data.Router) *Searcher {
	return &Searcher{router: router, cache: make(map[string][]data.SearchResult)}
}

// Search 同时查 A 股与期货(含本地目录),合并去重排序。
// 全部失败且无本地结果时返回 error;部分失败返回已得结果。
func (s *Searcher) Search(ctx context.Context, keyword string) ([]data.SearchResult, error) {
	key := strings.TrimSpace(keyword)
	if key == "" {
		return nil, nil
	}
	lower := strings.ToLower(key)
	s.mu.Lock()
	if cached, ok := s.cache[lower]; ok {
		out := append([]data.SearchResult(nil), cached...)
		s.mu.Unlock()
		return out, nil
	}
	s.mu.Unlock()

	skipFutures := len(key) >= 5 && asciiDigitsOnly(key)
	type outcome struct {
		list []data.SearchResult
		err  error
	}
	stockCh := make(chan outcome, 1)
	futCh := make(chan outcome, 1)
	go func() {
		r, err := s.router.Search(ctx, key)
		if err != nil {
			stockCh <- outcome{err: err}
			return
		}
		stockCh <- outcome{list: r.Value}
	}()
	go func() {
		if skipFutures {
			futCh <- outcome{list: nil}
			return
		}
		r, err := s.router.SearchFutures(ctx, key)
		if err != nil {
			futCh <- outcome{err: err}
			return
		}
		futCh <- outcome{list: r.Value}
	}()
	stock := <-stockCh
	future := <-futCh

	local := []data.SearchResult(nil)
	if !skipFutures {
		local = data.SearchFuturesCatalog(key)
	}
	failures := 0
	if stock.err != nil {
		failures++
	}
	if future.err != nil {
		failures++
	}
	if failures == 2 && len(local) == 0 {
		return nil, stock.err
	}
	var merged []data.SearchResult
	futures := RankResults(append(append([]data.SearchResult(nil), local...), future.list...), key)
	stocks := RankResults(stock.list, key)
	if len(local) == 0 {
		merged = append(stocks, futures...)
	} else {
		merged = append(futures, stocks...)
	}
	seen := make(map[string]struct{})
	var unique []data.SearchResult
	for _, r := range merged {
		f := r.Symbol.Full()
		if _, ok := seen[f]; ok {
			continue
		}
		seen[f] = struct{}{}
		unique = append(unique, r)
	}
	s.mu.Lock()
	s.cache[lower] = append([]data.SearchResult(nil), unique...)
	s.mu.Unlock()
	if failures > 0 && len(unique) == 0 {
		return nil, stock.err
	}
	return unique, nil
}

func asciiDigitsOnly(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII || !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// RankResults 结果去重与排序(纯函数)。
func RankResults(results []data.SearchResult, query string) []data.SearchResult {
	key := strings.TrimSpace(query)
	upper := strings.ToUpper(key)
	seen := make(map[string]struct{})
	type item struct {
		r     data.SearchResult
		w     int
		order int
	}
	var list []item
	for i, r := range results {
		f := r.Symbol.Full()
		if _, ok := seen[f]; ok {
			continue
		}
		seen[f] = struct{}{}
		w := 3
		dc := r.Symbol.DisplayCode()
		if strings.EqualFold(dc, key) {
			w = 0
		} else if strings.HasPrefix(r.Name, key) || strings.HasPrefix(strings.ToUpper(r.Pinyin), upper) {
			w = 1
		} else if strings.HasPrefix(strings.ToLower(dc), strings.ToLower(key)) {
			w = 2
		}
		list = append(list, item{r: r, w: w, order: i})
	}
	for i := 1; i < len(list); i++ {
		for j := i; j > 0; j-- {
			a, b := list[j-1], list[j]
			if a.w > b.w || (a.w == b.w && a.order > b.order) {
				list[j-1], list[j] = list[j], list[j-1]
			} else {
				break
			}
		}
	}
	out := make([]data.SearchResult, len(list))
	for i, it := range list {
		out[i] = it.r
	}
	return out
}

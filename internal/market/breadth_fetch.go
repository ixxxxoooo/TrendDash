package market

import (
	"context"
	"fmt"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

const (
	breadthPageSize    = 100
	breadthConcurrency = 6
	breadthMaxPages    = 80
	breadthMaxFail     = 3
)

func (c *sinaClient) fetchHQPage(ctx context.Context, page int) ([]hqRow, error) {
	q := url.Values{}
	q.Set("page", fmt.Sprintf("%d", page))
	q.Set("num", fmt.Sprintf("%d", breadthPageSize))
	q.Set("sort", "symbol")
	q.Set("asc", "1")
	q.Set("node", "hs_a")
	q.Set("_s_r_a", "page")
	u := sinaHQBase + "?" + q.Encode()
	var rows []hqRow
	if err := c.getJSON(ctx, u, sinaFinanceReferer, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func (c *sinaClient) discoverHQPages(ctx context.Context) (int, error) {
	lo, hi := 1, breadthMaxPages
	last := 0
	for lo <= hi {
		mid := (lo + hi) / 2
		rows, err := c.fetchHQPage(ctx, mid)
		if err != nil {
			return 0, err
		}
		if len(rows) > 0 {
			last = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if last == 0 {
		return 0, &data.InvalidDataError{Reason: "广度首页为空"}
	}
	// 末页不满说明总页数=last;满页则可能还有,线性探测尾部
	for p := last + 1; p <= last+3; p++ {
		rows, err := c.fetchHQPage(ctx, p)
		if err != nil {
			break
		}
		if len(rows) == 0 {
			break
		}
		last = p
	}
	return last, nil
}

func (c *sinaClient) fetchHQSnapshot(ctx context.Context, now time.Time) (Breadth, []quoteLite, error) {
	pages, err := c.discoverHQPages(ctx)
	if err != nil {
		return Breadth{}, nil, err
	}

	type pageRes struct {
		page int
		rows []hqRow
		err  error
	}

	sem := make(chan struct{}, breadthConcurrency)
	var wg sync.WaitGroup
	resCh := make(chan pageRes, pages)

	for p := 1; p <= pages; p++ {
		wg.Add(1)
		go func(page int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			var (
				rows []hqRow
				err  error
			)
			for attempt := 0; attempt < 3; attempt++ {
				rows, err = c.fetchHQPage(ctx, page)
				if err == nil {
					break
				}
				if ctx.Err() != nil {
					break
				}
				select { // 简单退避,避免对限流的接口连续猛敲
				case <-ctx.Done():
				case <-time.After(time.Duration(attempt+1) * 200 * time.Millisecond):
				}
			}
			resCh <- pageRes{page: page, rows: rows, err: err}
		}(p)
	}
	go func() {
		wg.Wait()
		close(resCh)
	}()

	all := make([][]hqRow, pages+1)
	var fails atomic.Int32
	for r := range resCh {
		if r.err != nil || len(r.rows) == 0 && r.page != pages {
			// 末页可不满;中间页空视为失败
			if r.err != nil || (len(r.rows) == 0 && r.page < pages) {
				fails.Add(1)
				continue
			}
		}
		if len(r.rows) > 0 {
			all[r.page] = r.rows
		}
	}
	if int(fails.Load()) > breadthMaxFail {
		return Breadth{}, nil, fmt.Errorf("%w: 失败页 %d", ErrBreadthIncomplete, fails.Load())
	}

	var merged []quoteLite
	for p := 1; p <= pages; p++ {
		if len(all[p]) == 0 {
			// 失败页数已在上面按 breadthMaxFail 把关:未超限时容忍缺页(统计略少几十只),不让单页抖动拖垮整个模块。
			continue
		}
		merged = append(merged, parseHQRows(all[p])...)
	}
	out := AggregateBreadth(merged)
	out.UpdatedAt = now
	return out, merged, nil
}

func (c *sinaClient) fetchBreadth(ctx context.Context, now time.Time) (Breadth, error) {
	b, _, err := c.fetchHQSnapshot(ctx, now)
	return b, err
}

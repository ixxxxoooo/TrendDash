package news

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// CLSEnabledDefault 财联社接口默认可用;签名失效时由上层关闭。
const CLSEnabledDefault = true

type fetcherBase struct {
	id     SourceID
	client data.HTTPClient
	now    func() time.Time
	kw     *KeywordMatcher
}

func (f *fetcherBase) ID() SourceID { return f.id }

type clsFetcher struct {
	fetcherBase
	enabled bool
}

func (f *clsFetcher) Fetch(ctx context.Context, since time.Time, limit int) ([]Item, error) {
	if !f.enabled {
		return nil, ErrSourceDisabled
	}
	rn := limit
	if rn <= 0 {
		rn = 20
	}
	if rn > 50 {
		rn = 50
	}
	last := f.now().Unix()
	url := clsRollURL(last, rn)
	body, err := f.client.Get(ctx, url, map[string]string{
		"Referer": "https://www.cls.cn/telegraph",
	})
	if err != nil {
		return nil, err
	}
	items, err := parseCLSBody(body, f.kw)
	if err != nil {
		return nil, err
	}
	return filterSince(items, since, limit), nil
}

type sinaFetcher struct{ fetcherBase }

func (f *sinaFetcher) Fetch(ctx context.Context, since time.Time, limit int) ([]Item, error) {
	n := limit
	if n <= 0 {
		n = 20
	}
	if n > 50 {
		n = 50
	}
	url := fmt.Sprintf(
		"https://zhibo.sina.com.cn/api/zhibo/feed?page=1&page_size=%d&zhibo_id=152&tag_id=0&dire=f&dpc=1&type=0",
		n,
	)
	body, err := f.client.Get(ctx, url, dataRefererSina())
	if err != nil {
		return nil, err
	}
	items, err := parseSinaBody(body, f.kw)
	if err != nil {
		return nil, err
	}
	return filterSince(items, since, limit), nil
}

type jqkaFetcher struct{ fetcherBase }

func (f *jqkaFetcher) Fetch(ctx context.Context, since time.Time, limit int) ([]Item, error) {
	n := limit
	if n <= 0 {
		n = 20
	}
	if n > 50 {
		n = 50
	}
	url := fmt.Sprintf(
		"https://news.10jqka.com.cn/tapp/news/push/stock/?page=1&tag=&track=website&pagesize=%d",
		n,
	)
	body, err := f.client.Get(ctx, url, map[string]string{
		"Referer": "https://news.10jqka.com.cn/realtimenews.html",
	})
	if err != nil {
		return nil, err
	}
	items, err := parseJQKABody(body, f.kw)
	if err != nil {
		return nil, err
	}
	return filterSince(items, since, limit), nil
}

type wscnFetcher struct{ fetcherBase }

func (f *wscnFetcher) Fetch(ctx context.Context, since time.Time, limit int) ([]Item, error) {
	n := limit
	if n <= 0 {
		n = 30
	}
	if n > 50 {
		n = 50
	}
	url := fmt.Sprintf(
		"https://api-one-wscn.awtmt.com/apiv1/content/lives?channel=global-channel&limit=%d",
		n,
	)
	body, err := f.client.Get(ctx, url, nil)
	if err != nil {
		return nil, err
	}
	items, err := parseWSCNBody(body, f.kw)
	if err != nil {
		return nil, err
	}
	return filterSince(items, since, limit), nil
}

func dataRefererSina() map[string]string {
	return map[string]string{"Referer": "https://finance.sina.com.cn"}
}

func filterSince(items []Item, since time.Time, limit int) []Item {
	if since.IsZero() {
		return capItems(items, limit)
	}
	var out []Item
	for _, it := range items {
		if it.Time.After(since) {
			out = append(out, it)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time.After(out[j].Time) })
	return capItems(out, limit)
}

func capItems(items []Item, limit int) []Item {
	if limit <= 0 || len(items) <= limit {
		return items
	}
	return items[:limit]
}

// NewFetchers 构造四个源的 Fetcher。
func NewFetchers(h data.HTTPClient, now func() time.Time) map[SourceID]Fetcher {
	if now == nil {
		now = time.Now
	}
	kw := NewKeywordMatcher(nil)
	base := func(id SourceID) fetcherBase {
		return fetcherBase{id: id, client: h, now: now, kw: kw}
	}
	return map[SourceID]Fetcher{
		SourceCLS:  &clsFetcher{fetcherBase: base(SourceCLS), enabled: CLSEnabledDefault},
		SourceSina: &sinaFetcher{fetcherBase: base(SourceSina)},
		SourceJQKA: &jqkaFetcher{fetcherBase: base(SourceJQKA)},
		SourceWSCN: &wscnFetcher{fetcherBase: base(SourceWSCN)},
	}
}

// ErrSourceDisabled 源被上层关闭。
var ErrSourceDisabled = errors.New("news: 数据源已关闭")

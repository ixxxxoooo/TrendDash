package lhb

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

const (
	recentDayTTL = 15 * time.Minute
)

// Client 龙虎榜 HTTP 客户端(内存缓存 + 请求去重)。
type Client struct {
	http data.HTTPClient
	now  func() time.Time

	mu       sync.RWMutex
	dayCache map[string]cachedDay
	detail   map[string]Entry
	dates    cachedDates
	flight   flightGroup

	jqkaRaw map[string]string // date -> html
}

type cachedDay struct {
	day    Day
	expiry time.Time // 零值表示不过期(历史日)
}

type cachedDates struct {
	list   []string
	expiry time.Time
}

// NewClient 构造客户端。http 通常为 data.NewNetHTTPClient。
func NewClient(h data.HTTPClient) *Client {
	return &Client{
		http:     h,
		now:      func() time.Time { return chinatime.In(time.Now()) },
		dayCache: make(map[string]cachedDay),
		detail:   make(map[string]Entry),
		jqkaRaw:  make(map[string]string),
	}
}

// Dates 返回最近若干有数据的交易日,降序(最多 10 个)。
func (c *Client) Dates(ctx context.Context) ([]string, error) {
	c.mu.RLock()
	if len(c.dates.list) > 0 && c.now().Before(c.dates.expiry) {
		out := append([]string(nil), c.dates.list...)
		c.mu.RUnlock()
		return out, nil
	}
	c.mu.RUnlock()

	v, err := c.flight.do("dates", func() (any, error) {
		cands := latestCandidateDates(c.now(), dateListSize)
		var found []string
		for _, d := range cands {
			if len(found) >= dateListSize {
				break
			}
			payload, err := c.loadDay(ctx, d)
			if err != nil || len(payload.day.Entries) == 0 {
				continue
			}
			found = append(found, d)
		}
		if len(found) == 0 {
			return nil, &data.InvalidDataError{Reason: "暂无龙虎榜数据"}
		}
		c.mu.Lock()
		c.dates = cachedDates{list: found, expiry: c.now().Add(recentDayTTL)}
		c.mu.Unlock()
		return found, nil
	})
	if err != nil {
		return nil, err
	}
	return append([]string(nil), v.([]string)...), nil
}

// Day 返回指定交易日上榜列表;date 为空时取最近一个有数据的交易日。
func (c *Client) Day(ctx context.Context, date string) (Day, error) {
	if strings.TrimSpace(date) == "" {
		dates, err := c.Dates(ctx)
		if err != nil {
			return Day{}, err
		}
		date = dates[0]
	}
	payload, err := c.loadDay(ctx, date)
	if err != nil {
		return Day{}, err
	}
	return payload.day, nil
}

// Detail 拉取买卖前五席位。code 支持 6 位或 full。
// 若同一交易日因不同原因多次上榜且未消歧,返回 *data.InvalidDataError。
func (c *Client) Detail(ctx context.Context, code, date string) (Entry, error) {
	return c.detailFor(ctx, code, date, "")
}

// DetailReason 与 Detail 相同,但可指定 reason 消歧(子串匹配)。
func (c *Client) DetailReason(ctx context.Context, code, date, reason string) (Entry, error) {
	return c.detailFor(ctx, code, date, reason)
}

func (c *Client) detailFor(ctx context.Context, code, date, reason string) (Entry, error) {
	code = normalizeCode(code)
	if code == "" {
		return Entry{}, &data.InvalidDataError{Reason: "股票代码无效"}
	}
	if date == "" {
		d, err := c.Day(ctx, "")
		if err != nil {
			return Entry{}, err
		}
		date = d.Date
	}
	base, err := c.pickEntry(ctx, date, code, reason)
	if err != nil {
		return Entry{}, err
	}
	key := detailCacheKey(base)
	if ent, ok := c.getDetailCache(key); ok {
		return ent, nil
	}
	v, err := c.flight.do("detail:"+key, func() (any, error) {
		ent := base
		if len(ent.Buyers) == 0 && len(ent.Sellers) == 0 {
			if ent.ListKind != "" && !strings.Contains(ent.ListKind, "_") {
				buyers, sellers, ferr := c.fetchSinaSeats(ctx, ent)
				if ferr == nil {
					ent.Buyers, ent.Sellers = buyers, sellers
					buy, sell := sumSeatBuy(buyers), sumSeatSell(sellers)
					if ent.BuyAmt == 0 {
						ent.BuyAmt = buy
					}
					if ent.SellAmt == 0 {
						ent.SellAmt = sell
					}
					if ent.NetBuy == 0 {
						ent.NetBuy = ent.BuyAmt - ent.SellAmt
					}
					ent.HasInstitution = seatsHaveInstitution(append(buyers, sellers...))
				} else {
					c.mu.RLock()
					raw := c.jqkaRaw[date]
					c.mu.RUnlock()
					if raw != "" {
						rid := ent.ListKind
						if rid == "" {
							rid = jqkaRIDForReason(raw, code, ent.Reason)
						}
						if buyers, sellers, b, s, n, ok := parseJqkaSeatsFromStockCont(raw, rid); ok {
							ent.Buyers, ent.Sellers = buyers, sellers
							ent.BuyAmt, ent.SellAmt, ent.NetBuy = b, s, n
							ent.HasInstitution = seatsHaveInstitution(append(buyers, sellers...))
						} else {
							return Entry{}, ferr
						}
					} else {
						return Entry{}, ferr
					}
				}
			} else {
				c.mu.RLock()
				raw := c.jqkaRaw[date]
				c.mu.RUnlock()
				rid := ent.ListKind
				if rid == "" {
					rid = jqkaRIDForReason(raw, code, ent.Reason)
				}
				if buyers, sellers, b, s, n, ok := parseJqkaSeatsFromStockCont(raw, rid); ok {
					ent.Buyers, ent.Sellers = buyers, sellers
					ent.BuyAmt, ent.SellAmt, ent.NetBuy = b, s, n
					ent.HasInstitution = seatsHaveInstitution(append(buyers, sellers...))
				}
			}
		}
		c.mu.Lock()
		c.detail[key] = ent
		c.mu.Unlock()
		return ent, nil
	})
	if err != nil {
		return Entry{}, err
	}
	return v.(Entry), nil
}

// Has 判断标的在指定交易日是否上榜;date 为空则检查最近 5 个有数据交易日。基于 Day 缓存,不单独打 HTTP。
func (c *Client) Has(ctx context.Context, full, date string) (bool, error) {
	code := normalizeCode(full)
	if code == "" {
		return false, &data.InvalidDataError{Reason: "股票代码无效"}
	}
	if date != "" {
		d, err := c.Day(ctx, date)
		if err != nil {
			return false, err
		}
		return dayHasCode(d, code), nil
	}
	dates, err := c.Dates(ctx)
	if err != nil {
		return false, err
	}
	limit := 5
	if len(dates) < limit {
		limit = len(dates)
	}
	for i := 0; i < limit; i++ {
		d, err := c.Day(ctx, dates[i])
		if err != nil {
			continue
		}
		if dayHasCode(d, code) {
			return true, nil
		}
	}
	return false, nil
}

func (c *Client) loadDay(ctx context.Context, date string) (dayPayload, error) {
	if ent, ok := c.getDayCache(date); ok {
		c.mu.RLock()
		raw := c.jqkaRaw[date]
		c.mu.RUnlock()
		return dayPayload{day: ent, jqkaRaw: raw}, nil
	}
	v, err := c.flight.do("day:"+date, func() (any, error) {
		payload, err := c.fetchDayRaw(ctx, date)
		if err != nil {
			return dayPayload{}, err
		}
		c.storeDay(date, payload)
		return payload, nil
	})
	if err != nil {
		return dayPayload{}, err
	}
	return v.(dayPayload), nil
}

func (c *Client) storeDay(date string, p dayPayload) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cd := cachedDay{day: p.day}
	if isRecentTradeDate(date, c.now()) {
		cd.expiry = c.now().Add(recentDayTTL)
	}
	c.dayCache[date] = cd
	if p.jqkaRaw != "" {
		c.jqkaRaw[date] = p.jqkaRaw
	}
}

func (c *Client) getDayCache(date string) (Day, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cd, ok := c.dayCache[date]
	if !ok {
		return Day{}, false
	}
	if !cd.expiry.IsZero() && c.now().After(cd.expiry) {
		return Day{}, false
	}
	return cd.day, true
}

func (c *Client) getDetailCache(key string) (Entry, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.detail[key]
	return e, ok
}

func (c *Client) pickEntry(ctx context.Context, date, code, reason string) (Entry, error) {
	d, err := c.Day(ctx, date)
	if err != nil {
		return Entry{}, err
	}
	var matches []Entry
	for _, e := range d.Entries {
		if e.Code != code {
			continue
		}
		if reason != "" && e.Reason != reason && !strings.Contains(e.Reason, reason) {
			continue
		}
		matches = append(matches, e)
	}
	if len(matches) == 0 {
		return Entry{}, &data.InvalidDataError{Reason: "未找到上榜记录"}
	}
	if len(matches) == 1 || reason != "" {
		return matches[0], nil
	}
	return Entry{}, &data.InvalidDataError{Reason: fmt.Sprintf("当日多条上榜记录,请指定 reason(共 %d 条)", len(matches))}
}

func detailCacheKey(e Entry) string {
	return e.Date + "|" + e.Code + "|" + e.ListKind + "|" + e.Reason
}

func dayHasCode(d Day, code string) bool {
	for _, e := range d.Entries {
		if e.Code == code {
			return true
		}
	}
	return false
}

func isRecentTradeDate(date string, now time.Time) bool {
	t, ok := chinatime.ParseCompact(strings.ReplaceAll(date, "-", ""))
	if !ok {
		return true
	}
	return chinatime.IsSameDay(t, now) || t.After(now.AddDate(0, 0, -7))
}

func jqkaRIDForReason(html, code, reason string) string {
	for _, m := range reJqkaStockCont.FindAllStringSubmatch(html, -1) {
		if m[1] != code {
			continue
		}
		if reason == "" || strings.Contains(jqkaTitleReason(m[3]), reason) {
			return m[2]
		}
	}
	return ""
}

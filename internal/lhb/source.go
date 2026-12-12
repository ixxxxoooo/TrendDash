package lhb

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

const (
	sourceSina = "sina"
	sourceJqka = "jqka"

	sinaDayURL  = "https://vip.stock.finance.sina.com.cn/q/go.php/vInvestConsult/kind/lhb/index.phtml"
	sinaSeatURL = "http://vip.stock.finance.sina.com.cn/q/api/jsonp.php/var%%20details=/InvestConsultService.getLHBComBSData?symbol=%s&tradedate=%s&type=%s"

	dateListSize = 10
)

var sinaHeaders = map[string]string{"Referer": "https://finance.sina.com.cn"}
var jqkaHeaders = map[string]string{"Referer": "https://data.10jqka.com.cn/market/lhbgg/"}

type dayPayload struct {
	day Day
	// jqkaRaw 备用源原始页,Detail 解析 seat 时可用。
	jqkaRaw string
}

func (c *Client) fetchDayRaw(ctx context.Context, date string) (dayPayload, error) {
	// 新浪
	body, err := c.http.Get(ctx, sinaDayURL+"?tradedate="+date, sinaHeaders)
	if err == nil {
		html := decodePage(body)
		entries, perr := parseSinaDayHTML(html, date)
		if perr == nil && len(entries) > 0 {
			jqkaHTML, _ := c.fetchJqkaReport(ctx, date)
			var enrich map[string]jqkaEnrich
			if jqkaHTML != "" {
				_, enrich, _ = parseJqkaReportHTML(jqkaHTML, date)
				entries = enrichSinaWithJqka(entries, enrich)
			}
			return dayPayload{
				day:     Day{Date: date, Entries: entries, Source: sourceSina},
				jqkaRaw: jqkaHTML,
			}, nil
		}
	}
	// 同花顺备用
	jqkaHTML, err := c.fetchJqkaReport(ctx, date)
	if err != nil {
		return dayPayload{}, err
	}
	entries, _, perr := parseJqkaReportHTML(jqkaHTML, date)
	if perr != nil {
		return dayPayload{}, perr
	}
	if len(entries) == 0 {
		return dayPayload{}, &data.InvalidDataError{Reason: "龙虎榜当日无数据"}
	}
	// 从 stockcont 拆出带 reason 的多条
	entries = jqkaExpandEntries(jqkaHTML, date, entries)
	return dayPayload{
		day:     Day{Date: date, Entries: entries, Source: sourceJqka},
		jqkaRaw: jqkaHTML,
	}, nil
}

func (c *Client) fetchJqkaReport(ctx context.Context, date string) (string, error) {
	body, err := c.http.Get(ctx, jqkaReportURL(date), jqkaHeaders)
	if err != nil {
		return "", err
	}
	return decodePage(body), nil
}

func jqkaExpandEntries(html, date string, base []Entry) []Entry {
	// 用 stockcont 生成更细条目(含 reason / rid)
	var out []Entry
	for _, m := range reJqkaStockCont.FindAllStringSubmatch(html, -1) {
		code, rid, title := m[1], m[2], strings.TrimSpace(m[3])
		reason := jqkaTitleReason(title)
		e := Entry{
			Date:     date,
			Code:     code,
			Full:     codeToFull(code),
			Reason:   reason,
			ListKind: rid,
		}
		if i := strings.Index(title, "("); i > 0 {
			e.Name = strings.TrimSpace(title[:i])
		}
		buyYi, _ := parseFloat(m[5])
		sellYi, _ := parseFloat(m[6])
		netYi, _ := parseFloat(m[7])
		e.BuyAmt = buyYi * 10000
		e.SellAmt = sellYi * 10000
		e.NetBuy = netYi * 10000
		if v, ok := parseWan(m[4]); ok {
			e.TurnoverAmount = v
		}
		buyers, sellers, _, _, _, ok := parseJqkaSeatsFromStockCont(html, rid)
		if ok {
			e.Buyers, e.Sellers = buyers, sellers
			e.HasInstitution = seatsHaveInstitution(append(buyers, sellers...))
		}
		out = append(out, e)
	}
	if len(out) > 0 {
		return out
	}
	for _, e := range base {
		e.Date = date
		out = append(out, e)
	}
	return out
}

func (c *Client) fetchSinaSeats(ctx context.Context, e Entry) ([]Seat, []Seat, error) {
	if e.ListKind == "" || e.Code == "" || e.Date == "" {
		return nil, nil, &data.InvalidDataError{Reason: "上榜类型缺失"}
	}
	url := fmt.Sprintf(sinaSeatURL, e.Code, e.Date, e.ListKind)
	body, err := c.http.Get(ctx, url, sinaHeaders)
	if err != nil {
		return nil, nil, err
	}
	return parseSinaSeatJSONP(body)
}

func latestCandidateDates(now time.Time, n int) []string {
	var days []string
	t := chinatime.In(now)
	// 当日 17:30 前通常未发布,优先从昨日开始找
	if t.Hour()*60+t.Minute() < 17*60+30 {
		t = t.AddDate(0, 0, -1)
	}
	for len(days) < n+20 {
		if !chinatime.IsWeekend(t) {
			days = append(days, chinatime.DayString(t))
		}
		t = t.AddDate(0, 0, -1)
		if t.Before(now.AddDate(0, -6, 0)) && len(days) >= n {
			break
		}
	}
	if len(days) > n+20 {
		days = days[:n+20]
	}
	return days
}

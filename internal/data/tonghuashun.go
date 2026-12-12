package data

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"sync"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

// ThsProvider 同花顺行情源(d.10jqka.com.cn):免 Cookie,只需 Referer。
// 作为「新数据源只需一个适配器」的范例,目前只接 A 股个股 / ETF 的实时报价,
// 在腾讯 / 新浪都失败或缺标的时作为后备;没有批量接口,所以每只标的一次请求(并发 6 路)。
type ThsProvider struct {
	UnsupportedProvider
	http HTTPClient
}

// NewThsProvider 构造同花顺数据源。
func NewThsProvider(http HTTPClient) *ThsProvider { return &ThsProvider{http: http} }

// ProviderThs 同花顺。
const ProviderThs ProviderID = "10jqka"

var thsReferer = map[string]string{"Referer": "http://stockpage.10jqka.com.cn/"}

func (p *ThsProvider) ID() ProviderID { return ProviderThs }

func (p *ThsProvider) Capabilities() map[Capability]bool {
	return map[Capability]bool{CapQuotes: true}
}

// CanServe 只服务沪深个股 / ETF(指数、期货、北交所的代码规则不同,暂不接)。
func (p *ThsProvider) CanServe(c Capability, sym *Symbol) bool {
	if c != CapQuotes {
		return false
	}
	if sym == nil {
		return true
	}
	return !sym.IsFuture() && (sym.Market == MarketSH || sym.Market == MarketSZ) && sym.Kind() != KindIndex
}

// thsMaxPerCall 单次最多取多少只(没有批量接口,超出的交给路由补查换源)。
const thsMaxPerCall = 40

func (p *ThsProvider) FetchQuotes(ctx context.Context, symbols []Symbol) ([]Quote, error) {
	var list []Symbol
	for _, s := range symbols {
		if p.CanServe(CapQuotes, &s) {
			list = append(list, s)
		}
	}
	if len(list) == 0 {
		return nil, nil
	}
	if len(list) > thsMaxPerCall {
		list = list[:thsMaxPerCall]
	}
	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		out     []Quote
		lastErr error
		sem     = make(chan struct{}, 6)
	)
	for _, sym := range list {
		wg.Add(1)
		sem <- struct{}{}
		go func(sym Symbol) {
			defer wg.Done()
			defer func() { <-sem }()
			body, err := p.http.Get(ctx, "http://d.10jqka.com.cn/v6/realhead/hs_"+sym.Code+"/last.js", thsReferer)
			var q Quote
			if err == nil {
				q, err = parseThsRealhead(body, sym)
			}
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				lastErr = err
				return
			}
			out = append(out, q)
		}(sym)
	}
	wg.Wait()
	if len(out) == 0 && lastErr != nil {
		return nil, lastErr
	}
	return out, nil
}

// parseThsRealhead 解析 quotebridge_v6_realhead_hs_xxx_last({...}) 。
// 字段编号:10 现价 / 6 昨收 / 7 开 / 8 高 / 9 低 / 13 成交量(股) / 19 成交额(元)。
func parseThsRealhead(body []byte, sym Symbol) (Quote, error) {
	text := string(body)
	i, j := strings.Index(text, "("), strings.LastIndex(text, ")")
	if i < 0 || j <= i {
		return Quote{}, &InvalidDataError{Reason: "同花顺响应格式异常"}
	}
	var payload struct {
		Items map[string]any `json:"items"`
	}
	if err := json.Unmarshal([]byte(text[i+1:j]), &payload); err != nil {
		return Quote{}, &InvalidDataError{Reason: "同花顺 JSON 解析失败"}
	}
	num := func(key string) float64 {
		switch v := payload.Items[key].(type) {
		case string:
			f, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
			return f
		case float64:
			return v
		}
		return 0
	}
	str := func(key string) string { s, _ := payload.Items[key].(string); return s }
	q := Quote{
		Symbol: sym, Name: str("name"),
		Price: num("10"), PrevClose: num("6"), Open: num("7"), High: num("8"), Low: num("9"),
		Volume: num("13") / 100, Amount: num("19"), Source: ProviderThs,
	}
	if ut := strings.Fields(str("updateTime")); len(ut) == 2 {
		if t, ok := chinatime.ParseDayTime(ut[0], ut[1]); ok {
			q.Time = t
		}
	}
	if !q.IsValid() || q.Price == 0 {
		return Quote{}, &InvalidDataError{Reason: "同花顺行情字段缺失"}
	}
	return q, nil
}

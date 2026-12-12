package market

import (
	"context"
	"encoding/json"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

var sinaFinanceReferer = map[string]string{"Referer": "https://finance.sina.com.cn"}

const (
	sinaHQBase    = "https://vip.stock.finance.sina.com.cn/quotes_service/api/json_v2.php/Market_Center.getHQNodeData"
	sinaMoneyBase = "https://money.finance.sina.com.cn/quotes_service/api/json_v2.php/"
)

type sinaClient struct {
	http data.HTTPClient
}

func (c *sinaClient) getJSON(ctx context.Context, url string, headers map[string]string, dst any) error {
	raw, err := c.http.Get(ctx, url, headers)
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		return data.ErrEmptyResponse
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return &data.InvalidDataError{Reason: "JSON: " + err.Error()}
	}
	return nil
}

func moneyURL(path, query string) string {
	return sinaMoneyBase + path + "?" + query
}

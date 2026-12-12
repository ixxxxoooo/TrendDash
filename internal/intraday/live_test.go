package intraday

import (
	"context"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

type liveHTTP struct{}

func (liveHTTP) Get(ctx context.Context, url string, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &data.HTTPStatusError{Code: resp.StatusCode}
	}
	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if len(buf) == 0 {
		return nil, data.ErrEmptyResponse
	}
	return buf, nil
}

func TestLiveFetchFiveDay(t *testing.T) {
	if os.Getenv("TRENDDASH_LIVE") != "1" {
		t.Skip("设置 TRENDDASH_LIVE=1 后运行")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	codes := []string{"sh600519", "sz300750", "sh510300", "sh000001", "bj920799"}
	for _, full := range codes {
		sym, ok := data.ParseSymbol(full)
		if !ok {
			t.Fatalf("代码 %s", full)
		}
		fd, err := FetchFiveDay(ctx, liveHTTP{}, sym)
		if err != nil {
			t.Fatalf("%s %v", full, err)
		}
		if len(fd.Days) < 1 || len(fd.Days) > 5 {
			t.Fatalf("%s days=%d", full, len(fd.Days))
		}
		last := fd.Days[len(fd.Days)-1]
		if last.PrevClose <= 0 || len(last.Bars) < 10 {
			t.Fatalf("%s %+v", full, last)
		}
		if last.Auction == nil || last.Auction.Open <= 0 || last.Auction.Volume <= 0 {
			t.Fatalf("%s 无竞价 %+v", full, last.Auction)
		}
		if sym.Market != data.MarketBJ && last.Auction.Amount <= 0 {
			t.Fatalf("%s 竞价额缺失 %+v", full, last.Auction)
		}
	}
}

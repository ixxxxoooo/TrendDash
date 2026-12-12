package gui

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/history"
	"github.com/ixxxxoooo/TrendDash/internal/intraday"
	"github.com/ixxxxoooo/TrendDash/internal/lhb"
	"github.com/ixxxxoooo/TrendDash/internal/market"
	"github.com/ixxxxoooo/TrendDash/internal/news"
)

// services 聚合所有「市场数据」类后端:全历史 K 线、5 日分时与竞价、快讯、龙虎榜、市场看板。
// 它们共用同一个 HTTP 客户端;持久化文件都放在 Env.Dir 下(为空则仅内存,用于测试)。
type services struct {
	HTTP         data.HTTPClient
	History      *history.Service
	Auction      *intraday.Recorder
	News         *news.Store
	NewsFetchers map[news.SourceID]news.Fetcher
	Poller       *news.Poller
	LHB          *lhb.Client
	Market       *market.Service
}

// errOffline 测试环境默认的 HTTP:任何请求都立即失败,保证用例不碰外网。
var errOffline = errors.New("offline")

type offlineHTTP struct{}

func (offlineHTTP) Get(context.Context, string, map[string]string) ([]byte, error) {
	return nil, errOffline
}

// newServices 构造所有后端服务。env.HTTP 为空时:有数据目录(真实运行)用真实网络,否则用离线实现。
func (m *Model) newServices(env Env) (*services, error) {
	h := env.HTTP
	if h == nil {
		if env.Dir != "" {
			h = data.NewNetHTTPClient(10 * time.Second)
		} else {
			h = offlineHTTP{}
		}
	}
	sv := &services{HTTP: h}
	sv.History = history.NewService(history.Options{Dir: env.Dir, HTTP: h, Now: env.Now})
	sv.Auction = intraday.NewRecorder(env.Dir, m.now)
	sv.LHB = lhb.NewClient(h)
	sv.Market = market.NewService(h, env.Now)
	sv.NewsFetchers = news.NewFetchers(h, m.now)

	newsPath := ""
	if env.Dir != "" {
		newsPath = filepath.Join(env.Dir, "news.json")
	}
	st, err := news.NewStore(newsPath, m.now, 72*time.Hour, 1500)
	if err != nil {
		return nil, err
	}
	sv.News = st
	return sv, nil
}

// FiveDay 拉取某标的最近 5 个交易日的分时(含每日集合竞价结果)。
func (m *Model) FiveDay(ctx context.Context, sym data.Symbol) (intraday.FiveDay, error) {
	return intraday.FetchFiveDay(ctx, m.svc.HTTP, sym)
}

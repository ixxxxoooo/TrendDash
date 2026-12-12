package gui

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/news"
)

func (m *Model) ensureNewsPoller() {
	if m.svc == nil || m.svc.Poller != nil {
		return
	}
	m.svc.Poller = news.NewPoller(
		m.svc.NewsFetchers,
		m.svc.News,
		m.newsMatcher,
		m.newsSourcesEnabled,
		m.now,
	)
	m.syncNewsSourceToggles()
}

func (m *Model) syncNewsSourceToggles() {
	if m.svc == nil || len(m.svc.NewsFetchers) == 0 {
		return
	}
	p := m.Prefs.Get()
	news.SetCLSEnabled(m.svc.NewsFetchers, slices.Contains(p.NewsSrcs, string(news.SourceCLS)))
}

func (m *Model) newsMatcher() *news.Matcher {
	var list []news.Target
	for _, it := range core.UniqueItems(m.Watch.Groups()) {
		list = append(list, news.Target{Full: it.Symbol.Full(), Name: it.Name})
	}
	return news.NewMatcher(list)
}

func (m *Model) newsSourcesEnabled() map[news.SourceID]bool {
	p := m.Prefs.Get()
	allow := make(map[string]bool, len(p.NewsSrcs))
	for _, s := range p.NewsSrcs {
		allow[s] = true
	}
	out := make(map[news.SourceID]bool, len(news.AllSources))
	for _, id := range news.AllSources {
		out[id] = allow[string(id)]
	}
	return out
}

func (m *Model) newsPollActive() bool {
	p := m.Prefs.Get()
	if m.newsUIViewVisible() {
		return true
	}
	return p.NewsAlert
}

func (m *Model) newsUIViewVisible() bool {
	if m.visible.Load() <= 0 {
		return false
	}
	if m.Settings.Peek() {
		return false
	}
	return m.View.Peek() == ViewNews
}

func (m *Model) startNewsPoll() {
	if m.svc == nil || m.svc.News == nil {
		return
	}
	m.ensureNewsPoller()
	ctx, cancel := context.WithCancel(context.Background())
	m.newsPollStop = cancel
	unsub := m.svc.News.Subscribe(func() {
		m.post(m.bumpNews)
	})
	m.unsub = append(m.unsub, unsub)
	go m.svc.Poller.Run(ctx, func() time.Duration {
		sec := m.Prefs.Get().NewsRefresh
		if sec <= 0 {
			sec = 30
		}
		return time.Duration(sec) * time.Second
	}, m.newsPollActive, func(added []news.Item) {
		m.post(func() {
			m.newsLastPoll.Set(m.now())
			m.onNewsAdded(added)
		})
	})
}

func (m *Model) stopNewsPoll() {
	if m.newsPollStop != nil {
		m.newsPollStop()
		m.newsPollStop = nil
	}
}

func (m *Model) onNewsAdded(added []news.Item) {
	if len(added) > 0 {
		now := m.now()
		deadline := now.Add(3 * time.Second)
		m.newsFreshMu.Lock()
		for _, it := range added {
			m.newsFresh[it.ID] = deadline
		}
		m.newsFreshMu.Unlock()
		m.bumpNews()
		m.deliverNewsNotifications(m.filterNewsNotify(added, now))
	}
}

func (m *Model) newsIsFresh(id string) bool {
	if m.svc.News.IsNew(id) {
		return true
	}
	now := m.now()
	m.newsFreshMu.Lock()
	defer m.newsFreshMu.Unlock()
	if exp, ok := m.newsFresh[id]; ok {
		if now.Before(exp) {
			return true
		}
		delete(m.newsFresh, id)
	}
	return false
}

func (m *Model) pruneNewsFresh() {
	now := m.now()
	m.newsFreshMu.Lock()
	defer m.newsFreshMu.Unlock()
	for id, exp := range m.newsFresh {
		if !now.Before(exp) {
			delete(m.newsFresh, id)
		}
	}
}

func newsNightQuiet(now time.Time) bool {
	h := chinatime.In(now).Hour()
	return h >= 23 || h < 7
}

func (m *Model) filterNewsNotify(added []news.Item, now time.Time) []news.Item {
	p := m.Prefs.Get()
	if !p.NewsAlert {
		return nil
	}
	pol := m.newsAlertPolicy(p)
	var out []news.Item
	for _, it := range added {
		if !pol.Wants(it) {
			continue
		}
		if p.NewsQuiet && newsNightQuiet(now) {
			if keywordHit(pol, it) {
				out = append(out, it)
				continue
			}
			min := pol.MinLevel
			if min == 0 {
				min = news.LevelImportant
			}
			if it.Level < min {
				continue
			}
		}
		out = append(out, it)
	}
	return out
}

func keywordHit(pol news.AlertPolicy, it news.Item) bool {
	text := it.Title + it.Content
	for _, kw := range pol.Keywords {
		kw = strings.TrimSpace(kw)
		if kw != "" && strings.Contains(text, kw) {
			return true
		}
	}
	return false
}

func (m *Model) newsAlertPolicy(p core.PrefsData) news.AlertPolicy {
	scope := news.AlertScope(p.NewsScope)
	if scope == "" {
		scope = news.ScopeImportant
	}
	src := make(map[news.SourceID]bool)
	for _, s := range p.NewsSrcs {
		src[news.SourceID(s)] = true
	}
	var kws []string
	for _, kw := range strings.FieldsFunc(p.NewsKeywords, func(r rune) bool {
		return r == ',' || r == '，' || r == ' ' || r == '\t'
	}) {
		kw = strings.TrimSpace(kw)
		if kw != "" {
			kws = append(kws, kw)
		}
	}
	return news.AlertPolicy{
		On:           p.NewsAlert,
		Scope:        scope,
		Sources:      src,
		MinLevel:     news.LevelImportant,
		MaxPerMinute: 3,
		Sound:        p.AlertSound,
		Keywords:     kws,
	}
}

func (m *Model) deliverNewsNotifications(added []news.Item) {
	if len(added) == 0 {
		return
	}
	p := m.Prefs.Get()
	pol := m.newsAlertPolicy(p)
	now := m.now()
	name := func(full string) string { return m.SymbolName(full) }
	for _, n := range news.PlanNotifications(pol, added, now, name) {
		m.deliver(Notice{ID: n.ID, Title: n.Title, Body: n.Body, Silent: n.Silent})
	}
}

// newsNotifyPlan 将新增条目规划为通知(测试断言用)。
func (m *Model) newsNotifyPlan(added []news.Item) []Notice {
	now := m.now()
	filtered := m.filterNewsNotify(added, now)
	pol := m.newsAlertPolicy(m.Prefs.Get())
	name := func(full string) string { return m.SymbolName(full) }
	var out []Notice
	for _, n := range news.PlanNotifications(pol, filtered, now, name) {
		out = append(out, Notice{ID: n.ID, Title: n.Title, Body: n.Body, Silent: n.Silent})
	}
	return out
}

func (m *Model) retryNewsPoll() {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_ = m.pollNewsOnce(ctx)
	}()
}

func (m *Model) watchStockSet() map[string]bool {
	set := make(map[string]bool)
	for _, it := range core.UniqueItems(m.Watch.Groups()) {
		set[it.Symbol.Full()] = true
	}
	return set
}

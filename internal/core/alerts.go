package core

import (
	"fmt"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 价格提醒:规则持久化到 alerts.json,行情刷新后由 Evaluate 判断是否触发。
// 触发只产生 AlertTrigger,真正的通知由应用层通过系统通知中心发出(不在应用内弹窗)。

// AlertKind 提醒条件类型。
type AlertKind string

const (
	AlertPriceGE AlertKind = "price_ge" // 价格 ≥
	AlertPriceLE AlertKind = "price_le" // 价格 ≤
	AlertPctGE   AlertKind = "pct_ge"   // 日涨幅 ≥ (%)
	AlertPctLE   AlertKind = "pct_le"   // 日跌幅 ≤ (%,负数)
)

// AllAlertKinds 条件类型的展示顺序。
var AllAlertKinds = []AlertKind{AlertPriceGE, AlertPriceLE, AlertPctGE, AlertPctLE}

// Title 条件的中文前缀。
func (k AlertKind) Title() string {
	switch k {
	case AlertPriceGE:
		return "价格 ≥"
	case AlertPriceLE:
		return "价格 ≤"
	case AlertPctGE:
		return "日涨幅 ≥"
	case AlertPctLE:
		return "日跌幅 ≤"
	}
	return string(k)
}

// AlertRepeat 触发后的行为。
type AlertRepeat string

const (
	AlertOnce  AlertRepeat = "once"  // 仅一次:触发后自动关闭
	AlertDaily AlertRepeat = "daily" // 每个交易日最多一次
)

// AlertRule 一条提醒规则。
type AlertRule struct {
	ID     string      `json:"id"`
	Symbol string      `json:"symbol"` // 标的完整代码,如 sh600519
	Kind   AlertKind   `json:"kind"`
	Value  float64     `json:"value"`
	Repeat AlertRepeat `json:"repeat"`
	On     bool        `json:"on"`
	// FiredDay 最近一次触发的日期(yyyy-MM-dd),每日提醒据此去重。
	FiredDay string `json:"firedDay,omitempty"`
}

// Describe 规则的中文描述,如「价格 ≥ 1600」「日跌幅 ≤ -2%」。
func (r AlertRule) Describe() string {
	v := strconv.FormatFloat(r.Value, 'f', -1, 64)
	if r.Kind == AlertPctGE || r.Kind == AlertPctLE {
		return fmt.Sprintf("%s %s%%", r.Kind.Title(), v)
	}
	return fmt.Sprintf("%s %s", r.Kind.Title(), v)
}

// matches 条件是否成立。
func (r AlertRule) matches(price, pct float64) bool {
	switch r.Kind {
	case AlertPriceGE:
		return price >= r.Value
	case AlertPriceLE:
		return price <= r.Value
	case AlertPctGE:
		return pct >= r.Value
	case AlertPctLE:
		return pct <= r.Value
	}
	return false
}

// AlertTrigger 一次触发:规则 + 触发时的现价与涨跌幅。
type AlertTrigger struct {
	Rule  AlertRule
	Price float64
	Pct   float64
}

type alertsFile struct {
	Rules []AlertRule `json:"rules"`
}

// AlertStore 提醒规则存储,并发安全。
type AlertStore struct {
	Hub
	mu    sync.Mutex
	path  string
	rules []AlertRule
}

// NewAlertStore 从 path 读取;path 为空表示仅内存(测试)。
func NewAlertStore(path string) (*AlertStore, error) {
	s := &AlertStore{path: path}
	var f alertsFile
	if exists, err := loadJSONFile(path, &f); err == nil && exists {
		s.rules = f.Rules
	}
	return s, nil
}

func (s *AlertStore) saveLocked() {
	saveJSONFile(s.path, alertsFile{Rules: s.rules})
}

// Rules 返回全部规则副本。
func (s *AlertStore) Rules() []AlertRule {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]AlertRule(nil), s.rules...)
}

// ForSymbol 某标的的规则。
func (s *AlertStore) ForSymbol(full string) []AlertRule {
	var out []AlertRule
	for _, r := range s.Rules() {
		if r.Symbol == full {
			out = append(out, r)
		}
	}
	return out
}

// HasActive 某标的是否有已开启的规则(列表上显示小铃铛)。
func (s *AlertStore) HasActive(full string) bool {
	for _, r := range s.Rules() {
		if r.Symbol == full && r.On {
			return true
		}
	}
	return false
}

// AnyActive 是否存在已开启的规则(决定后台是否需要持续轮询行情)。
func (s *AlertStore) AnyActive() bool {
	for _, r := range s.Rules() {
		if r.On {
			return true
		}
	}
	return false
}

// ActiveSymbols 有已开启规则的标的(完整代码,去重)。
func (s *AlertStore) ActiveSymbols() []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range s.Rules() {
		if r.On && !seen[r.Symbol] {
			seen[r.Symbol] = true
			out = append(out, r.Symbol)
		}
	}
	return out
}

// Add 新增规则;非法(价格 ≤ 0、数值非有限)返回 false。涨幅 / 跌幅阈值自动取正 / 负。
func (s *AlertStore) Add(full string, kind AlertKind, value float64, repeat AlertRepeat) (AlertRule, bool) {
	if math.IsNaN(value) || math.IsInf(value, 0) || full == "" {
		return AlertRule{}, false
	}
	switch kind {
	case AlertPriceGE, AlertPriceLE:
		if value <= 0 {
			return AlertRule{}, false
		}
	case AlertPctGE:
		value = math.Abs(value)
	case AlertPctLE:
		value = -math.Abs(value)
	default:
		return AlertRule{}, false
	}
	if repeat != AlertDaily {
		repeat = AlertOnce
	}
	r := AlertRule{ID: uuid.NewString(), Symbol: full, Kind: kind, Value: value, Repeat: repeat, On: true}
	s.mu.Lock()
	s.rules = append(s.rules, r)
	s.saveLocked()
	s.mu.Unlock()
	s.Notify()
	return r, true
}

// Remove 删除规则。
func (s *AlertStore) Remove(id string) {
	s.mu.Lock()
	for i, r := range s.rules {
		if r.ID == id {
			s.rules = append(s.rules[:i], s.rules[i+1:]...)
			s.saveLocked()
			break
		}
	}
	s.mu.Unlock()
	s.Notify()
}

// RemoveSymbol 标的被删除时清理它的全部规则。
func (s *AlertStore) RemoveSymbol(full string) {
	s.mu.Lock()
	kept := s.rules[:0]
	changed := false
	for _, r := range s.rules {
		if r.Symbol == full {
			changed = true
			continue
		}
		kept = append(kept, r)
	}
	s.rules = kept
	if changed {
		s.saveLocked()
	}
	s.mu.Unlock()
	if changed {
		s.Notify()
	}
}

// SetOn 开启 / 关闭规则;重新开启时清掉「今日已触发」记录,让它能再次判断。
func (s *AlertStore) SetOn(id string, on bool) {
	s.mu.Lock()
	for i := range s.rules {
		if s.rules[i].ID == id {
			s.rules[i].On = on
			if on {
				s.rules[i].FiredDay = ""
			}
			s.saveLocked()
			break
		}
	}
	s.mu.Unlock()
	s.Notify()
}

// Evaluate 用最新行情判断规则,返回本轮触发项并更新状态:
// 「仅一次」触发后自动关闭;「每日一次」当天不再重复。quote 返回有效行情。
func (s *AlertStore) Evaluate(now time.Time, quote func(full string) (data.Quote, bool)) []AlertTrigger {
	today := chinatime.DayString(now)
	var out []AlertTrigger
	s.mu.Lock()
	for i := range s.rules {
		r := &s.rules[i]
		if !r.On || (r.Repeat == AlertDaily && r.FiredDay == today) {
			continue
		}
		q, ok := quote(r.Symbol)
		if !ok || q.Price <= 0 || q.PrevClose <= 0 {
			continue
		}
		pct := q.ChangePercent()
		if !r.matches(q.Price, pct) {
			continue
		}
		out = append(out, AlertTrigger{Rule: *r, Price: q.Price, Pct: pct})
		r.FiredDay = today
		if r.Repeat == AlertOnce {
			r.On = false
		}
	}
	if len(out) > 0 {
		s.saveLocked()
	}
	s.mu.Unlock()
	if len(out) > 0 {
		s.Notify()
	}
	return out
}

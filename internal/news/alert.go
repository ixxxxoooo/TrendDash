package news

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)

// AlertScope 提醒范围。
type AlertScope string

const (
	ScopeImportant AlertScope = "important"
	ScopeRelated   AlertScope = "related"
	ScopeBoth      AlertScope = "both"
)

// AlertPolicy 系统提醒策略(GUI 持久化)。
type AlertPolicy struct {
	On           bool
	Scope        AlertScope
	Sources      map[SourceID]bool // 空=全部源
	MinLevel     Level             // 「重要」阈值,默认 LevelImportant
	MaxPerMinute int               // 每分钟最多条数,超出合并;默认 3
	Sound        bool
	Keywords     []string // 命中任一关键词即提醒(与原型 newsKeywords 一致)
}

// Wants 判断单条是否应提醒。
func (p AlertPolicy) Wants(it Item) bool {
	if !p.On {
		return false
	}
	if len(p.Sources) > 0 {
		ok := false
		for _, s := range it.Sources {
			if p.Sources[s] {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	min := p.MinLevel
	if min == 0 {
		min = LevelImportant
	}
	text := it.Title + it.Content
	for _, kw := range p.Keywords {
		kw = strings.TrimSpace(kw)
		if kw != "" && strings.Contains(text, kw) {
			return true
		}
	}
	imp := it.Level >= min
	rel := len(it.Stocks) > 0
	switch p.Scope {
	case ScopeImportant:
		return imp
	case ScopeRelated:
		return rel
	case ScopeBoth, "":
		return imp || rel
	default:
		return imp || rel
	}
}

// Notification 待发系统通知。
type Notification struct {
	ID      string
	Title   string
	Body    string
	ItemIDs []string
	Silent  bool
}

// StockNamer 将标的 Full 转为通知标题前缀名称。
type StockNamer func(full string) string

// PlanNotifications 将新增条目按策略转为通知;同一分钟内超出 MaxPerMinute 的合并为一条。
func PlanNotifications(p AlertPolicy, added []Item, now time.Time, name StockNamer) []Notification {
	if !p.On || len(added) == 0 {
		return nil
	}
	maxPM := p.MaxPerMinute
	if maxPM <= 0 {
		maxPM = 3
	}
	var want []Item
	for _, it := range added {
		if p.Wants(it) {
			want = append(want, it)
		}
	}
	if len(want) == 0 {
		return nil
	}
	sort.Slice(want, func(i, j int) bool { return want[i].Time.After(want[j].Time) })
	buckets := make(map[int64][]Item)
	for _, it := range want {
		k := it.Time.Truncate(time.Minute).Unix()
		buckets[k] = append(buckets[k], it)
	}
	var keys []int64
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] > keys[j] })
	var out []Notification
	silent := !p.Sound
	for _, k := range keys {
		list := buckets[k]
		if len(list) <= maxPM {
			for _, it := range list {
				out = append(out, singleNotification(it, silent, name))
			}
			continue
		}
		ids := make([]string, len(list))
		for i, it := range list {
			ids[i] = it.ID
		}
		sort.Strings(ids)
		out = append(out, Notification{
			ID:      notifyID(ids...),
			Title:   fmt.Sprintf("%d 条重要快讯", len(list)),
			Body:    truncateRunes(notificationBody(list[0]), 120),
			ItemIDs: ids,
			Silent:  silent,
		})
	}
	return out
}

func singleNotification(it Item, silent bool, name StockNamer) Notification {
	title := notifyTitle(it, name)
	body := truncateRunes(notificationBody(it), 200)
	return Notification{
		ID:      notifyID(it.ID),
		Title:   title,
		Body:    body,
		ItemIDs: []string{it.ID},
		Silent:  silent,
	}
}

func notifyTitle(it Item, name StockNamer) string {
	base := it.Title
	if base == "" {
		base = truncateRunes(it.Content, 30)
	} else {
		base = truncateRunes(base, 30)
	}
	prefix := sourceTitlePrefix(it)
	if len(it.Stocks) > 0 && name != nil {
		var names []string
		for _, s := range it.Stocks {
			if n := strings.TrimSpace(name(s)); n != "" {
				names = append(names, n)
			}
		}
		if len(names) > 0 {
			return strings.Join(names, "、") + " · " + prefix + base
		}
	}
	return prefix + base
}

func sourceTitlePrefix(it Item) string {
	src := primarySource(it)
	if src == "" {
		return ""
	}
	if it.Level >= LevelImportant {
		return src.Title() + " · 重要 · "
	}
	return src.Title() + " · "
}

func notificationBody(it Item) string {
	if it.Title != "" {
		return it.Content
	}
	return it.Content
}

func notifyID(parts ...string) string {
	h := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return "news:" + hex.EncodeToString(h[:8])
}

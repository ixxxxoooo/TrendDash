package history

import (
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// ProviderJQKA 同花顺 K 线来源标识(非 data 包内置 Provider)。
const ProviderJQKA data.ProviderID = "10jqka"

// State 同步状态。
type State int

const (
	StateIdle State = iota
	StateSyncing
	StateOK
	StatePartial
	StateFailed
)

func (s State) String() string {
	switch s {
	case StateIdle:
		return "idle"
	case StateSyncing:
		return "syncing"
	case StateOK:
		return "ok"
	case StatePartial:
		return "partial"
	case StateFailed:
		return "failed"
	default:
		return "unknown"
	}
}

// Info 某标的缓存与同步概况。
type Info struct {
	State     State
	Count     int
	First     string // yyyy-MM-dd
	Last      string
	UpdatedAt time.Time
	Progress  float64 // 0..1,仅同步中有效
	Source    data.ProviderID
	Err       string
}

// Options 构造 Service 的参数。
type Options struct {
	Dir        string
	HTTP       data.HTTPClient
	Now        func() time.Time
	MinGap     time.Duration // 腾讯翻页最小间隔,默认 1s
	RefreshAge time.Duration // 增量最小间隔,默认 30s
}

const (
	defaultMinGap     = time.Second
	defaultRefreshAge = 30 * time.Second
	incrementalBars   = 80
	tencentPageSize   = 640
)

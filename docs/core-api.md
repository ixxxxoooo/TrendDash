# 核心层(internal/core)接口约定

界面层(MyGO 原生 UI)只通过本约定使用核心层。核心层**不依赖任何界面代码**,全部并发安全,
变化通过 `Subscribe` 通知(回调可能在任意 goroutine 触发,界面层自行切回主线程)。
行为以 `/Users/liwenjiao/TrendDash/StockMenuBar` 下对应的 Swift 实现为准(逐条移植,保持语义一致)。

数据层类型见 `internal/data`(model.go / provider.go,已写好,勿改签名)。

```go
package core

// ---------- 通用:变更通知 ----------
// Hub 是最小的发布订阅,零值可用。
type Hub struct{ /* ... */ }
func (h *Hub) Subscribe(fn func()) (cancel func())
func (h *Hub) Notify()

// ---------- 偏好(对应 Preferences.swift) ----------
type FloatingStyle string // "capsule" | "list" | "card"
type LabelMode string     // "name" | "code" | "none"(不显示名称标识)
type TrayContent string   // "symbol" 指定标的 | "rotate" 轮播 | "icon" 仅图标
type TrayMetric string    // "price_pct" | "price" | "pct" | "chg_pct"

type PrefsData struct {
    RefreshInterval      int      // 3/5/10,非法值回退 3
    RedUp                bool     // 红涨绿跌,默认 true
    Stealth              bool     // 摸鱼模式(不进备份)
    MenuBarLabel         LabelMode // 名称标识,默认 none(只显示「价格 涨跌幅」)
    MenuBarCompact       bool     // 1.0 旧字段,仅用于读取旧偏好时迁移(→ MenuBarLabel=none),归一化后恒为 false
    MenuBarRotate        bool     // 1.0 旧字段,仅用于迁移(→ TrayContent=rotate),归一化后恒为 false
    TrayContent          TrayContent // 菜单栏显示内容,默认 "symbol";文字模式不带图标
    TraySymbol           string   // 「指定标的」显示的那一只,必须在 Pinned 里,否则回落到第一只
    TrayMetric           TrayMetric  // 文字模式显示的信息,默认 "price_pct"
    TrayArrow            bool     // 价格前再加一个 ▲▼(文字本身已按涨跌着色),默认 false
    TrayIconTint         bool     // 仅图标模式下让图标按涨跌着色,默认 false
    Pinned               []string // 菜单栏标的(轮播池),完整代码,最多 5 个(超出挤掉最早),默认 ["sh000001"]
    PopoverMinimal       bool
    FloatingVisible      bool
    FloatingStyle        FloatingStyle // 默认 "list"
    FloatingSymbols      []string
    FloatingGroupID      string   // ""=默认;"all"=全部;其余为分组 ID
    FloatingOpacity      float64  // 0.3~1.0,默认 0.85
    FloatingFade         bool     // 默认 true
    FloatingClickThrough bool
    AutoCheckUpdates     bool     // 默认 true
    LaunchAtLogin        bool     // 仅记录用户意愿,真正注册登录项由界面层完成
    SkippedUpdateVersion string
    LastUpdateCheck      time.Time
    FloatingOriginX, FloatingOriginY *float64 // 悬浮窗位置(左上角),nil=未保存
}
const MaxPinned = 5
var AllowedIntervals = []int{3, 5, 10}

type Prefs struct{ Hub /* + 内部 */ }
// NewPrefs 从 path(JSON)读取;文件不存在用默认值;写入使用「临时文件 + 原子重命名」,
// 写入失败只记日志不 panic。path 为空表示只放内存(测试用)。
func NewPrefs(path string) (*Prefs, error)
func (p *Prefs) Get() PrefsData                 // 返回副本(切片也要复制)
func (p *Prefs) Update(fn func(*PrefsData))     // 在锁内修改→校验归一→保存→Notify
func (p *Prefs) IsPinned(sym data.Symbol) bool
func (p *Prefs) TogglePinned(sym data.Symbol)
func (p *Prefs) IsInFloating(sym data.Symbol) bool
func (p *Prefs) ToggleFloating(sym data.Symbol)
func (p *Prefs) Forget(sym data.Symbol)         // 自选被删除时,从固定与悬浮列表移除

// ---------- 自选(对应 WatchlistStore.swift / WatchlistModels.swift) ----------
type WatchItem struct {
    ID     string      // UUID 字符串
    Symbol data.Symbol
    Name   string
    Pinyin string      // 拼音首字母(小写,供本地过滤),添加时由搜索结果带入,可为空
}
type WatchGroup struct {
    ID    string
    Name  string
    Items []WatchItem
}
type Watchlist struct{ Hub /* + 内部 */ }
// NewWatchlist 从 path(JSON)读取;首次(文件不存在)按 Swift 版 seedIfNeeded 预置分组
// 「自选A / 贵金属 / 全球指数 / 期货」及其条目(与 prototype/js/core.js 的 defaultGroups 一致);
// 并移植 migrateCatalogGroupsIfNeeded。path 为空只放内存。
func NewWatchlist(path string) (*Watchlist, error)
func (w *Watchlist) Groups() []WatchGroup                       // 深拷贝快照
func (w *Watchlist) Symbols() []data.Symbol                     // 全部去重后的标的(按分组顺序)
func (w *Watchlist) ContainsIn(sym data.Symbol, groupID string) bool
func (w *Watchlist) ContainsAnywhere(sym data.Symbol) bool
func (w *Watchlist) Item(id string) (WatchItem, bool)
func (w *Watchlist) FirstItem(sym data.Symbol) (WatchItem, bool)
func (w *Watchlist) GroupOf(sym data.Symbol) (WatchGroup, bool) // 第一个包含该标的的分组(仅 ID/Name)
func (w *Watchlist) Add(sym data.Symbol, name, pinyin, groupID string) bool // groupID 为空=第一个分组;已存在于该分组返回 false
func (w *Watchlist) Remove(itemID string)
func (w *Watchlist) MoveItem(itemID string, toGroupID string, toIndex int) // 组内/跨组重排,toIndex 为目标组内插入位置
func (w *Watchlist) AddGroup(name string) (string, bool)        // 名称去空白,空名或重名返回 false
func (w *Watchlist) RenameGroup(id, name string)
func (w *Watchlist) DeleteGroup(id string)                      // 至少保留一个分组
func (w *Watchlist) MoveGroup(id string, toIndex int)
func (w *Watchlist) ImportGroups(groups []BackupGroup, mode ImportMode) ImportResult

// ---------- 备份(对应 Backup/BackupModels.swift,文件格式必须与 Swift 版完全兼容,旧备份可直接导入) ----------
type ImportMode int // ImportMerge / ImportReplace
type BackupItem struct{ Symbol, Name string }  // JSON 字段名与 Swift 版一致
type BackupGroup struct{ Name string; Items []BackupItem }
type BackupSettings struct{ /* 与 Swift BackupSettings 一致 */ }
type BackupFile struct{ /* format/schemaVersion/exportedAt/appVersion/groups/settings */ }
type ParsedBackup struct{ File BackupFile; Dropped int /* 被忽略的非法代码数 */ }
type ImportResult struct{ AddedGroups, AddedItems, SkippedItems int }
var (
    ErrBackupTooLarge, ErrBackupNotBackupFile, ErrBackupEmpty error
)
type BackupNewerVersionError struct{ Version int }
func MakeBackup(wl *Watchlist, prefs *Prefs, appVersion string, now time.Time) BackupFile
func EncodeBackup(f BackupFile) ([]byte, error)
func ParseBackup(raw []byte) (ParsedBackup, error)    // 上限 5MB,格式 "StockMenuBar.backup" 等与 Swift 一致(看源码)
func SuggestedBackupFileName(now time.Time) string
// ApplyBackup 导入:合并/替换自选,includeSettings 时同时套用偏好(不含 Stealth/LaunchAtLogin 等机器相关项)。
func ApplyBackup(wl *Watchlist, prefs *Prefs, parsed ParsedBackup, mode ImportMode, includeSettings bool) BackupImportSummary
type BackupImportSummary struct{ /* 与 Swift BackupImportSummary 对应:新增分组/自选、忽略数、是否套用偏好、文案方法 Text() string */ }
// PreviewBackup 返回「导入前摘要」(新增多少、已存在多少、忽略多少),供对话框展示。
func PreviewBackup(wl *Watchlist, parsed ParsedBackup, mode ImportMode) BackupImportSummary

// ---------- 交易时钟(TradingClock.swift)与刷新调度(RefreshScheduler.swift) ----------
type MarketPhase int // PhaseTrading / PhaseLunch / PhaseClosed
type TradingClock struct{ Holidays map[string]bool }
func NewTradingClock() TradingClock                       // 内置休市日,同 Swift builtinHolidays
func (c TradingClock) IsTradingDay(t time.Time) bool
func (c TradingClock) Phase(t time.Time) MarketPhase
func (c TradingClock) NextOpen(after time.Time) time.Time
func (c TradingClock) SecondsToNextBoundary(from time.Time) time.Duration
func (c TradingClock) FuturesMayBeOpen(t time.Time) bool

type RefreshDecision struct{ Poll bool; Wait time.Duration } // Poll=立即刷新并在 Wait 后再决策;否则空闲 Wait
func Decide(now time.Time, clock TradingClock, suspended, hasConsumers, marketClosedToday bool,
    interval int, conserving, watchingFutures bool) RefreshDecision // 纯函数,与 Swift decide 完全一致

// PowerState 由界面层实现(睡眠/锁屏/屏保/低电量),核心层只读。
type PowerState interface{ Suspended() bool; Conserving() bool }
type StaticPower struct{ IsSuspended, IsConserving bool } // 测试与默认实现

// ---------- 行情仓库(QuoteStore.swift + MinuteLoader/KLineLoader) ----------
type Health int // HealthOK / HealthStale / HealthOffline
type RefreshReason int // ReasonLaunch / ReasonTimer / ReasonManual / ReasonWake
type Flash struct{ Token int; Trend data.Trend } // 价格每变化一次 Token+1,界面据此做闪色
type StoreStatus struct {
    LastUpdate     time.Time
    Health         Health
    ActiveSource   data.ProviderID // 空串=无
    Refreshing     bool
    LastError      string
    IntervalLabel  string // "3s" / "1min" / "休市" / "待命" / "已暂停"
    MarketClosedToday bool
}
type QuoteStore struct{ Hub /* + 内部 */ }
// symbols 返回需要刷新的全部标的(自选 + 固定 + 悬浮),由界面层提供。
func NewQuoteStore(router data.Router, clock TradingClock, power PowerState, symbols func() []data.Symbol) *QuoteStore
func (s *QuoteStore) Quote(sym data.Symbol) (data.Quote, bool)
func (s *QuoteStore) Flash(sym data.Symbol) Flash
func (s *QuoteStore) Status() StoreStatus
func (s *QuoteStore) Router() data.Router
func (s *QuoteStore) Clock() TradingClock
func (s *QuoteStore) Phase() MarketPhase
func (s *QuoteStore) IsActivelyTrading(sym data.Symbol) bool
func (s *QuoteStore) SetIntervalLabel(label string)
// Refresh 同 Swift refresh(reason:):在途请求复用、手动 1.5s 节流、timer 只刷新开市标的、休市日兜底识别。阻塞直到完成。
func (s *QuoteStore) Refresh(ctx context.Context, reason RefreshReason)
// Minute 带缓存/并发去重/换源择优/昨收对齐(同 Swift minuteSeries);maxAge<=0 用默认(交易 8s / 休市 10min)。
func (s *QuoteStore) Minute(ctx context.Context, sym data.Symbol, maxAge time.Duration) (data.MinuteSeries, bool)
func (s *QuoteStore) KLine(ctx context.Context, sym data.Symbol, period data.KLinePeriod) (data.KLineSeries, error)

// 加载器:界面进入详情时 Watch,离开时调用返回的 stop。onUpdate 在后台 goroutine 回调(可能很频繁,界面层自行节流/切线程)。
type MinuteState struct{ Series *data.MinuteSeries; Loading, Failed bool }
type KLineState struct{ Series *data.KLineSeries; Loading, Failed bool }
func (s *QuoteStore) WatchMinute(sym data.Symbol, tradingInterval time.Duration, onUpdate func(MinuteState)) (stop func())
func (s *QuoteStore) WatchKLine(sym data.Symbol, period data.KLinePeriod, tradingInterval time.Duration, onUpdate func(KLineState)) (stop func())
// 语义同 MinuteLoader.run / KLineLoader.run:失败指数退避(2,4,8..最多 20s)、休市取到一次即停、期货窗口外取一次即停;
// KLine 加载器按 (证券,周期) 缓存,切周期先给旧数据。

// 调度器
type Scheduler struct{ /* ... */ }
func NewScheduler(store *QuoteStore, interval func() int, hasConsumers func() bool) *Scheduler
func (s *Scheduler) Start()                 // 先立即刷新一次再进入循环
func (s *Scheduler) Stop()
func (s *Scheduler) Reschedule()            // 状态变化(休眠恢复、界面显隐、偏好变更)后调用
func (s *Scheduler) RefreshOnDemand()       // 界面唤起时的单次刷新(带节流)

// ---------- 搜索(SearchViewModel.swift + 数据层 search) ----------
type Searcher struct{ /* ... */ }
func NewSearcher(router data.Router) *Searcher
// Search 同时查 A 股与期货(含本地品种目录 FuturesCatalog 命中),合并、去重、排序(同 Swift perform/rank),带缓存。
// 失败且无结果时返回 error;部分失败返回已得结果。
func (s *Searcher) Search(ctx context.Context, keyword string) ([]data.SearchResult, error)
func RankResults(results []data.SearchResult, query string) []data.SearchResult // 纯函数,可测试

// ---------- 其他 ----------
// Pinyin 返回中文名的拼音首字母(小写),非中文字符原样小写;用于本地过滤自选。
func PinyinInitials(name string) string
// MatchItem 本地过滤:名称、代码、拼音首字母任一包含关键字(忽略大小写)。
func MatchItem(it WatchItem, keyword string) bool
```

持久化文件放在调用方传入的路径(界面层使用 `~/Library/Application Support/TrendDash/`),
损坏文件要容错(备份为 `.corrupt` 后用默认值)。

## 实现说明

- 备份 JSON 字段 `watchlist`(非 `groups`),与 Swift `BackupFile` 编码键一致;`ParseBackup` 损坏结构返回 `无法读取备份:格式不正确`。
- 自选磁盘 JSON 含 `catalogVersion` / `legacyFuturesSeeded`,首次种子分组顺序为 prototype 约定:
  自选A → 贵金属 → 全球指数 → 期货(品种来自 `data.FuturesGroupSeeds()`)。
- `QuoteStore` 可选依赖路由方法 `MinuteExcluding(ctx, sym, []ProviderID)`(与数据层 `DefaultRouter` 同名),否则换源退化为再次 `Minute`。
- `Scheduler` / `WatchMinute` / `WatchKLine` 通过可注入的 `sleepCtx` / `now`(仅测试设置)避免真实等待。

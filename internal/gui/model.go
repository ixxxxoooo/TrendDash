package gui

import (
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"context"
	"github.com/ixxxxoooo/TrendDash/internal/core"

	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/history"
	"github.com/ixxxxoooo/TrendDash/internal/intraday"
)

// Env 是构造 Model 所需的外部依赖,测试可注入内存实现。
type Env struct {
	// Dir 持久化目录;为空表示仅内存(测试)。
	Dir string
	// Router 行情路由;测试时注入假数据源。
	Router data.Router
	// Power 睡眠/锁屏状态;为空则永远视为活跃。
	Power core.PowerState
	// Post 把函数切回界面线程执行;为空则直接在当前线程执行(测试)。
	Post func(func())
	// Version 应用版本号,展示在设置页与备份里。
	Version string
	// Now 当前时间,测试可注入。
	Now func() time.Time
	// HTTP 市场数据(历史 / 快讯 / 龙虎榜 / 看板)使用的 HTTP 客户端;为空时真实运行用网络、测试用离线实现。
	HTTP data.HTTPClient
}

// QuoteVM 是界面读取的单只标的行情视图:行情 + 是否有效 + 闪色令牌。
type QuoteVM struct {
	Q     data.Quote
	OK    bool
	Flash core.Flash
}

// Hooks 是界面层请求「应用控制器」办事的回调(开窗口、更新、退出……)。
// 由 App 在启动时填充,测试里保持为空即可(调用前均判空)。
type Hooks struct {
	// OpenMain 打开主窗口并定位到某只标的(空串=只打开)。
	OpenMain func(sym string)
	// OpenSettings 打开主窗口的设置页,section 非空时滚动到该分区。
	OpenSettings func(section string)
	// ToggleFloating 显示/隐藏悬浮窗。
	ToggleFloating func()
	// ClosePopover 关闭菜单栏 Popover。
	ClosePopover func()
	// Quit 退出应用。
	Quit func()
	// CheckUpdate 手动检查更新;InstallUpdate 立即更新;SkipUpdate 跳过此版本。
	CheckUpdate   func()
	InstallUpdate func()
	SkipUpdate    func()
	// OpenURL 在系统浏览器打开链接。
	OpenURL func(url string)
	// RevealInFinder 在 Finder 中显示文件。
	RevealInFinder func(path string)
	// SetLaunchAtLogin 注册/取消开机自启,返回实际状态。
	SetLaunchAtLogin func(on bool) error
	// ApplyFloating 偏好变化后让悬浮窗重新布局(显隐、穿透、位置)。
	ApplyFloating func()
	// ResizeFloating 悬浮窗内容尺寸变化时调整窗口(保持右上角不动)。
	ResizeFloating func(w, h float32)
	// FloatDragBegin / FloatDragMove 悬浮窗「按住拖动」:Begin 记下按下时的鼠标与窗口位置,
	// Move 按鼠标相对按下点的位移(屏幕绝对坐标)移动窗口,不会随窗口移动累积误差。
	FloatDragBegin func()
	FloatDragMove  func()
	// PickSavePath 弹出系统「存储」面板选择备份导出路径;取消时回调 ok=false。
	PickSavePath func(suggested string, done func(path string, ok bool))
	// PickOpenPath 弹出系统「打开」面板选择备份文件;取消时回调 ok=false。
	PickOpenPath func(done func(path string, ok bool))
	// OpenNews 打开主窗口并定位到快讯页(系统通知点击等)。
	OpenNews func()
	// Notify 发出一条 macOS 系统通知(价格提醒只走系统通知,不在应用内弹窗);
	// 系统拒绝或不可用时返回 error,界面据此提示去「系统设置 › 通知」开启。
	Notify func(n Notice) error
}

// Notice 一条系统通知。ID 相同的通知会互相替换;点击通知时应用据 ID 定位到标的。
type Notice struct {
	ID, Title, Body string
	Silent          bool
}

// Model 是界面层共用的应用状态:核心层对象 + 一组信号。
// 所有信号只在界面线程读写;核心层回调经 Post 切回界面线程。
type Model struct {
	Prefs    *core.Prefs
	Watch    *core.Watchlist
	Alerts   *core.AlertStore
	Store    *core.QuoteStore
	Sched    *core.Scheduler
	Searcher *core.Searcher
	Router   data.Router
	Clock    core.TradingClock
	Version  string
	Hooks    Hooks
	Dir      string

	// 市场数据类后端服务(全历史 K 线 / 5 日分时 / 快讯 / 龙虎榜 / 看板)。
	svc *services

	now  func() time.Time
	post func(func())

	// 偏好 / 分组 / 刷新状态 / 当前时间(秒级)。
	PrefsSig  *ui.Signal[core.PrefsData]
	GroupsSig *ui.Signal[[]core.WatchGroup]
	StatusSig *ui.Signal[core.StoreStatus]
	NowSig    *ui.Signal[time.Time]
	// 偏好派生值,各自独立,只有真正变化才唤醒依赖它的元素。
	RedUp, Stealth *ui.Memo[bool]
	UpColor        *ui.Memo[s.Color]
	DownColor      *ui.Memo[s.Color]
	Appearance     *ui.Memo[string]

	// 主窗口选中状态:Sel 为完整代码(空=未选),Settings 为是否停在设置页。
	Sel      *ui.Signal[string]
	Settings *ui.Signal[bool]
	// View 主窗口右侧显示什么:ViewList(空串)=标的详情,ViewBoard=看板,ViewNews=快讯,ViewLHB=龙虎榜。
	View *ui.Signal[string]
	// NewsUnread 快讯未读条数(分类栏角标)。
	NewsUnread *ui.Signal[int]
	tagList    *listTagStore
	// nav 主窗口的前进 / 后退历史(主窗口创建时初始化)。
	nav *navHistory
	// SettingsJump 设置页待滚动到的分区 id(消费后清空)。
	SettingsJump *ui.Signal[string]

	// AlertsSig 价格提醒规则;NotifyErr 最近一次系统通知失败的原因(空=正常)。
	AlertsSig *ui.Signal[[]core.AlertRule]
	NotifyErr *ui.Signal[string]
	// AlertFor 正在编辑价格提醒的标的(空=提醒弹窗未打开)。
	AlertFor *ui.Signal[string]

	// 软件更新状态。
	Update *ui.Signal[UpdateState]
	// Providers 各数据源健康状态(设置页打开时每秒刷新);BackupMsg 最近一次备份结果提示。
	Providers *ui.Signal[[]data.ProviderStatus]
	BackupMsg *ui.Signal[BackupMsg]

	mu       sync.Mutex
	quotes   map[string]*ui.Signal[QuoteVM]
	sparks   sparkStore
	tagMu    sync.Mutex
	tagCache map[string]*stockTagHolder

	// boardActive 主窗口当前是否停在看板(由界面线程写入,刷新协程读取;不能直接读 View 信号)。
	boardActive atomic.Bool
	// detailEnv 打开着的个股详情数量:详情底部的大盘环境 / 全球联动需要额外的指数行情。
	detailEnv atomic.Int32
	// detailSyms 打开着详情的标的(计数):即使不在自选里(从看板 / 龙虎榜 / 搜索点进来),
	// 也要把它的行情一并取回,否则详情只有名称、没有现价和涨跌幅。
	detailSymMu sync.Mutex
	detailSyms  map[string]int
	// idxDaily 看板「两市成交」用的指数日 K(只在看板刷新协程里访问)。
	idxDaily     *indexDailyReader
	idxDailyOnce sync.Once
	// 当前可见窗口数,供刷新调度判断「有无界面在看」。
	visible atomic.Int32
	// 合并行情变更通知:一帧内多次 Notify 只切一次线程。
	syncPending atomic.Bool
	unsub       []func()

	// 快讯轮询与界面刷新。
	newsPollStop func()
	newsRev      *ui.Signal[int]
	newsLastPoll *ui.Signal[time.Time]
	newsFreshMu  sync.Mutex
	newsFresh    map[string]time.Time // 进入快讯页后短时「新」高亮
}

// NewModel 创建应用状态,但不启动调度器(由 Start 启动)。
func NewModel(env Env) (*Model, error) {
	m := &Model{Router: env.Router, Version: env.Version, Dir: env.Dir, now: env.Now, post: env.Post, Clock: core.NewTradingClock()}
	if m.now == nil {
		m.now = time.Now
	}
	if m.post == nil {
		m.post = func(f func()) { f() }
	}
	var prefsPath, listPath, alertsPath string
	if env.Dir != "" {
		prefsPath = filepath.Join(env.Dir, "preferences.json")
		listPath = filepath.Join(env.Dir, "watchlist.json")
		alertsPath = filepath.Join(env.Dir, "alerts.json")
	}
	var err error
	if m.Prefs, err = core.NewPrefs(prefsPath); err != nil {
		return nil, err
	}
	if m.Watch, err = core.NewWatchlist(listPath); err != nil {
		return nil, err
	}
	if m.Alerts, err = core.NewAlertStore(alertsPath); err != nil {
		return nil, err
	}
	power := env.Power
	if power == nil {
		power = core.StaticPower{}
	}
	m.Store = core.NewQuoteStore(env.Router, m.Clock, power, m.allSymbols)
	m.Searcher = core.NewSearcher(env.Router)
	if m.svc, err = m.newServices(env); err != nil {
		return nil, err
	}
	m.Store.SetArchive(&histArchiveGate{svc: m.svc.History, auto: func() bool { return m.Prefs.Get().HistAuto }}, history.Eligible)
	m.Sched = core.NewScheduler(m.Store,
		func() int { return m.Prefs.Get().RefreshInterval },
		m.hasConsumers)

	m.quotes = map[string]*ui.Signal[QuoteVM]{}
	m.PrefsSig = ui.NewSignalFunc(m.Prefs.Get(), prefsEqual)
	m.GroupsSig = ui.NewSignalFunc(m.Watch.Groups(), func(a, b []core.WatchGroup) bool { return reflect.DeepEqual(a, b) })
	m.StatusSig = ui.NewSignalFunc(m.Store.Status(), func(a, b core.StoreStatus) bool { return a == b })
	m.NowSig = ui.NewSignal(m.now().Truncate(time.Second))
	m.AlertsSig = ui.NewSignalFunc(m.Alerts.Rules(), func(a, b []core.AlertRule) bool { return reflect.DeepEqual(a, b) })
	m.NotifyErr = ui.NewSignal("")
	m.AlertFor = ui.NewSignal("")
	m.Sel = ui.NewSignal(m.Prefs.Get().LastSymbol) // 上次选中的标的;已不在自选里时由主窗口自动落到第一个
	m.Settings = ui.NewSignal(false)
	m.View = ui.NewSignal(m.Prefs.Get().HomeView)
	m.NewsUnread = ui.NewSignal(0)
	m.tagList = newListTagStore()
	m.SettingsJump = ui.NewSignal("")
	m.Update = ui.NewSignalFunc(UpdateState{}, func(a, b UpdateState) bool { return a == b })
	m.Providers = ui.NewSignalFunc([]data.ProviderStatus(nil), func(a, b []data.ProviderStatus) bool { return reflect.DeepEqual(a, b) })
	m.BackupMsg = ui.NewSignal(BackupMsg{})
	m.newsRev = ui.NewSignal(0)
	m.newsLastPoll = ui.NewSignal(time.Time{})
	m.newsFresh = make(map[string]time.Time)

	m.RedUp = ui.NewMemo(func() bool { return m.PrefsSig.Get().RedUp })
	m.Stealth = ui.NewMemo(func() bool { return m.PrefsSig.Get().Stealth })
	m.Appearance = ui.NewMemo(func() string { return m.PrefsSig.Get().Appearance })
	m.UpColor = ui.NewMemo(func() s.Color {
		if m.RedUp.Get() {
			return redColor(m.Stealth.Get())
		}
		return greenColor(m.Stealth.Get())
	})
	m.DownColor = ui.NewMemo(func() s.Color {
		if m.RedUp.Get() {
			return greenColor(m.Stealth.Get())
		}
		return redColor(m.Stealth.Get())
	})
	return m, nil
}

func prefsEqual(a, b core.PrefsData) bool { return reflect.DeepEqual(a, b) }

// Start 订阅核心层变更并启动刷新调度器。
func (m *Model) Start() {
	m.unsub = append(m.unsub,
		m.Prefs.Subscribe(func() { m.post(m.syncPrefs) }),
		m.Watch.Subscribe(func() { m.post(m.syncGroups) }),
		m.Alerts.Subscribe(func() { m.post(func() { m.AlertsSig.Set(m.Alerts.Rules()); m.Sched.Reschedule() }) }),
		m.Store.Subscribe(m.scheduleSync),
	)
	if m.svc != nil && m.svc.News != nil {
		m.syncNewsUnread()
		m.unsub = append(m.unsub, m.svc.News.Subscribe(func() { m.post(m.syncNewsUnread) }))
	}
	m.Sched.Start()
	m.startNewsPoll()
}

// Stop 停止调度并取消订阅。
func (m *Model) Stop() {
	m.stopNewsPoll()
	m.Sched.Stop()
	for _, u := range m.unsub {
		u()
	}
	m.unsub = nil
}

// scheduleSync 合并行情通知:同一时刻只排一次「同步到信号」。
func (m *Model) scheduleSync() {
	if m.syncPending.CompareAndSwap(false, true) {
		m.post(func() {
			m.syncPending.Store(false)
			m.syncQuotes()
		})
	}
}

// syncPrefs 把偏好写入信号,并通知调度器重新决策。
func (m *Model) syncPrefs() {
	m.PrefsSig.Set(m.Prefs.Get())
	m.syncNewsSourceToggles()
	m.Sched.Reschedule()
}

func (m *Model) syncGroups() {
	m.GroupsSig.Set(m.Watch.Groups())
	m.Sched.Reschedule()
	m.scheduleSync()
}

// syncQuotes 把仓库里的最新行情与状态写入各标的信号。
func (m *Model) syncQuotes() {
	m.mu.Lock()
	sigs := make(map[string]*ui.Signal[QuoteVM], len(m.quotes))
	for k, v := range m.quotes {
		sigs[k] = v
	}
	m.mu.Unlock()
	for full, sig := range sigs {
		if sym, ok := data.ParseSymbol(full); ok {
			sig.Set(m.readQuote(sym))
		}
	}
	m.StatusSig.Set(m.Store.Status())
	m.recordAuction()
	m.evalAlerts()
}

// recordAuction 在集合竞价窗口把 A 股现价采样进本机 Recorder。
func (m *Model) recordAuction() {
	if m.svc == nil || m.svc.Auction == nil {
		return
	}
	now := m.now()
	if !intraday.InAuctionWindow(now) {
		return
	}
	for full, sig := range m.activeQuoteSignals() {
		sym, ok := data.ParseSymbol(full)
		if !ok || sym.IsFuture() {
			continue
		}
		switch sym.Kind() {
		case data.KindMain, data.KindGem, data.KindStar, data.KindBeijing, data.KindETF:
		default:
			continue
		}
		vm := sig.Peek()
		if !vm.OK || vm.Q.Price <= 0 {
			continue
		}
		if m.svc.Auction.Add(sym, now, vm.Q.Price, vm.Q.Volume) {
			_ = m.svc.Auction.Flush()
		}
	}
}

func (m *Model) activeQuoteSignals() map[string]*ui.Signal[QuoteVM] {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]*ui.Signal[QuoteVM], len(m.quotes))
	for k, v := range m.quotes {
		out[k] = v
	}
	return out
}

func (m *Model) readQuote(sym data.Symbol) QuoteVM {
	q, ok := m.Store.Quote(sym)
	return QuoteVM{Q: q, OK: ok && q.IsValid(), Flash: m.Store.Flash(sym)}
}

// Quote 返回某只标的的行情信号(按需创建,初值取自仓库)。
func (m *Model) Quote(full string) *ui.Signal[QuoteVM] {
	m.mu.Lock()
	defer m.mu.Unlock()
	if sig, ok := m.quotes[full]; ok {
		return sig
	}
	vm := QuoteVM{}
	if sym, ok := data.ParseSymbol(full); ok {
		vm = m.readQuote(sym)
	}
	sig := ui.NewSignalFunc(vm, quoteVMEqual)
	m.quotes[full] = sig
	return sig
}

// quoteVMEqual 比较两份行情视图;只在真正变化时唤醒界面。
func quoteVMEqual(a, b QuoteVM) bool {
	if a.OK != b.OK || a.Flash != b.Flash {
		return false
	}
	x, y := a.Q, b.Q
	return x.Symbol == y.Symbol && x.Name == y.Name && x.Price == y.Price && x.PrevClose == y.PrevClose &&
		x.Open == y.Open && x.High == y.High && x.Low == y.Low && x.Volume == y.Volume && x.Amount == y.Amount &&
		x.Time.Equal(y.Time) && x.Source == y.Source &&
		ptrEq(x.Turnover, y.Turnover) && ptrEq(x.OpenInterest, y.OpenInterest) && ptrEq(x.DecimalsHint, y.DecimalsHint) &&
		slices.Equal(x.Bids, y.Bids) && slices.Equal(x.Asks, y.Asks)
}

func ptrEq[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// allSymbols 是需要刷新的全部标的:自选 + 菜单栏固定 + 悬浮窗。
func (m *Model) allSymbols() []data.Symbol {
	seen := map[data.Symbol]bool{}
	var out []data.Symbol
	add := func(sym data.Symbol) {
		if !seen[sym] {
			seen[sym] = true
			out = append(out, sym)
		}
	}
	for _, sym := range m.Watch.Symbols() {
		add(sym)
	}
	p := m.Prefs.Get()
	for _, full := range append(slices.Clone(p.Pinned), p.FloatingSymbols...) {
		if sym, ok := data.ParseSymbol(full); ok {
			add(sym)
		}
	}
	if m.boardActive.Load() {
		for _, sym := range m.boardQuoteSymbols() {
			add(sym)
		}
	}
	m.detailSymMu.Lock()
	for full := range m.detailSyms {
		if sym, ok := data.ParseSymbol(full); ok {
			add(sym)
		}
	}
	m.detailSymMu.Unlock()
	if m.detailEnv.Load() > 0 {
		for _, full := range detailEnvSymbols() {
			if sym, ok := data.ParseSymbol(full); ok {
				add(sym)
			}
		}
	}
	return out
}

// selectionValid 当前选中标的可在详情中打开(自选或最近查看)。
func (m *Model) selectionValid(full string) bool {
	if full == "" {
		return false
	}
	for _, g := range m.Watch.Groups() {
		for _, it := range g.Items {
			if it.Symbol.Full() == full {
				return true
			}
		}
	}
	for _, r := range m.Prefs.Get().Recent {
		if r == full {
			return true
		}
	}
	return false
}

// hasConsumers 判断是否有界面在看行情:菜单栏有固定标的,或有可见窗口。
func (m *Model) hasConsumers() bool {
	p := m.Prefs.Get()
	// 有已开启的价格提醒时,即使没有窗口也要在后台轮询,否则提醒永远不会触发。
	return len(p.Pinned) > 0 || m.visible.Load() > 0 || (p.AlertsOn && m.Alerts.AnyActive())
}

// WindowShown / WindowHidden 由各窗口在显示/隐藏时调用,维护「有人在看」计数。
func (m *Model) WindowShown() {
	m.visible.Add(1)
	m.Sched.RefreshOnDemand()
	m.Sched.Reschedule()
}

func (m *Model) WindowHidden() {
	if m.visible.Add(-1) < 0 {
		m.visible.Store(0)
	}
	m.Sched.Reschedule()
}

// Tick 每秒调用一次:推进「当前时间」信号。
func (m *Model) Tick() {
	m.NowSig.Set(m.now().Truncate(time.Second))
	if m.Settings.Peek() && m.Router != nil {
		m.Providers.Set(m.Router.Statuses())
	}
}

// Post 把函数切回界面线程。
func (m *Model) Post(f func()) { m.post(f) }

// Now 当前时间。
func (m *Model) Now() time.Time { return m.now() }

// ---------- 业务动作 ----------

// SymbolName 返回标的的展示名:优先行情名称,其次自选里的名称,最后代码。
func (m *Model) SymbolName(full string) string {
	if sym, ok := data.ParseSymbol(full); ok {
		if q, ok := m.Store.Quote(sym); ok && q.Name != "" {
			return q.Name
		}
		if it, ok := m.Watch.FirstItem(sym); ok && it.Name != "" {
			return it.Name
		}
		return sym.DisplayCode()
	}
	return full
}

// TogglePinned 固定/取消固定到菜单栏,返回操作后是否已固定。
func (m *Model) TogglePinned(full string) bool {
	if sym, ok := data.ParseSymbol(full); ok {
		m.Prefs.TogglePinned(sym)
		return m.Prefs.IsPinned(sym)
	}
	return false
}

// ToggleFloating 加入/移出悬浮窗,返回操作后是否在悬浮窗里。
func (m *Model) ToggleFloating(full string) bool {
	if sym, ok := data.ParseSymbol(full); ok {
		m.Prefs.ToggleFloating(sym)
		return m.Prefs.IsInFloating(sym)
	}
	return false
}

// AddSymbol 把搜索结果加入某分组,返回是否真的新增。
func (m *Model) AddSymbol(r data.SearchResult, groupID string) bool {
	py := r.Pinyin
	if py == "" {
		py = core.PinyinInitials(r.Name)
	}
	return m.Watch.Add(r.Symbol, r.Name, py, groupID)
}

// RemoveItem 删除一条自选,并从固定/悬浮列表里清理已不在任何分组的标的。
func (m *Model) RemoveItem(itemID string) {
	it, ok := m.Watch.Item(itemID)
	m.Watch.Remove(itemID)
	if ok && !m.Watch.ContainsAnywhere(it.Symbol) {
		m.Prefs.Forget(it.Symbol)
		m.Alerts.RemoveSymbol(it.Symbol.Full())
	}
}

// DeleteGroup 删除分组,并清理其中不再属于任何分组的标的的固定/悬浮状态。
func (m *Model) DeleteGroup(id string) {
	var syms []data.Symbol
	for _, g := range m.Watch.Groups() {
		if g.ID == id {
			for _, it := range g.Items {
				syms = append(syms, it.Symbol)
			}
		}
	}
	m.Watch.DeleteGroup(id)
	for _, sym := range syms {
		if !m.Watch.ContainsAnywhere(sym) {
			m.Prefs.Forget(sym)
			m.Alerts.RemoveSymbol(sym.Full())
		}
	}
}

// UpdatePrefs 修改偏好(核心层负责校验与落盘)。
func (m *Model) UpdatePrefs(fn func(*core.PrefsData)) { m.Prefs.Update(fn) }

// OpenNewsView 主窗口切换到快讯页。须在界面线程调用。
func (m *Model) OpenNewsView() {
	m.Settings.Set(false)
	m.View.Set(ViewNews)
}

// bumpNews 通知快讯相关界面刷新。
func (m *Model) bumpNews() {
	m.newsRev.Update(func(n int) int { return n + 1 })
}

// pollNewsOnce 执行一轮快讯拉取(测试用)。
func (m *Model) pollNewsOnce(ctx context.Context) error {
	m.ensureNewsPoller()
	if m.svc.Poller == nil {
		return nil
	}
	added, _, err := m.svc.Poller.Poll(ctx)
	m.post(func() { m.onNewsAdded(added) })
	return err
}

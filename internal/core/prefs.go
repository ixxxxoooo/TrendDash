package core

import (
	"slices"
	"sync"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// PrefsData 用户偏好快照(可序列化)。
type PrefsData struct {
	// Schema 偏好格式版本,用来做一次性迁移(见 normalizePrefs);0 表示 1.0 及更早。
	Schema          int       `json:"schema,omitempty"`
	RefreshInterval int       `json:"refreshInterval"`
	RedUp           bool      `json:"redUp"`
	Stealth         bool      `json:"stealth"`
	MenuBarLabel    LabelMode `json:"menuBarLabel"`
	// MenuBarCompact / MenuBarRotate 是 1.0 的旧字段,仅用于读取旧偏好时迁移
	// (紧凑 → 名称标识「不显示」,轮播 → 显示内容「轮播」),归一化后恒为 false。
	MenuBarCompact bool `json:"menuBarCompact,omitempty"`
	MenuBarRotate  bool `json:"menuBarRotate,omitempty"`
	// TrayContent 菜单栏显示内容;TraySymbol 是「指定标的」模式显示的那一只(必须在 Pinned 里)。
	TrayContent TrayContent `json:"trayContent"`
	TraySymbol  string      `json:"traySymbol,omitempty"`
	// TrayMetric 文字模式显示的信息;TrayArrow 在价格前再加一个 ▲▼(文字本身已按涨跌着色,默认关闭);
	// TrayIconTint 仅图标模式下让图标按涨跌着色。
	TrayMetric           TrayMetric    `json:"trayMetric"`
	TrayArrow            bool          `json:"trayArrow"`
	TrayIconTint         bool          `json:"trayIconTint"`
	Pinned               []string      `json:"pinnedSymbols"`
	PopoverMinimal       bool          `json:"popoverMinimal"`
	FloatingVisible      bool          `json:"floatingVisible"`
	FloatingStyle        FloatingStyle `json:"floatingStyle"`
	FloatingSymbols      []string      `json:"floatingSymbols"`
	FloatingGroupID      string        `json:"floatingGroupID,omitempty"`
	FloatingOpacity      float64       `json:"floatingOpacity"`
	FloatingFade         bool          `json:"floatingFade"`
	FloatingClickThrough bool          `json:"floatingClickThrough"`
	AutoCheckUpdates     bool          `json:"autoCheckUpdates"`
	LaunchAtLogin        bool          `json:"launchAtLogin"`
	// Appearance 外观主题:""=跟随系统,"light"=浅色,"dark"=深色(不进备份)。
	Appearance           string    `json:"appearance,omitempty"`
	SkippedUpdateVersion string    `json:"skippedUpdateVersion,omitempty"`
	LastUpdateCheck      time.Time `json:"lastUpdateCheck,omitempty"`
	FloatingOriginX      *float64  `json:"floatingOriginX,omitempty"`
	FloatingOriginY      *float64  `json:"floatingOriginY,omitempty"`
	// LastSymbol 主窗口上次选中的标的、PopoverGroupID 菜单栏弹窗上次停留的分组:下次打开原样恢复。
	LastSymbol     string `json:"lastSymbol,omitempty"`
	PopoverGroupID string `json:"popoverGroupID,omitempty"`

	// ---- 主窗口分类栏(schema 3)----
	// CatStyle 展开时样式;CatCollapsedStyle 收起后样式;CatCollapsed 当前是否收起。
	CatStyle          CatStyle `json:"catStyle"`
	CatCollapsedStyle CatStyle `json:"catCollapsedStyle"`
	CatCollapsed      bool     `json:"catCollapsed"`
	// CatSummary 分类汇总信息;SmartCats 是否显示智能分类。
	CatSummary CatSummary `json:"catSummary"`
	SmartCats  bool       `json:"smartCats"`
	// MainCategory 主窗口上次停留的分类(all / 分组 ID / smart:xxx);SortBy 列表排序。
	MainCategory string   `json:"mainCategory,omitempty"`
	SortBy       SortMode `json:"sortBy"`
	// Recent 最近查看的标的(新的在前,最多 RecentMax 个),用于智能分类「最近查看」。
	Recent []string `json:"recentSymbols,omitempty"`

	// ---- 图表 / 交易时段 / 提醒(schema 3)----
	// KInd K 线副图指标;KAdj 复权方式。
	KInd KIndicator `json:"kIndicator"`
	KAdj KAdjust    `json:"kAdjust"`
	// SessionMark 是否显示交易时段标记。
	SessionMark bool `json:"sessionMark"`
	// AlertsOn 价格提醒总开关;AlertQuietClosed 休市不提醒;AlertSound 通知提示音。
	AlertsOn         bool `json:"alertsOn"`
	AlertQuietClosed bool `json:"alertQuietClosed"`
	AlertSound       bool `json:"alertSound"`

	// ---- 看板 / 快讯 / 历史数据 / 标签(schema 4)----
	// HomeView 主窗口打开时先显示:"board" 看板、"" 上次的标的。
	HomeView string `json:"homeView"`
	// KAuction 分时图是否显示集合竞价区。
	KAuction bool `json:"kAuction"`
	// HistAuto 新加入自选的标的是否自动补全全部历史 K 线。
	HistAuto bool `json:"histAuto"`
	// TagsOn 是否显示技术标签;TagShow 详情页头部最多显示几个;TagsOff 被关闭的规则 ID;TagsInList 列表行里也显示最重要的一个。
	TagsOn     bool     `json:"tagsOn"`
	TagShow    int      `json:"tagShow"`
	TagsOff    []string `json:"tagsOff,omitempty"`
	TagsInList bool     `json:"tagsInList"`
	// NewsAlert 快讯系统提醒总开关;NewsScope 提醒范围(important / related / both);NewsKeywords 命中即提醒的关键词;
	// NewsSrcs 启用的快讯源;NewsQuiet 夜间(23:00–07:00)静音;NewsRefresh 轮询间隔(秒)。
	NewsAlert    bool     `json:"newsAlert"`
	NewsScope    string   `json:"newsScope"`
	NewsKeywords string   `json:"newsKeywords"`
	NewsSrcs     []string `json:"newsSrcs"`
	NewsQuiet    bool     `json:"newsQuiet"`
	NewsRefresh  int      `json:"newsRefresh"`
	// BoardMods 看板显示的模块;BoardAIdx 看板 A 股指数(最多 8 个);BoardGlobal 看板海外指数;BoardRefresh 情绪与资金榜刷新间隔(秒)。
	BoardMods    []string `json:"boardMods"`
	BoardAIdx    []string `json:"boardAIdx"`
	BoardGlobal  []string `json:"boardGlobal"`
	BoardRefresh int      `json:"boardRefresh"`
}

// Prefs 偏好存储,并发安全。
type Prefs struct {
	Hub
	mu   sync.Mutex
	path string
	data PrefsData
}

// prefsSchema 当前偏好格式版本。
//
//	2:菜单栏文字改为按涨跌着色的位图,默认只显示「价格 涨跌幅」(不带名称、不带箭头)。
//	3:主窗口分类栏、图表指标、交易时段与提醒相关偏好(缺省值见 applySchema3Defaults)。
//	4:看板、快讯、历史数据、技术标签相关偏好(缺省值见 applySchema4Defaults)。
//	5:技术标签默认关闭「趋势」(见 applySchema5Defaults)。
const prefsSchema = 5

func defaultPrefsData() PrefsData {
	d := PrefsData{
		Schema:           prefsSchema,
		RefreshInterval:  3,
		RedUp:            true,
		MenuBarLabel:     LabelNone,
		TrayContent:      TrayContentSymbol,
		TraySymbol:       "sh000001",
		TrayMetric:       TrayMetricPricePct,
		TrayArrow:        false,
		Pinned:           []string{"sh000001"},
		FloatingStyle:    StyleList,
		FloatingOpacity:  0.85,
		FloatingFade:     true,
		AutoCheckUpdates: true,
	}
	applySchema3Defaults(&d)
	applySchema4Defaults(&d)
	applySchema5Defaults(&d)
	return d
}

// applySchema3Defaults 写入 schema 3 新增偏好的默认值(新装与旧版升级共用)。
func applySchema3Defaults(d *PrefsData) {
	d.CatStyle, d.CatCollapsedStyle, d.CatCollapsed = CatFull, CatRail, false
	d.CatSummary, d.SmartCats = CatSummaryFull, true
	d.SortBy = SortCustom
	d.KInd, d.KAdj = KIndVolume, KAdjQFQ
	d.SessionMark = true
	d.AlertsOn, d.AlertQuietClosed, d.AlertSound = true, true, true
}

// applySchema4Defaults 写入 schema 4 新增偏好的默认值(新装与旧版升级共用)。
func applySchema4Defaults(d *PrefsData) {
	d.HomeView = "board"
	d.KAuction, d.HistAuto = true, true
	d.TagsOn, d.TagShow, d.TagsOff, d.TagsInList = true, 2, []string{"trend"}, true
	d.NewsAlert, d.NewsScope, d.NewsKeywords = true, "important", "降息,回购,立案"
	d.NewsSrcs, d.NewsQuiet, d.NewsRefresh = []string{"sina", "jqka", "wscn"}, true, 30
	d.BoardMods = []string{"aidx", "sentiment", "flow", "rank", "global", "commodity"}
	d.BoardAIdx = []string{"sh000001", "sz399001", "sz399006", "sh000688", "sh000300", "sh000905", "sh000852", "bj899050"}
	d.BoardGlobal = []string{"fu100.HSI", "fu100.HSTECH", "fu100.DJIA", "fu100.NDX", "fu100.SPX", "fu100.N225", "fu100.KS11", "fu100.GDAXI", "fu100.FTSE", "fu100.FCHI"}
	d.BoardRefresh = 60
}

// applySchema5Defaults 写入 schema 5 新增偏好(趋势标签默认关闭)。
func applySchema5Defaults(d *PrefsData) {
	if !slices.Contains(d.TagsOff, "trend") {
		d.TagsOff = append(d.TagsOff, "trend")
	}
}

func normalizePrefs(d *PrefsData) {
	// 旧版(1.0)偏好没有 TrayContent:把紧凑 / 轮播迁移到新字段,新开关取默认值。
	if d.TrayContent == "" {
		d.TrayContent = TrayContentSymbol
		if d.MenuBarRotate && len(d.Pinned) > 1 {
			d.TrayContent = TrayContentRotate
		}
		d.TrayMetric = TrayMetricPricePct
	}
	// 一次性迁移到 schema 2:新的菜单栏文字风格是「价格 涨跌幅」按涨跌着色,
	// 名称与箭头默认都不显示(设置里仍可再打开)。
	if d.Schema < 2 {
		d.MenuBarLabel = LabelNone
		d.TrayArrow = false
	}
	// schema 3:新增的开关类偏好以「旧文件里没有」为信号写入默认值(零值 false 对它们不合适)。
	if d.Schema < 3 {
		applySchema3Defaults(d)
	}
	// schema 4:看板 / 快讯 / 历史数据 / 技术标签的开关同样以「旧文件里没有」为信号写入默认值。
	if d.Schema < 4 {
		applySchema4Defaults(d)
	}
	// schema 5:老用户升级后默认关闭趋势标签。
	if d.Schema < 5 {
		applySchema5Defaults(d)
	}
	d.Schema = prefsSchema
	normalizeCategoryPrefs(d)
	normalizeMarketPrefs(d)
	if d.MenuBarCompact {
		d.MenuBarLabel = LabelNone
	}
	d.MenuBarCompact, d.MenuBarRotate = false, false
	switch d.TrayContent {
	case TrayContentSymbol, TrayContentRotate, TrayContentIcon:
	default:
		d.TrayContent = TrayContentSymbol
	}
	switch d.TrayMetric {
	case TrayMetricPricePct, TrayMetricPrice, TrayMetricPct, TrayMetricChangePct:
	default:
		d.TrayMetric = TrayMetricPricePct
	}
	if !intervalAllowed(d.RefreshInterval) {
		d.RefreshInterval = 3
	}
	if d.MenuBarLabel != LabelName && d.MenuBarLabel != LabelCode && d.MenuBarLabel != LabelNone {
		d.MenuBarLabel = LabelNone
	}
	switch d.FloatingStyle {
	case StyleCapsule, StyleList, StyleCard:
	default:
		d.FloatingStyle = StyleList
	}
	if d.FloatingOpacity < 0.3 || d.FloatingOpacity > 1.0 {
		if d.FloatingOpacity == 0 {
			d.FloatingOpacity = 0.85
		} else {
			if d.FloatingOpacity < 0.3 {
				d.FloatingOpacity = 0.3
			}
			if d.FloatingOpacity > 1.0 {
				d.FloatingOpacity = 1.0
			}
		}
	}
	if len(d.Pinned) > MaxPinned {
		d.Pinned = append([]string(nil), d.Pinned[len(d.Pinned)-MaxPinned:]...)
	}
	if d.Appearance != "light" && d.Appearance != "dark" {
		d.Appearance = ""
	}
	d.Pinned = dedupeStrings(d.Pinned)
	d.FloatingSymbols = dedupeStrings(d.FloatingSymbols)
	// 指定标的必须在菜单栏标的里,否则回落到第一只。
	if !slices.Contains(d.Pinned, d.TraySymbol) {
		d.TraySymbol = ""
		if len(d.Pinned) > 0 {
			d.TraySymbol = d.Pinned[0]
		}
	}
}

// normalizeMarketPrefs 校正看板 / 快讯相关偏好的取值范围。
func normalizeMarketPrefs(d *PrefsData) {
	if d.HomeView != "board" && d.HomeView != "" {
		d.HomeView = "board"
	}
	if d.TagShow < 1 || d.TagShow > 6 {
		d.TagShow = 2
	}
	switch d.NewsScope {
	case "important", "related", "both":
	default:
		d.NewsScope = "important"
	}
	switch d.NewsRefresh {
	case 15, 30, 60, 120:
	default:
		d.NewsRefresh = 30
	}
	switch d.BoardRefresh {
	case 30, 60, 120:
	default:
		d.BoardRefresh = 60
	}
	if len(d.BoardAIdx) > 8 {
		d.BoardAIdx = d.BoardAIdx[:8]
	}
	d.BoardMods = dedupeStrings(d.BoardMods)
	d.BoardAIdx = dedupeStrings(d.BoardAIdx)
	d.BoardGlobal = dedupeStrings(d.BoardGlobal)
	d.NewsSrcs = dedupeStrings(d.NewsSrcs)
	d.TagsOff = dedupeStrings(d.TagsOff)
}

func intervalAllowed(v int) bool {
	for _, n := range AllowedIntervals {
		if n == v {
			return true
		}
	}
	return false
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func copyPrefsData(d PrefsData) PrefsData {
	out := d
	out.Pinned = append([]string(nil), d.Pinned...)
	out.FloatingSymbols = append([]string(nil), d.FloatingSymbols...)
	out.TagsOff = append([]string(nil), d.TagsOff...)
	out.NewsSrcs = append([]string(nil), d.NewsSrcs...)
	out.BoardMods = append([]string(nil), d.BoardMods...)
	out.BoardAIdx = append([]string(nil), d.BoardAIdx...)
	out.BoardGlobal = append([]string(nil), d.BoardGlobal...)
	if d.FloatingOriginX != nil {
		v := *d.FloatingOriginX
		out.FloatingOriginX = &v
	}
	if d.FloatingOriginY != nil {
		v := *d.FloatingOriginY
		out.FloatingOriginY = &v
	}
	return out
}

// NewPrefs 从 path(JSON) 读取;文件不存在使用默认值。
// path 为空表示仅内存(测试用)。
func NewPrefs(path string) (*Prefs, error) {
	p := &Prefs{path: path, data: defaultPrefsData()}
	if path == "" {
		return p, nil
	}
	var loaded PrefsData
	exists, err := loadJSONFile(path, &loaded)
	if err != nil {
		// 损坏已备份为 .corrupt,继续用默认值
		return p, nil
	}
	if exists {
		p.data = loaded
		normalizePrefs(&p.data)
	}
	return p, nil
}

// Get 返回偏好副本(切片深拷贝)。
func (p *Prefs) Get() PrefsData {
	p.mu.Lock()
	defer p.mu.Unlock()
	return copyPrefsData(p.data)
}

// Update 在锁内修改→校验归一→保存→Notify。
func (p *Prefs) Update(fn func(*PrefsData)) {
	if fn == nil {
		return
	}
	p.mu.Lock()
	fn(&p.data)
	normalizePrefs(&p.data)
	snap := copyPrefsData(p.data)
	path := p.path
	p.mu.Unlock()
	saveJSONFile(path, snap)
	p.Notify()
}

// IsPinned 是否已固定在菜单栏。
func (p *Prefs) IsPinned(sym data.Symbol) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	full := sym.Full()
	for _, s := range p.data.Pinned {
		if s == full {
			return true
		}
	}
	return false
}

// TogglePinned 切换菜单栏固定;超过上限挤掉最早的一只。
func (p *Prefs) TogglePinned(sym data.Symbol) {
	full := sym.Full()
	p.Update(func(d *PrefsData) {
		for i, s := range d.Pinned {
			if s == full {
				d.Pinned = append(d.Pinned[:i], d.Pinned[i+1:]...)
				return
			}
		}
		d.Pinned = append(d.Pinned, full)
		for len(d.Pinned) > MaxPinned {
			d.Pinned = d.Pinned[1:]
		}
		// 「指定标的」模式下,刚固定的标的就是用户想在菜单栏看到的那一只。
		if d.TrayContent == TrayContentSymbol {
			d.TraySymbol = full
		}
	})
}

// IsInFloating 是否在悬浮窗监控列表中。
func (p *Prefs) IsInFloating(sym data.Symbol) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	full := sym.Full()
	for _, s := range p.data.FloatingSymbols {
		if s == full {
			return true
		}
	}
	return false
}

// ToggleFloating 切换悬浮窗监控。
func (p *Prefs) ToggleFloating(sym data.Symbol) {
	full := sym.Full()
	p.Update(func(d *PrefsData) {
		for i, s := range d.FloatingSymbols {
			if s == full {
				d.FloatingSymbols = append(d.FloatingSymbols[:i], d.FloatingSymbols[i+1:]...)
				return
			}
		}
		d.FloatingSymbols = append(d.FloatingSymbols, full)
	})
}

// Forget 自选被删除时,从固定与悬浮列表移除。
func (p *Prefs) Forget(sym data.Symbol) {
	full := sym.Full()
	p.Update(func(d *PrefsData) {
		d.Pinned = filterOut(d.Pinned, full)
		d.FloatingSymbols = filterOut(d.FloatingSymbols, full)
	})
}

func filterOut(list []string, val string) []string {
	out := list[:0]
	for _, s := range list {
		if s != val {
			out = append(out, s)
		}
	}
	return out
}

// exportSettings 导出可迁移的偏好(不含摸鱼、登录项、窗口位置等)。
func (p *Prefs) exportSettings() BackupSettings {
	d := p.Get()
	return BackupSettings{
		RefreshInterval:      &d.RefreshInterval,
		RedUp:                &d.RedUp,
		MenuBarLabel:         ptrString(string(legacyLabel(d.MenuBarLabel))),
		MenuBarCompact:       boolPtr(d.MenuBarLabel == LabelNone),
		MenuBarRotate:        boolPtr(d.TrayContent == TrayContentRotate),
		TrayContent:          ptrString(string(d.TrayContent)),
		TraySymbol:           ptrString(d.TraySymbol),
		TrayMetric:           ptrString(string(d.TrayMetric)),
		TrayArrow:            &d.TrayArrow,
		TrayIconTint:         &d.TrayIconTint,
		MenuBarLabelV2:       ptrString(string(d.MenuBarLabel)),
		PinnedSymbols:        append([]string(nil), d.Pinned...),
		PopoverMinimal:       &d.PopoverMinimal,
		FloatingStyle:        ptrString(string(d.FloatingStyle)),
		FloatingSymbols:      append([]string(nil), d.FloatingSymbols...),
		FloatingOpacity:      &d.FloatingOpacity,
		FloatingFade:         &d.FloatingFade,
		FloatingClickThrough: &d.FloatingClickThrough,
		AutoCheckUpdates:     &d.AutoCheckUpdates,
	}
}

// applyImportedSettings 只覆盖备份里存在且合法的字段。
func (p *Prefs) applyImportedSettings(s BackupSettings) {
	s = sanitizeBackupSettings(s)
	p.Update(func(d *PrefsData) {
		if s.RefreshInterval != nil {
			d.RefreshInterval = *s.RefreshInterval
		}
		if s.RedUp != nil {
			d.RedUp = *s.RedUp
		}
		// 先应用旧版字段(1.0 及 Swift 版备份),再让新字段覆盖。
		if s.MenuBarLabel != nil {
			d.MenuBarLabel = LabelMode(*s.MenuBarLabel)
		}
		if s.MenuBarCompact != nil && *s.MenuBarCompact {
			d.MenuBarLabel = LabelNone
		}
		if s.MenuBarRotate != nil {
			if *s.MenuBarRotate {
				d.TrayContent = TrayContentRotate
			} else if d.TrayContent == TrayContentRotate {
				d.TrayContent = TrayContentSymbol
			}
		}
		if s.MenuBarLabelV2 != nil {
			d.MenuBarLabel = LabelMode(*s.MenuBarLabelV2)
		}
		if s.PinnedSymbols != nil {
			d.Pinned = append([]string(nil), s.PinnedSymbols...)
		}
		if s.TrayContent != nil {
			d.TrayContent = TrayContent(*s.TrayContent)
		}
		if s.TraySymbol != nil {
			d.TraySymbol = *s.TraySymbol
		}
		if s.TrayMetric != nil {
			d.TrayMetric = TrayMetric(*s.TrayMetric)
		}
		if s.TrayArrow != nil {
			d.TrayArrow = *s.TrayArrow
		}
		if s.TrayIconTint != nil {
			d.TrayIconTint = *s.TrayIconTint
		}
		if s.PopoverMinimal != nil {
			d.PopoverMinimal = *s.PopoverMinimal
		}
		if s.FloatingStyle != nil {
			fs := FloatingStyle(*s.FloatingStyle)
			if fs == StyleCapsule || fs == StyleList || fs == StyleCard {
				d.FloatingStyle = fs
			}
		}
		if s.FloatingSymbols != nil {
			d.FloatingSymbols = append([]string(nil), s.FloatingSymbols...)
		}
		if s.FloatingOpacity != nil {
			d.FloatingOpacity = *s.FloatingOpacity
		}
		if s.FloatingFade != nil {
			d.FloatingFade = *s.FloatingFade
		}
		if s.FloatingClickThrough != nil {
			d.FloatingClickThrough = *s.FloatingClickThrough
		}
		if s.AutoCheckUpdates != nil {
			d.AutoCheckUpdates = *s.AutoCheckUpdates
		}
	})
}

func ptrString(s string) *string { return &s }
func boolPtr(b bool) *bool       { return &b }

// legacyLabel 旧版只认识 name / code,「不显示」导出为 name 并另用 compact 表达。
func legacyLabel(l LabelMode) LabelMode {
	if l == LabelNone {
		return LabelName
	}
	return l
}

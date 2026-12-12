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
const prefsSchema = 3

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
	return d
}

// applySchema3Defaults 写入 schema 3 新增偏好的默认值(新装与旧版升级共用)。
func applySchema3Defaults(d *PrefsData) {
	d.CatStyle, d.CatCollapsedStyle, d.CatCollapsed = CatFull, CatRail, false
	d.CatSummary, d.SmartCats = CatSummaryFull, true
	d.SortBy = SortCustom
	d.KInd, d.KAdj = KIndVolume, KAdjNone
	d.SessionMark = true
	d.AlertsOn, d.AlertQuietClosed, d.AlertSound = true, true, true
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
	d.Schema = prefsSchema
	normalizeCategoryPrefs(d)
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

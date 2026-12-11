package core

import (
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// WatchItem 自选条目。
type WatchItem struct {
	ID     string      `json:"id"`
	Symbol data.Symbol `json:"symbol"`
	Name   string      `json:"name"`
	Pinyin string      `json:"pinyin,omitempty"`
}

// WatchGroup 自选分组。
type WatchGroup struct {
	ID    string      `json:"id"`
	Name  string      `json:"name"`
	Items []WatchItem `json:"items"`
}

// ImportResult 导入自选的结果计数。
type ImportResult struct {
	AddedGroups  int
	AddedItems   int
	SkippedItems int
}

type watchlistFile struct {
	CatalogVersion      int          `json:"catalogVersion"`
	LegacyFuturesSeeded bool         `json:"legacyFuturesSeeded"`
	Groups              []watchGroup `json:"groups"`
}

type watchGroup struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Items []watchlistItem `json:"items"`
}

type watchlistItem struct {
	ID     string `json:"id"`
	Symbol string `json:"symbol"`
	Name   string `json:"name"`
	Pinyin string `json:"pinyin,omitempty"`
}

const watchlistCatalogVersion = 3

// Watchlist 自选与分组,并发安全。
type Watchlist struct {
	Hub
	mu                  sync.Mutex
	path                string
	groups              []watchGroup
	catalogVersion      int
	legacyFuturesSeeded bool
}

// NewWatchlist 从 path(JSON) 读取;首次按预置分组种子写入。
func NewWatchlist(path string) (*Watchlist, error) {
	w := &Watchlist{path: path}
	if path == "" {
		w.seedIfNeeded()
		return w, nil
	}
	var file watchlistFile
	exists, err := loadJSONFile(path, &file)
	if err != nil {
		w.seedIfNeeded()
		w.saveUnlocked()
		return w, nil
	}
	if exists {
		w.groups = file.Groups
		w.catalogVersion = file.CatalogVersion
		w.legacyFuturesSeeded = file.LegacyFuturesSeeded
	} else {
		w.seedIfNeeded()
	}
	if path != "" {
		w.migrateCatalogGroupsIfNeeded()
		if !exists {
			w.saveUnlocked()
		}
	}
	return w, nil
}

func (w *Watchlist) seedIfNeeded() {
	if len(w.groups) > 0 {
		return
	}
	w.groups = defaultSeedGroups()
	w.catalogVersion = watchlistCatalogVersion
}

func defaultSeedGroups() []watchGroup {
	type pair struct {
		sym, name, py string
	}
	seeds := []struct {
		name  string
		items []pair
	}{
		{"自选A", []pair{
			{"sh600519", "贵州茅台", "gzmt"},
			{"sh000001", "上证指数", "szzs"},
			{"sz399001", "深证成指", "szcz"},
			{"sz399006", "创业板指", "cybz"},
			{"sh000300", "沪深300", "hs300"},
			{"sh588170", "科创半导体", "kcbdt"},
		}},
	}
	seedByName := map[string][]pair{}
	for _, seed := range data.FuturesGroupSeeds() {
		var items []pair
		for _, p := range seed.Presets {
			sym, ok := data.ParseSymbol("fu" + p.Secid)
			if !ok {
				continue
			}
			items = append(items, pair{sym.Full(), p.Name, strings.ToLower(p.Pinyin)})
		}
		if len(items) > 0 {
			seedByName[seed.Name] = items
		}
	}
	fallback := map[string][]seedPreset{
		"贵金属":  fallbackPrecious(),
		"全球指数": fallbackGlobal(),
		"期货":   fallbackFutures(),
	}
	for _, name := range []string{"贵金属", "全球指数", "期货"} {
		items := seedByName[name]
		if len(items) == 0 {
			for _, p := range fallback[name] {
				items = append(items, pair{p.sym, p.name, p.py})
			}
		}
		if len(items) == 0 {
			continue
		}
		seeds = append(seeds, struct {
			name  string
			items []pair
		}{name, items})
	}
	var out []watchGroup
	for _, s := range seeds {
		g := watchGroup{ID: uuid.NewString(), Name: s.name}
		for _, it := range s.items {
			g.Items = append(g.Items, watchlistItem{
				ID: uuid.NewString(), Symbol: it.sym, Name: it.name, Pinyin: it.py,
			})
		}
		out = append(out, g)
	}
	return out
}

type seedPreset struct{ sym, name, py string }

func fallbackPrecious() []seedPreset {
	return []seedPreset{
		{"fu101.GC00Y", "纽约金", "nyj"},
		{"fu122.XAU", "伦敦金", "ldj"},
		{"fu101.SI00Y", "纽约银", "nyy"},
		{"fu122.XAG", "伦敦银", "ldy"},
		{"fu113.aum", "沪金主连", "hjzl"},
		{"fu113.agm", "沪银主连", "hyzl"},
		{"fu999.XAUUSD", "现货黄金", "xhhj"},
	}
}

func fallbackGlobal() []seedPreset {
	return []seedPreset{
		{"fu100.DJIA", "道琼斯", "dqs"},
		{"fu100.NDX", "纳斯达克", "nsdk"},
		{"fu100.SPX", "标普500", "bp500"},
		{"fu100.N225", "日经225", "rj225"},
		{"fu100.KS11", "韩国KOSPI", "hgkospi"},
		{"fu100.KQ11", "韩国KOSDAQ", "hgkosdaq"},
	}
}

func fallbackFutures() []seedPreset {
	return []seedPreset{
		{"fu113.cum", "沪铜主连", "htzl"},
		{"fu109.LCPT", "伦铜", "lt"},
		{"fu101.HG00Y", "COMEX铜", "comext"},
		{"fu114.jmm", "焦煤主连", "jmzl"},
		{"fu114.jm", "焦炭主连", "jtzl"},
	}
}

func (w *Watchlist) migrateCatalogGroupsIfNeeded() {
	if w.catalogVersion >= watchlistCatalogVersion {
		return
	}
	changed := false
	// v3: 现货黄金补进已有的「贵金属」分组
	if g := w.findGroupEntity("贵金属"); g != nil {
		gold := "fu999.XAUUSD"
		if !w.ownsSymbolFull(gold) {
			g.Items = append(g.Items, watchlistItem{
				ID: uuid.NewString(), Symbol: gold, Name: "现货黄金", Pinyin: "xhhj",
			})
			changed = true
		}
	}
	legacy := w.legacyFuturesSeeded
	owned := w.allSymbolFulls()
	for _, seed := range data.FuturesGroupSeeds() {
		if seed.Name == "期货" && legacy {
			continue
		}
		if w.findGroupEntity(seed.Name) != nil {
			continue
		}
		var presets []watchlistItem
		for _, p := range seed.Presets {
			sym, ok := data.ParseSymbol("fu" + p.Secid)
			if !ok {
				continue
			}
			full := sym.Full()
			if owned[full] {
				continue
			}
			presets = append(presets, watchlistItem{
				ID: uuid.NewString(), Symbol: full, Name: p.Name, Pinyin: strings.ToLower(p.Pinyin),
			})
			owned[full] = true
		}
		if len(presets) == 0 {
			continue
		}
		w.groups = append(w.groups, watchGroup{ID: uuid.NewString(), Name: seed.Name, Items: presets})
		changed = true
	}
	if len(data.FuturesGroupSeeds()) == 0 {
		// 占位数据层:按 Swift 逻辑补写缺的分组名
		for _, fb := range []struct {
			name string
			list []seedPreset
		}{
			{"期货", fallbackFutures()},
			{"贵金属", fallbackPrecious()},
			{"全球指数", fallbackGlobal()},
		} {
			if fb.name == "期货" && legacy {
				continue
			}
			if w.findGroupEntity(fb.name) != nil {
				continue
			}
			var items []watchlistItem
			for _, p := range fb.list {
				if owned[p.sym] {
					continue
				}
				items = append(items, watchlistItem{
					ID: uuid.NewString(), Symbol: p.sym, Name: p.name, Pinyin: p.py,
				})
				owned[p.sym] = true
			}
			if len(items) == 0 {
				continue
			}
			w.groups = append(w.groups, watchGroup{ID: uuid.NewString(), Name: fb.name, Items: items})
			changed = true
		}
	}
	w.catalogVersion = watchlistCatalogVersion
	if changed {
		w.saveUnlocked()
	}
}

func (w *Watchlist) findGroupEntity(name string) *watchGroup {
	for i := range w.groups {
		if w.groups[i].Name == name {
			return &w.groups[i]
		}
	}
	return nil
}

func (w *Watchlist) ownsSymbolFull(full string) bool {
	return w.allSymbolFulls()[full]
}

func (w *Watchlist) allSymbolFulls() map[string]bool {
	m := make(map[string]bool)
	for _, g := range w.groups {
		for _, it := range g.Items {
			m[it.Symbol] = true
		}
	}
	return m
}

func (w *Watchlist) saveUnlocked() {
	if w.path == "" {
		return
	}
	saveJSONFile(w.path, watchlistFile{
		CatalogVersion:      w.catalogVersion,
		LegacyFuturesSeeded: w.legacyFuturesSeeded,
		Groups:              w.groups,
	})
}

func (w *Watchlist) persist() {
	w.mu.Lock()
	w.saveUnlocked()
	w.mu.Unlock()
	w.Notify()
}

// Groups 返回分组深拷贝快照。
func (w *Watchlist) Groups() []WatchGroup {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.snapshotGroups()
}

func (w *Watchlist) snapshotGroups() []WatchGroup {
	out := make([]WatchGroup, len(w.groups))
	for i, g := range w.groups {
		wg := WatchGroup{ID: g.ID, Name: g.Name}
		for _, it := range g.Items {
			sym, ok := data.ParseSymbol(it.Symbol)
			if !ok {
				continue
			}
			wg.Items = append(wg.Items, WatchItem{
				ID: it.ID, Symbol: sym, Name: it.Name, Pinyin: it.Pinyin,
			})
		}
		out[i] = wg
	}
	return out
}

// Symbols 全部去重标的(按分组顺序)。
func (w *Watchlist) Symbols() []data.Symbol {
	w.mu.Lock()
	defer w.mu.Unlock()
	seen := make(map[string]struct{})
	var out []data.Symbol
	for _, g := range w.groups {
		for _, it := range g.Items {
			if _, ok := seen[it.Symbol]; ok {
				continue
			}
			seen[it.Symbol] = struct{}{}
			if sym, ok := data.ParseSymbol(it.Symbol); ok {
				out = append(out, sym)
			}
		}
	}
	return out
}

// ContainsIn 指定分组是否包含标的。
func (w *Watchlist) ContainsIn(sym data.Symbol, groupID string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	full := sym.Full()
	for _, g := range w.groups {
		if g.ID != groupID {
			continue
		}
		for _, it := range g.Items {
			if it.Symbol == full {
				return true
			}
		}
		return false
	}
	return false
}

// ContainsAnywhere 全局是否包含标的。
func (w *Watchlist) ContainsAnywhere(sym data.Symbol) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	full := sym.Full()
	for _, g := range w.groups {
		for _, it := range g.Items {
			if it.Symbol == full {
				return true
			}
		}
	}
	return false
}

// Item 按 id 查找条目。
func (w *Watchlist) Item(id string) (WatchItem, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, g := range w.groups {
		for _, it := range g.Items {
			if it.ID == id {
				sym, ok := data.ParseSymbol(it.Symbol)
				if !ok {
					return WatchItem{}, false
				}
				return WatchItem{ID: it.ID, Symbol: sym, Name: it.Name, Pinyin: it.Pinyin}, true
			}
		}
	}
	return WatchItem{}, false
}

// FirstItem 按标的查找首个条目。
func (w *Watchlist) FirstItem(sym data.Symbol) (WatchItem, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	full := sym.Full()
	for _, g := range w.groups {
		for _, it := range g.Items {
			if it.Symbol == full {
				s, ok := data.ParseSymbol(it.Symbol)
				if !ok {
					return WatchItem{}, false
				}
				return WatchItem{ID: it.ID, Symbol: s, Name: it.Name, Pinyin: it.Pinyin}, true
			}
		}
	}
	return WatchItem{}, false
}

// GroupOf 第一个包含该标的的分组(仅 ID/Name)。
func (w *Watchlist) GroupOf(sym data.Symbol) (WatchGroup, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	full := sym.Full()
	for _, g := range w.groups {
		for _, it := range g.Items {
			if it.Symbol == full {
				return WatchGroup{ID: g.ID, Name: g.Name}, true
			}
		}
	}
	return WatchGroup{}, false
}

// Add 加入自选;groupID 为空则第一个分组;已存在返回 false。
func (w *Watchlist) Add(sym data.Symbol, name, pinyin, groupID string) bool {
	w.mu.Lock()
	gi := 0
	if groupID != "" {
		found := false
		for i, g := range w.groups {
			if g.ID == groupID {
				gi = i
				found = true
				break
			}
		}
		if !found {
			w.mu.Unlock()
			return false
		}
	}
	full := sym.Full()
	for _, it := range w.groups[gi].Items {
		if it.Symbol == full {
			w.mu.Unlock()
			return false
		}
	}
	if pinyin == "" {
		pinyin = PinyinInitials(name)
	}
	w.groups[gi].Items = append(w.groups[gi].Items, watchlistItem{
		ID: uuid.NewString(), Symbol: full, Name: name, Pinyin: strings.ToLower(pinyin),
	})
	ok := true
	w.mu.Unlock()
	w.persist()
	return ok
}

// Remove 移除条目。
func (w *Watchlist) Remove(itemID string) {
	w.mu.Lock()
	for gi := range w.groups {
		items := w.groups[gi].Items
		for ii, it := range items {
			if it.ID == itemID {
				w.groups[gi].Items = append(items[:ii], items[ii+1:]...)
				w.mu.Unlock()
				w.persist()
				return
			}
		}
	}
	w.mu.Unlock()
}

// MoveItem 组内/跨组重排,toIndex 为目标组内插入下标。
func (w *Watchlist) MoveItem(itemID string, toGroupID string, toIndex int) {
	w.mu.Lock()
	var srcG, srcI int = -1, -1
	var moving watchlistItem
	for gi, g := range w.groups {
		for ii, it := range g.Items {
			if it.ID == itemID {
				srcG, srcI = gi, ii
				moving = it
				break
			}
		}
		if srcG >= 0 {
			break
		}
	}
	if srcG < 0 {
		w.mu.Unlock()
		return
	}
	dstG := -1
	for i, g := range w.groups {
		if g.ID == toGroupID {
			dstG = i
			break
		}
	}
	if dstG < 0 {
		w.mu.Unlock()
		return
	}
	if srcG != dstG {
		for _, it := range w.groups[dstG].Items {
			if it.Symbol == moving.Symbol {
				w.mu.Unlock()
				return
			}
		}
	}
	// 从源组移除
	srcItems := append([]watchlistItem(nil), w.groups[srcG].Items...)
	srcItems = append(srcItems[:srcI], srcItems[srcI+1:]...)
	w.groups[srcG].Items = srcItems
	// 插入目标组
	dstItems := w.groups[dstG].Items
	if srcG == dstG && srcI < toIndex {
		toIndex--
	}
	if toIndex < 0 {
		toIndex = 0
	}
	if toIndex > len(dstItems) {
		toIndex = len(dstItems)
	}
	dstItems = append(dstItems, watchlistItem{})
	copy(dstItems[toIndex+1:], dstItems[toIndex:])
	dstItems[toIndex] = moving
	w.groups[dstG].Items = dstItems
	w.mu.Unlock()
	w.persist()
}

// AddGroup 新建分组;空名或重名返回 false。
func (w *Watchlist) AddGroup(name string) (string, bool) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", false
	}
	w.mu.Lock()
	for _, g := range w.groups {
		if g.Name == trimmed {
			w.mu.Unlock()
			return "", false
		}
	}
	id := uuid.NewString()
	w.groups = append(w.groups, watchGroup{ID: id, Name: trimmed})
	w.mu.Unlock()
	w.persist()
	return id, true
}

// RenameGroup 重命名分组。
func (w *Watchlist) RenameGroup(id, name string) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return
	}
	w.mu.Lock()
	for i := range w.groups {
		if w.groups[i].ID == id {
			w.groups[i].Name = trimmed
			break
		}
	}
	w.mu.Unlock()
	w.persist()
}

// DeleteGroup 删除分组;至少保留一个。
func (w *Watchlist) DeleteGroup(id string) {
	w.mu.Lock()
	if len(w.groups) <= 1 {
		w.mu.Unlock()
		return
	}
	for i, g := range w.groups {
		if g.ID == id {
			w.groups = append(w.groups[:i], w.groups[i+1:]...)
			break
		}
	}
	w.mu.Unlock()
	w.persist()
}

// MoveGroup 分组排序。
func (w *Watchlist) MoveGroup(id string, toIndex int) {
	w.mu.Lock()
	from := -1
	for i, g := range w.groups {
		if g.ID == id {
			from = i
			break
		}
	}
	if from < 0 {
		w.mu.Unlock()
		return
	}
	g := w.groups[from]
	w.groups = append(w.groups[:from], w.groups[from+1:]...)
	if toIndex < 0 {
		toIndex = 0
	}
	if toIndex > len(w.groups) {
		toIndex = len(w.groups)
	}
	head := append([]watchGroup(nil), w.groups[:toIndex]...)
	tail := w.groups[toIndex:]
	w.groups = append(append(head, g), tail...)
	w.mu.Unlock()
	w.persist()
}

// ImportGroups 导入备份分组;mode 为合并或替换。
func (w *Watchlist) ImportGroups(groups []BackupGroup, mode ImportMode) ImportResult {
	var res ImportResult
	if len(groups) == 0 {
		return res
	}
	w.mu.Lock()
	if mode == ImportReplace {
		w.groups = nil
	}
	existing := append([]watchGroup(nil), w.groups...)
	for _, bg := range groups {
		trimName := strings.TrimSpace(bg.Name)
		if trimName == "" {
			continue
		}
		var entity *watchGroup
		for i := range existing {
			if existing[i].Name == trimName {
				entity = &existing[i]
				break
			}
		}
		if entity == nil {
			ng := watchGroup{ID: uuid.NewString(), Name: trimName}
			existing = append(existing, ng)
			entity = &existing[len(existing)-1]
			res.AddedGroups++
		}
		owned := make(map[string]struct{})
		for _, it := range entity.Items {
			owned[it.Symbol] = struct{}{}
		}
		for _, bi := range bg.Items {
			sym, ok := data.ParseSymbol(bi.Symbol)
			if !ok {
				continue
			}
			full := sym.Full()
			if _, dup := owned[full]; dup {
				res.SkippedItems++
				continue
			}
			name := strings.TrimSpace(bi.Name)
			if name == "" {
				name = sym.DisplayCode()
			}
			py := PinyinInitials(name)
			entity.Items = append(entity.Items, watchlistItem{
				ID: uuid.NewString(), Symbol: full, Name: name, Pinyin: py,
			})
			owned[full] = struct{}{}
			res.AddedItems++
		}
	}
	w.groups = existing
	w.mu.Unlock()
	w.persist()
	return res
}

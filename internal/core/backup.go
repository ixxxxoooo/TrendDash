package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

const (
	backupFormatID         = "StockMenuBar.backup"
	backupCurrentSchema    = 1
	backupMaxBytes         = 5 * 1024 * 1024
	backupMaxGroups        = 200
	backupMaxItemsPerGroup = 2000
	backupMaxNameLen       = 60
)

// 备份相关错误。
var (
	ErrBackupTooLarge      = errors.New("文件过大,不像是 StockMenuBar 的备份")
	ErrBackupNotBackupFile = errors.New("这不是 StockMenuBar 的备份文件")
	ErrBackupEmpty         = errors.New("备份里没有可导入的自选")
)

// BackupNewerVersionError 备份格式版本高于当前应用。
type BackupNewerVersionError struct{ Version int }

func (e BackupNewerVersionError) Error() string {
	return fmt.Sprintf("备份来自更新版本的应用(格式 v%d),请先更新应用后再导入", e.Version)
}

// BackupItem 备份中的一个自选条目。
type BackupItem struct {
	Symbol string `json:"symbol"`
	Name   string `json:"name"`
}

// BackupGroup 备份中的一个分组。
type BackupGroup struct {
	Name  string       `json:"name"`
	Items []BackupItem `json:"items"`
}

// BackupSettings 备份中的偏好(字段可选)。
type BackupSettings struct {
	RefreshInterval *int    `json:"refreshInterval,omitempty"`
	RedUp           *bool   `json:"redUp,omitempty"`
	MenuBarLabel    *string `json:"menuBarLabel,omitempty"`
	MenuBarCompact  *bool   `json:"menuBarCompact,omitempty"`
	MenuBarRotate   *bool   `json:"menuBarRotate,omitempty"`
	// 以下为 1.1 新增的菜单栏选项;旧版本读取时会忽略。
	MenuBarLabelV2       *string  `json:"menuBarLabelV2,omitempty"`
	TrayContent          *string  `json:"trayContent,omitempty"`
	TraySymbol           *string  `json:"traySymbol,omitempty"`
	TrayMetric           *string  `json:"trayMetric,omitempty"`
	TrayArrow            *bool    `json:"trayArrow,omitempty"`
	TrayIconTint         *bool    `json:"trayIconTint,omitempty"`
	PinnedSymbols        []string `json:"pinnedSymbols,omitempty"`
	PopoverMinimal       *bool    `json:"popoverMinimal,omitempty"`
	FloatingStyle        *string  `json:"floatingStyle,omitempty"`
	FloatingSymbols      []string `json:"floatingSymbols,omitempty"`
	FloatingOpacity      *float64 `json:"floatingOpacity,omitempty"`
	FloatingFade         *bool    `json:"floatingFade,omitempty"`
	FloatingClickThrough *bool    `json:"floatingClickThrough,omitempty"`
	AutoCheckUpdates     *bool    `json:"autoCheckUpdates,omitempty"`
}

// BackupFile 备份文件结构(JSON 字段与 Swift 版一致)。
type BackupFile struct {
	Format        string          `json:"format"`
	SchemaVersion int             `json:"schemaVersion"`
	AppVersion    string          `json:"appVersion"`
	ExportedAt    time.Time       `json:"exportedAt"`
	Watchlist     []BackupGroup   `json:"watchlist"`
	Settings      *BackupSettings `json:"settings,omitempty"`
}

// ParsedBackup 解析并清洗后的备份。
type ParsedBackup struct {
	File    BackupFile
	Dropped int
}

// BackupImportSummary 导入结果摘要。
type BackupImportSummary struct {
	GroupsAdded     int
	ItemsAdded      int
	ItemsSkipped    int
	DroppedItems    int
	SettingsApplied bool
}

// Text 面向用户的一句话描述。
func (s BackupImportSummary) Text() string {
	parts := []string{fmt.Sprintf("新增 %d 个分组、%d 个自选", s.GroupsAdded, s.ItemsAdded)}
	if s.ItemsSkipped > 0 {
		parts = append(parts, fmt.Sprintf("%d 个已存在而跳过", s.ItemsSkipped))
	}
	if s.DroppedItems > 0 {
		parts = append(parts, fmt.Sprintf("%d 个无法识别而丢弃", s.DroppedItems))
	}
	if s.SettingsApplied {
		parts = append(parts, "已应用偏好设置")
	}
	return "导入完成:" + strings.Join(parts, ",")
}

// MakeBackup 由当前自选与偏好生成备份。
func MakeBackup(wl *Watchlist, prefs *Prefs, appVersion string, now time.Time) BackupFile {
	groups := wl.Groups()
	bl := make([]BackupGroup, len(groups))
	for i, g := range groups {
		items := make([]BackupItem, len(g.Items))
		for j, it := range g.Items {
			items[j] = BackupItem{Symbol: it.Symbol.Full(), Name: it.Name}
		}
		bl[i] = BackupGroup{Name: g.Name, Items: items}
	}
	var settings *BackupSettings
	if prefs != nil {
		s := prefs.exportSettings()
		settings = &s
	}
	return BackupFile{
		Format:        backupFormatID,
		SchemaVersion: backupCurrentSchema,
		AppVersion:    appVersion,
		ExportedAt:    now,
		Watchlist:     bl,
		Settings:      settings,
	}
}

// EncodeBackup 编码为 JSON(缩进 + ISO8601 时间)。
func EncodeBackup(f BackupFile) ([]byte, error) {
	if f.Format == "" {
		f.Format = backupFormatID
	}
	if f.SchemaVersion == 0 {
		f.SchemaVersion = backupCurrentSchema
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(f); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ParseBackup 解码并清洗;体积上限 5MB。
func ParseBackup(raw []byte) (ParsedBackup, error) {
	if len(raw) > backupMaxBytes {
		return ParsedBackup{}, ErrBackupTooLarge
	}
	var header struct {
		Format        string `json:"format"`
		SchemaVersion int    `json:"schemaVersion"`
	}
	if err := json.Unmarshal(raw, &header); err != nil || header.Format != backupFormatID {
		return ParsedBackup{}, ErrBackupNotBackupFile
	}
	if header.SchemaVersion > backupCurrentSchema {
		return ParsedBackup{}, BackupNewerVersionError{Version: header.SchemaVersion}
	}
	var file BackupFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return ParsedBackup{}, fmt.Errorf("无法读取备份:格式不正确")
	}
	dropped, groups, err := sanitizeWatchlist(file.Watchlist)
	if err != nil {
		return ParsedBackup{}, err
	}
	file.Watchlist = groups
	if file.Settings != nil {
		s := sanitizeBackupSettings(*file.Settings)
		file.Settings = &s
	}
	return ParsedBackup{File: file, Dropped: dropped}, nil
}

func sanitizeWatchlist(in []BackupGroup) (dropped int, out []BackupGroup, err error) {
	seenNames := make(map[string]struct{})
	limit := len(in)
	if limit > backupMaxGroups {
		limit = backupMaxGroups
	}
	for _, group := range in[:limit] {
		name := trimName(group.Name)
		if name == "" {
			continue
		}
		if _, dup := seenNames[name]; dup {
			continue
		}
		seenNames[name] = struct{}{}
		seenSym := make(map[string]struct{})
		var items []BackupItem
		itemLimit := len(group.Items)
		if itemLimit > backupMaxItemsPerGroup {
			itemLimit = backupMaxItemsPerGroup
		}
		for _, item := range group.Items[:itemLimit] {
			sym, ok := data.ParseSymbol(item.Symbol)
			if !ok {
				dropped++
				continue
			}
			full := sym.Full()
			if _, dup := seenSym[full]; dup {
				continue
			}
			seenSym[full] = struct{}{}
			nm := trimName(item.Name)
			if nm == "" {
				nm = sym.DisplayCode()
			}
			items = append(items, BackupItem{Symbol: full, Name: nm})
		}
		out = append(out, BackupGroup{Name: name, Items: items})
	}
	if len(out) == 0 {
		return dropped, nil, ErrBackupEmpty
	}
	return dropped, out, nil
}

func trimName(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > backupMaxNameLen {
		s = s[:backupMaxNameLen]
	}
	return s
}

func sanitizeBackupSettings(s BackupSettings) BackupSettings {
	if s.RefreshInterval != nil && !intervalAllowed(*s.RefreshInterval) {
		s.RefreshInterval = nil
	}
	if s.MenuBarLabel != nil {
		if *s.MenuBarLabel != string(LabelName) && *s.MenuBarLabel != string(LabelCode) {
			s.MenuBarLabel = nil
		}
	}
	if s.MenuBarLabelV2 != nil {
		switch LabelMode(*s.MenuBarLabelV2) {
		case LabelName, LabelCode, LabelNone:
		default:
			s.MenuBarLabelV2 = nil
		}
	}
	if s.TrayContent != nil {
		switch TrayContent(*s.TrayContent) {
		case TrayContentSymbol, TrayContentRotate, TrayContentIcon:
		default:
			s.TrayContent = nil
		}
	}
	if s.TrayMetric != nil {
		switch TrayMetric(*s.TrayMetric) {
		case TrayMetricPricePct, TrayMetricPrice, TrayMetricPct, TrayMetricChangePct:
		default:
			s.TrayMetric = nil
		}
	}
	if s.TraySymbol != nil {
		if _, ok := data.ParseSymbol(*s.TraySymbol); !ok {
			s.TraySymbol = nil
		}
	}
	if s.FloatingStyle != nil {
		fs := FloatingStyle(*s.FloatingStyle)
		if fs != StyleCapsule && fs != StyleList && fs != StyleCard {
			s.FloatingStyle = nil
		}
	}
	if s.FloatingOpacity != nil {
		v := *s.FloatingOpacity
		if !isFinite(v) {
			s.FloatingOpacity = nil
		} else {
			clamped := math.Min(math.Max(v, 0.3), 1.0)
			s.FloatingOpacity = &clamped
		}
	}
	if s.PinnedSymbols != nil {
		s.PinnedSymbols = validSymbolList(s.PinnedSymbols, MaxPinned)
	}
	if s.FloatingSymbols != nil {
		s.FloatingSymbols = validSymbolList(s.FloatingSymbols, 0)
	}
	return s
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func validSymbolList(list []string, max int) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, raw := range list {
		sym, ok := data.ParseSymbol(raw)
		if !ok {
			continue
		}
		full := sym.Full()
		if _, dup := seen[full]; dup {
			continue
		}
		seen[full] = struct{}{}
		out = append(out, full)
		if max > 0 && len(out) >= max {
			break
		}
	}
	return out
}

// SuggestedBackupFileName 建议的备份文件名。
func SuggestedBackupFileName(now time.Time) string {
	return fmt.Sprintf("StockMenuBar-backup-%s.json", now.Format("20060102"))
}

// ApplyBackup 导入备份到自选与偏好。
func ApplyBackup(wl *Watchlist, prefs *Prefs, parsed ParsedBackup, mode ImportMode, includeSettings bool) BackupImportSummary {
	imp := wl.ImportGroups(parsed.File.Watchlist, mode)
	sum := BackupImportSummary{
		GroupsAdded:  imp.AddedGroups,
		ItemsAdded:   imp.AddedItems,
		ItemsSkipped: imp.SkippedItems,
		DroppedItems: parsed.Dropped,
	}
	if includeSettings && parsed.File.Settings != nil && prefs != nil {
		prefs.applyImportedSettings(*parsed.File.Settings)
		sum.SettingsApplied = true
	}
	return sum
}

// PreviewBackup 返回导入前摘要(不修改自选)。
func PreviewBackup(wl *Watchlist, parsed ParsedBackup, mode ImportMode) BackupImportSummary {
	tmp := &Watchlist{}
	tmp.groups = cloneGroupsFromWatchlist(wl)
	if mode == ImportReplace {
		tmp.groups = nil
	}
	imp := tmp.ImportGroups(parsed.File.Watchlist, mode)
	return BackupImportSummary{
		GroupsAdded:  imp.AddedGroups,
		ItemsAdded:   imp.AddedItems,
		ItemsSkipped: imp.SkippedItems,
		DroppedItems: parsed.Dropped,
	}
}

func cloneGroupsFromWatchlist(wl *Watchlist) []watchGroup {
	wl.mu.Lock()
	defer wl.mu.Unlock()
	out := make([]watchGroup, len(wl.groups))
	for i, g := range wl.groups {
		out[i] = g
		out[i].Items = append([]watchlistItem(nil), g.Items...)
	}
	return out
}

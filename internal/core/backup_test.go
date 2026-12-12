package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func Test备份往返(t *testing.T) {
	wl, _ := NewWatchlist("")
	p, _ := NewPrefs("")
	p.Update(func(d *PrefsData) {
		d.RefreshInterval = 10
		d.RedUp = false
		d.FloatingOpacity = 0.5
		d.Pinned = []string{"sh600519"}
	})
	now := time.Date(2026, 10, 16, 8, 0, 0, 0, time.UTC)
	file := MakeBackup(wl, p, "1.3.0", now)
	raw, err := EncodeBackup(file)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseBackup(raw)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Dropped != 0 {
		t.Fatalf("dropped=%d", parsed.Dropped)
	}
	if parsed.File.Settings == nil || *parsed.File.Settings.RefreshInterval != 10 {
		t.Fatal("settings interval")
	}
	if len(parsed.File.Watchlist) == 0 {
		t.Fatal("watchlist empty")
	}
}

func Test备份不含机器字段(t *testing.T) {
	wl, _ := NewWatchlist("")
	p, _ := NewPrefs("")
	p.Update(func(d *PrefsData) {
		d.SkippedUpdateVersion = "9.9.9"
		d.LastUpdateCheck = time.Now()
		d.LaunchAtLogin = true
		d.Stealth = true
		x, y := 1.0, 2.0
		d.FloatingOriginX, d.FloatingOriginY = &x, &y
	})
	raw, _ := EncodeBackup(MakeBackup(wl, p, "1", time.Now()))
	text := string(raw)
	for _, bad := range []string{"skippedUpdateVersion", "lastUpdateCheck", "floatingOrigin", "launchAtLogin", "stealth"} {
		if contains(text, bad) {
			t.Fatalf("导出含 %s", bad)
		}
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func TestParseBackup拒绝非法(t *testing.T) {
	if _, err := ParseBackup([]byte("hello")); !errors.Is(err, ErrBackupNotBackupFile) {
		t.Fatalf("err=%v", err)
	}
	header, _ := json.Marshal(map[string]any{
		"format": backupFormatID, "schemaVersion": 99, "watchlist": []any{},
	})
	if _, err := ParseBackup(header); !errors.As(err, new(BackupNewerVersionError)) {
		t.Fatalf("newer err=%v", err)
	}
	big := make([]byte, backupMaxBytes+1)
	if _, err := ParseBackup(big); !errors.Is(err, ErrBackupTooLarge) {
		t.Fatal(err)
	}
}

func TestParseBackup清洗(t *testing.T) {
	obj := map[string]any{
		"format": backupFormatID, "schemaVersion": 1, "appVersion": "1",
		"exportedAt": "2026-10-16T08:00:00Z",
		"watchlist": []any{
			map[string]any{
				"name": " 我的 ",
				"items": []any{
					map[string]string{"symbol": "sh600519", "name": "贵州茅台"},
					map[string]string{"symbol": "sh600519", "name": "重复"},
					map[string]string{"symbol": "bogus", "name": "非法"},
					map[string]string{"symbol": "sz000001", "name": "  "},
				},
			},
			map[string]any{
				"name":  "我的",
				"items": []any{map[string]string{"symbol": "sh600036", "name": "招商银行"}},
			},
		},
	}
	raw, _ := json.Marshal(obj)
	parsed, err := ParseBackup(raw)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Dropped != 1 || len(parsed.File.Watchlist) != 1 {
		t.Fatalf("dropped=%d groups=%d", parsed.Dropped, len(parsed.File.Watchlist))
	}
	g := parsed.File.Watchlist[0]
	if g.Items[1].Name != "000001" {
		t.Fatalf("empty name => display code, got %q", g.Items[1].Name)
	}
}

func Test导入合并与替换(t *testing.T) {
	wl, _ := NewWatchlist("")
	gA := wl.Groups()[0]
	_ = gA
	firstID := wl.Groups()[0].ID
	imp := []BackupGroup{
		{Name: "自选A", Items: []BackupItem{
			{Symbol: "sh600519", Name: "贵州茅台"},
			{Symbol: "sh600036", Name: "招商银行"},
		}},
		{Name: "新分组", Items: []BackupItem{{Symbol: "sh600519", Name: "贵州茅台"}}},
	}
	r := wl.ImportGroups(imp, ImportMerge)
	if r.AddedGroups != 1 || r.AddedItems < 2 || r.SkippedItems < 1 {
		t.Fatalf("merge=%+v", r)
	}
	r2 := wl.ImportGroups(imp, ImportMerge)
	if r2.AddedItems != 0 || r2.SkippedItems == 0 {
		t.Fatalf("second merge=%+v", r2)
	}
	wl2, _ := NewWatchlist("")
	rep := []BackupGroup{{Name: "港美", Items: []BackupItem{
		{Symbol: "sh600036", Name: "招商银行"},
		{Symbol: "sz000001", Name: "平安银行"},
	}}}
	r3 := wl2.ImportGroups(rep, ImportReplace)
	if r3.AddedGroups != 1 || r3.AddedItems != 2 {
		t.Fatalf("replace=%+v", r3)
	}
	if wl2.Groups()[0].Name != "港美" {
		t.Fatal("replace order")
	}
	_ = firstID
}

func TestApplyBackup偏好(t *testing.T) {
	wl, _ := NewWatchlist("")
	p, _ := NewPrefs("")
	p.Update(func(d *PrefsData) { d.RefreshInterval = 5; d.MenuBarLabel = LabelCode })
	s := BackupSettings{RefreshInterval: ptrInt(10), RedUp: ptrBool(false), FloatingStyle: ptrString("card"), FloatingOpacity: ptrFloat(9)}
	file := BackupFile{
		Format: backupFormatID, SchemaVersion: 1, AppVersion: "1",
		ExportedAt: time.Now(),
		Watchlist:  []BackupGroup{{Name: "A", Items: []BackupItem{{Symbol: "sh600519", Name: "茅台"}}}},
		Settings:   &s,
	}
	s = sanitizeBackupSettings(s)
	sum := ApplyBackup(wl, p, ParsedBackup{File: file}, ImportMerge, true)
	if !sum.SettingsApplied || p.Get().RefreshInterval != 10 || p.Get().RedUp {
		t.Fatal("settings not applied")
	}
	if p.Get().MenuBarLabel != LabelCode {
		t.Fatal("未覆盖字段应保持")
	}
}

func ptrInt(v int) *int           { return &v }
func ptrBool(v bool) *bool        { return &v }
func ptrFloat(v float64) *float64 { return &v }

func Test建议文件名(t *testing.T) {
	name := SuggestedBackupFileName(time.Unix(1792000000, 0).UTC())
	if len(name) < 10 || name[len(name)-5:] != ".json" {
		t.Fatal(name)
	}
}

func Test持久化损坏容错(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p.json")
	_ = os.WriteFile(path, []byte("{bad"), 0o644)
	p, err := NewPrefs(path)
	if err != nil {
		t.Fatal(err)
	}
	if p.Get().RefreshInterval != 3 {
		t.Fatal("defaults after corrupt")
	}
}

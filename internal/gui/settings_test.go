package gui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/core"
)

func TestSettingsRenders(t *testing.T) {
	m, tt := newMainTester(t)
	m.Settings.Set(true)
	settle(tt)
	saveShot(t, tt, "settings-top")
	for _, want := range []string{"偏好设置", "交易时段刷新间隔", "红涨绿跌(A 股习惯)", "外观主题", "返回"} {
		if !tt.HasText(want) {
			t.Errorf("设置页缺少 %q", want)
		}
	}
	// 修改刷新间隔 → 偏好落地(先跳到「刷新」分区)。
	m.SettingsJump.Set("refresh")
	settle(tt)
	if err := tt.Click("10 秒"); err != nil {
		t.Fatal(err)
	}
	if got := m.Prefs.Get().RefreshInterval; got != 10 {
		t.Errorf("刷新间隔应为 10,实际 %d", got)
	}
	// 外观手动切换为深色。
	m.SettingsJump.Set("look")
	settle(tt)
	if err := tt.Click("深色"); err != nil {
		t.Fatal(err)
	}
	if m.Prefs.Get().Appearance != "dark" {
		t.Error("外观偏好应为 dark")
	}
	settle(tt)
	saveShot(t, tt, "settings-dark")
	// 开关:摸鱼模式。
	m.UpdatePrefs(func(p *core.PrefsData) { p.Appearance = "" })
	// 跳转到「软件更新」分区。
	if err := tt.Click("软件更新"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	saveShot(t, tt, "settings-jump-update")
}

func TestSettingsUpdateStates(t *testing.T) {
	m, tt := newMainTester(t)
	m.Settings.Set(true)
	settle(tt)
	states := map[string]UpdateState{
		"avail":    {Phase: UpdateAvailable, Version: "1.1.0", Notes: "• 新增:原生重构\n• 修复:悬浮窗抖动"},
		"download": {Phase: UpdateDownloading, Version: "1.1.0", Progress: 42},
		"fail":     {Phase: UpdateFailed, Err: "签名校验失败:下载内容与发布者公钥不匹配,已保持当前版本不变。"},
		"uptodate": {Phase: UpdateUpToDate, CheckedAt: "10月16日 09:30"},
	}
	for name, st := range states {
		m.Update.Set(st)
		settle(tt)
		_ = tt.Click("软件更新")
		settle(tt)
		saveShot(t, tt, "settings-update-"+name)
	}
}

func TestBackupRoundTrip(t *testing.T) {
	m := newTestModel(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "b.json")
	msg := m.ExportBackupTo(path)
	if msg.Err {
		t.Fatal(msg.Text)
	}
	plan, err := m.ReadBackupFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m2 := newTestModel(t)
	plan.Replace = true
	plan.IncludeSettings = true
	if r := m2.ApplyImport(plan); r.Err {
		t.Fatal(r.Text)
	}
	if len(m2.Watch.Groups()) != len(m.Watch.Groups()) {
		t.Errorf("导入后分组数不一致")
	}
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte(`{"hello":1}`), 0o644)
	if _, err := m.ReadBackupFile(bad); err == nil {
		t.Error("非备份文件应当报错")
	}
}

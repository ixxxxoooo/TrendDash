package core

import "testing"

// 从 schema 3 偏好导入旧备份设置后,normalize 应补齐 schema 4 默认值。
func Test导入旧偏好补全Schema4默认(t *testing.T) {
	p, _ := NewPrefs("")
	p.Update(func(d *PrefsData) {
		d.Schema = 3
		d.HomeView = ""
		d.HistAuto = false
		d.TagsOn = false
		d.BoardMods = nil
		d.NewsSrcs = nil
	})
	p.applyImportedSettings(BackupSettings{RefreshInterval: ptrInt(10)})
	got := p.Get()
	if got.Schema != 5 || got.RefreshInterval != 10 {
		t.Fatalf("schema/interval: %+v", got)
	}
	if got.HomeView != "board" || !got.HistAuto || !got.TagsOn || got.NewsRefresh != 30 {
		t.Fatalf("schema4 默认未写入: home=%q hist=%v tags=%v news=%d", got.HomeView, got.HistAuto, got.TagsOn, got.NewsRefresh)
	}
	if len(got.BoardMods) < 4 || len(got.NewsSrcs) == 0 {
		t.Fatalf("看板/快讯默认: mods=%v srcs=%v", got.BoardMods, got.NewsSrcs)
	}
}

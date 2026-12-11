package gui

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ixxxxoooo/TrendDash/internal/core"
)

// BackupMsg 备份导入/导出后展示在设置页的结果提示。
type BackupMsg struct {
	Text string
	Err  bool
}

// ExportBackupTo 把自选与偏好导出到指定文件。
func (m *Model) ExportBackupTo(path string) BackupMsg {
	file := core.MakeBackup(m.Watch, m.Prefs, m.Version, m.now())
	raw, err := core.EncodeBackup(file)
	if err != nil {
		return BackupMsg{Text: "导出失败:" + err.Error(), Err: true}
	}
	if err := writeFileAtomic(path, raw); err != nil {
		return BackupMsg{Text: "导出失败:" + err.Error(), Err: true}
	}
	items := 0
	for _, g := range file.Watchlist {
		items += len(g.Items)
	}
	return BackupMsg{Text: fmt.Sprintf("已导出 %d 个分组、%d 个自选到 %s", len(file.Watchlist), items, filepath.Base(path))}
}

// writeFileAtomic 先写临时文件再改名,避免写一半留下残缺备份。
func writeFileAtomic(path string, raw []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// importPlan 一次待确认的导入。
type importPlan struct {
	Name            string
	Size            int64
	Parsed          core.ParsedBackup
	Replace         bool
	IncludeSettings bool
}

// ReadBackupFile 读取并解析备份文件;失败返回用户可读的错误。
func (m *Model) ReadBackupFile(path string) (*importPlan, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("无法读取备份:%v", err)
	}
	if info.Size() > 5*1024*1024 {
		return nil, core.ErrBackupTooLarge
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("无法读取备份:%v", err)
	}
	parsed, err := core.ParseBackup(raw)
	if err != nil {
		return nil, err
	}
	return &importPlan{
		Name: filepath.Base(path), Size: info.Size(), Parsed: parsed,
		IncludeSettings: parsed.File.Settings != nil,
	}, nil
}

// ApplyImport 应用导入并让调度器立刻刷新一次。
func (m *Model) ApplyImport(p *importPlan) BackupMsg {
	mode := core.ImportMerge
	if p.Replace {
		mode = core.ImportReplace
	}
	sum := core.ApplyBackup(m.Watch, m.Prefs, p.Parsed, mode, p.IncludeSettings)
	m.Sched.RefreshOnDemand()
	return BackupMsg{Text: sum.Text()}
}

// sizeText 文件大小文案。
func sizeText(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%d KB", (n+1023)/1024)
}

// itemCount 备份里的自选总数。
func itemCount(f core.BackupFile) int {
	n := 0
	for _, g := range f.Watchlist {
		n += len(g.Items)
	}
	return n
}

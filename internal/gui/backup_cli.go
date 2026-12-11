package gui

import (
	"slices"
	"strings"
)

// HandleBackupArgs 处理无界面的备份命令行参数(脚本迁移用,与旧版 Swift 版兼容):
//
//	--import-backup=<路径> [--import-mode=replace] [--no-settings]
//	--export-backup=<路径>
//
// handled 为真表示命中了备份参数,调用方应打印 lines 后直接退出。
func (m *Model) HandleBackupArgs(args []string) (handled bool, lines []string) {
	value := func(key string) (string, bool) {
		for _, a := range args {
			if v, ok := strings.CutPrefix(a, key+"="); ok {
				return v, true
			}
		}
		return "", false
	}
	if path, ok := value("--import-backup"); ok {
		handled = true
		plan, err := m.ReadBackupFile(path)
		if err != nil {
			lines = append(lines, "导入失败:"+err.Error())
		} else {
			mode, _ := value("--import-mode")
			plan.Replace = mode == "replace"
			plan.IncludeSettings = plan.IncludeSettings && !slices.Contains(args, "--no-settings")
			lines = append(lines, m.ApplyImport(plan).Text)
		}
	}
	if path, ok := value("--export-backup"); ok {
		handled = true
		lines = append(lines, m.ExportBackupTo(path).Text)
	}
	return handled, lines
}

// SelectSymbol 让主窗口选中某只标的并离开设置页(空串=只离开设置页)。须在界面线程调用。
func (m *Model) SelectSymbol(full string) {
	m.Settings.Set(false)
	if full != "" {
		m.Sel.Set(full)
	}
}

// ShowSettings 让主窗口停在设置页,section 非空时滚动到该分区。须在界面线程调用。
func (m *Model) ShowSettings(section string) {
	m.Settings.Set(true)
	m.SettingsJump.Set(section)
}

// VisibleWindows 当前登记的可见窗口数(调度器判断「有人在看」用)。
func (m *Model) VisibleWindows() int { return int(m.visible.Load()) }

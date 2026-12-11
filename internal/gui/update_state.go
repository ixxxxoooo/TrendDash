package gui

// UpdatePhase 软件更新所处阶段(对应原型 states 页的各状态)。
type UpdatePhase int

const (
	// UpdateIdle 尚未检查。
	UpdateIdle UpdatePhase = iota
	// UpdateChecking 正在检查。
	UpdateChecking
	// UpdateUpToDate 已是最新版本。
	UpdateUpToDate
	// UpdateAvailable 发现新版本。
	UpdateAvailable
	// UpdateDownloading 正在下载。
	UpdateDownloading
	// UpdateVerifying 正在校验 SHA-256 与 Ed25519 签名。
	UpdateVerifying
	// UpdateInstalling 正在安装并即将重启。
	UpdateInstalling
	// UpdateFailed 更新失败(含签名校验失败)。
	UpdateFailed
)

// UpdateState 是更新流程的完整状态,可直接用 == 比较。
type UpdateState struct {
	Phase UpdatePhase
	// Version 新版本号;Notes 更新说明(Markdown 原文)。
	Version string
	Notes   string
	// Progress 下载进度 0~100。
	Progress float64
	// Err 失败原因(用户可读)。
	Err string
	// CheckedAt 上次检查时间的展示文本(如「10月16日 09:30」)。
	CheckedAt string
}

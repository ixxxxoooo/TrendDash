package core

// PowerState 由界面层实现(睡眠/锁屏/屏保/低电量),核心层只读。
type PowerState interface {
	// Suspended 系统是否暂停行情请求。
	Suspended() bool
	// Conserving 是否处于低电量/降频模式(刷新间隔翻倍)。
	Conserving() bool
}

// StaticPower 测试与默认用的固定电源状态。
type StaticPower struct {
	IsSuspended  bool
	IsConserving bool
}

// Suspended 实现 PowerState。
func (p StaticPower) Suspended() bool { return p.IsSuspended }

// Conserving 实现 PowerState。
func (p StaticPower) Conserving() bool { return p.IsConserving }

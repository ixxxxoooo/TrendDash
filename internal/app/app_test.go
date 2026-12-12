package app

import (
	"errors"
	"testing"

	"github.com/egoist/mygo"
)

func TestIntersects(t *testing.T) {
	a := mygo.Rectangle{X: 0, Y: 0, Width: 100, Height: 100}
	if !intersects(a, mygo.Rectangle{X: 50, Y: 50, Width: 100, Height: 100}) {
		t.Error("重叠矩形应相交")
	}
	if intersects(a, mygo.Rectangle{X: 100, Y: 0, Width: 10, Height: 10}) {
		t.Error("仅边缘接触不算相交")
	}
	if intersects(a, mygo.Rectangle{X: -500, Y: -500, Width: 10, Height: 10}) {
		t.Error("远离的矩形不应相交(已拔掉的显示器)")
	}
}

func TestFailText(t *testing.T) {
	if got := failText(errors.New("bad signature")); got == "" || got[:6] != "签名" {
		t.Errorf("签名错误应有专门提示: %q", got)
	}
	if got := failText(errors.New("EOF")); got[:6] != "更新" {
		t.Errorf("普通错误应以「更新失败」开头: %q", got)
	}
}

func TestPower(t *testing.T) {
	p := &power{}
	if p.Suspended() {
		t.Error("初始不应暂停")
	}
	p.asleep.Store(true)
	if !p.Suspended() {
		t.Error("睡眠时应暂停")
	}
	p.asleep.Store(false)
	p.locked.Store(true)
	if !p.Suspended() {
		t.Error("锁屏时应暂停")
	}
}

func TestArgs(t *testing.T) {
	if !hasBackupArgs([]string{"--export-backup=/tmp/x"}) || hasBackupArgs([]string{"--show-main"}) {
		t.Error("备份参数识别错误")
	}
	mode, out := selfTestArgs([]string{"--selftest=smoke", "--selftest-out=/tmp/r.json"})
	if mode != "smoke" || out != "/tmp/r.json" {
		t.Errorf("自检参数解析错误: %q %q", mode, out)
	}
	if mode, _ := selfTestArgs(nil); mode != "" {
		t.Error("无参数不应进入自检")
	}
}

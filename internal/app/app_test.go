package app

import (
	"bytes"
	"errors"
	"image/png"
	"testing"

	"github.com/egoist/mygo"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 菜单栏图标:各种状态都应生成合法的 32x32 PNG,颜色随涨跌与红绿习惯变化,结果被缓存。
func TestTrendIcon(t *testing.T) {
	cases := []struct {
		name  string
		empty bool
		trend data.Trend
	}{
		{"默认折线", true, data.TrendFlat},
		{"上涨", false, data.TrendUp},
		{"下跌", false, data.TrendDown},
		{"平盘", false, data.TrendFlat},
	}
	for _, dark := range []bool{false, true} {
		for _, c := range cases {
			b, tmpl := trendIcon(c.empty, c.trend, true, true, false, dark)
			img, err := png.Decode(bytes.NewReader(b))
			if err != nil {
				t.Fatalf("%s: PNG 无法解码: %v", c.name, err)
			}
			if r := img.Bounds(); r.Dx() != 32 || r.Dy() != 32 {
				t.Errorf("%s: 尺寸应为 32x32,实际 %v", c.name, r)
			}
			if tmpl != c.empty {
				t.Errorf("%s: 只有默认图标是模板图标", c.name)
			}
			// 图形不能是空白。
			opaque := 0
			for y := 0; y < 32; y++ {
				for x := 0; x < 32; x++ {
					if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
						opaque++
					}
				}
			}
			if opaque < 20 {
				t.Errorf("%s: 图形几乎为空(%d 像素)", c.name, opaque)
			}
		}
	}

	// 红涨绿跌下,上涨为红;反过来为绿;摸鱼模式降饱和。
	red := func(redUp, stealth bool, trend data.Trend) (r, g, b uint32) {
		raw, _ := trendIcon(false, trend, true, redUp, stealth, false)
		img, _ := png.Decode(bytes.NewReader(raw))
		r, g, b, _ = img.At(16, 20).RGBA()
		return r >> 8, g >> 8, b >> 8
	}
	if r, g, _ := red(true, false, data.TrendUp); r < 200 || g > 80 {
		t.Errorf("红涨绿跌下上涨应为红色,实际 r=%d g=%d", r, g)
	}
	if r, g, _ := red(false, false, data.TrendUp); g < 120 || r > 60 {
		t.Errorf("绿涨红跌下上涨应为绿色,实际 r=%d g=%d", r, g)
	}
	r1, g1, _ := red(true, false, data.TrendUp)
	r2, g2, _ := red(true, true, data.TrendUp)
	if r1-g1 <= r2-g2 {
		t.Error("摸鱼模式的颜色应比正常模式更不饱和")
	}

	// 缓存:同参数返回同一份数据。
	a, _ := trendIcon(false, data.TrendUp, true, true, false, false)
	b, _ := trendIcon(false, data.TrendUp, true, true, false, false)
	if &a[0] != &b[0] {
		t.Error("相同参数应命中缓存")
	}
}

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

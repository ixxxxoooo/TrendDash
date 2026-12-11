package gui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 测试夹具:用离线演示路由 + 固定时钟构造 Model,并提供「渲染为 PNG」的截图辅助,
// 便于把界面与 prototype 原型逐屏对照。

// fixedNow 是测试里的「当前时间」:2026-10-16(周五)10:15:30 东八区,处于上午交易时段。
var fixedNow = time.Date(2026, 10, 16, 10, 15, 30, 0, time.FixedZone("CST", 8*3600))

// newTestModel 构造一个使用内存存储与演示路由的 Model,并同步拉取一次行情。
func newTestModel(t testing.TB) *Model {
	t.Helper()
	router := data.NewDemoRouter()
	router.Now = func() time.Time { return fixedNow }
	m, err := NewModel(Env{Router: router, Version: "1.0.0", Now: func() time.Time { return fixedNow }})
	if err != nil {
		t.Fatal(err)
	}
	m.Store.Refresh(t.Context(), 0)
	m.syncQuotes()
	m.syncGroups()
	m.syncPrefs()
	return m
}

// shotDir 截图输出目录;可用环境变量覆盖。
func shotDir() string {
	if d := os.Getenv("TRENDDASH_SHOT_DIR"); d != "" {
		return d
	}
	return filepath.Join(os.TempDir(), "trenddash-shots")
}

// saveShot 把测试器当前画面保存为 PNG。
func saveShot(t testing.TB, tt *ui.Tester, name string) {
	t.Helper()
	if err := os.MkdirAll(shotDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(shotDir(), name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

// checkClean 断言视图没有「读了信号却不订阅」的写法与静态副作用。
func checkClean(t testing.TB, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("存在未跟踪的信号读取: %v", u)
	}
	if u := tt.StaticEffects(); len(u) > 0 {
		t.Errorf("存在永不重跑的 Effect/Watch: %v", u)
	}
}

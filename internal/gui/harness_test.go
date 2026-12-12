package gui

import (
	"image/png"
	"os"
	"path/filepath"
	"sync"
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
func newTestModel(t testing.TB) *Model { return newTestModelHTTP(t, nil) }

// newTestModelHTTP 同 newTestModel,但注入市场数据(历史 / 快讯 / 龙虎榜 / 看板)使用的 HTTP 客户端;
// h 为空时使用离线实现(任何请求立即失败,用例不碰外网)。
func newTestModelHTTP(t testing.TB, h data.HTTPClient) *Model {
	t.Helper()
	router := data.NewDemoRouter()
	router.Now = func() time.Time { return fixedNow }
	m, err := NewModel(Env{Router: router, Post: testPost, Version: "1.0.0", Now: func() time.Time { return fixedNow }, HTTP: h})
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

// 测试里的「界面线程」就是测试 goroutine:后台 goroutine 通过 Post 投递的函数先入队,
// 由 settle / drainPosts 在测试 goroutine 上执行,这样信号读写不会跨线程(-race 干净)。
var postQueue struct {
	mu sync.Mutex
	fs []func()
}

func testPost(f func()) {
	postQueue.mu.Lock()
	postQueue.fs = append(postQueue.fs, f)
	postQueue.mu.Unlock()
}

// drainPosts 执行队列里所有已投递的函数(含执行过程中新投递的)。
func drainPosts() {
	for {
		postQueue.mu.Lock()
		fs := postQueue.fs
		postQueue.fs = nil
		postQueue.mu.Unlock()
		if len(fs) == 0 {
			return
		}
		for _, f := range fs {
			f()
		}
	}
}

package gui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// newMainTester 构造主窗口测试器,并等待首批异步数据(自选与分时)到位。
func newMainTester(t *testing.T) (*Model, *ui.Tester) {
	t.Helper()
	m := newTestModel(t)
	m.View.Set(ViewList) // 默认首页是看板;旧用例关注标的详情
	tt := ui.NewTesterWith(m.MainWindowView(), MainWidth, MainHeight, ui.TesterOptions{})
	t.Cleanup(tt.Close)
	settle(tt)
	return m, tt
}

// settle 等待异步加载并推进动画时钟。
func settle(tt *ui.Tester) {
	time.Sleep(250 * time.Millisecond)
	drainPosts()
	tt.Advance(1200 * time.Millisecond)
	drainPosts()
	tt.Advance(50 * time.Millisecond)
}

func TestMainWindowRenders(t *testing.T) {
	_, tt := newMainTester(t)
	saveShot(t, tt, "main-light")
	for _, want := range []string{"贵州茅台", "五档盘口", "TrendDash", "今开", "分时"} {
		if !tt.HasText(want) {
			t.Errorf("主窗口缺少文本 %q,实际: %q", want, tt.Texts())
		}
	}
	checkClean(t, tt)
}

func TestMainWindowDark(t *testing.T) {
	_, tt := newMainTester(t)
	tt.SetDark(true)
	settle(tt)
	saveShot(t, tt, "main-dark")
}

func TestMainWindowKLine(t *testing.T) {
	_, tt := newMainTester(t)
	if err := tt.Click("日K"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	saveShot(t, tt, "main-kline")
	if !tt.HasText("MA5") {
		t.Errorf("日K 应显示均线图例,实际: %q", tt.Texts())
	}
	for _, p := range []string{"周K", "月K"} {
		if err := tt.Click(p); err != nil {
			t.Fatal(err)
		}
		settle(tt)
	}
	saveShot(t, tt, "main-kline-month")
}

// K 线可以向前翻看、缩放、复位。
func TestMainWindowKLineNavigate(t *testing.T) {
	_, tt := newMainTester(t)
	if err := tt.Click("日K"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if !tt.HasText("回到最新") {
		t.Fatalf("K 线应显示「回到最新」按钮,实际: %q", tt.Texts())
	}
	hasBack := func() bool {
		for _, x := range tt.Texts() {
			if strings.Contains(x, "距最新") {
				return true
			}
		}
		return false
	}
	if hasBack() {
		t.Fatal("初始应贴着最新,不应显示「距最新」")
	}
	// 在图表中部横向滚动:向前翻看更早的 K 线。
	r, ok := tt.Find("回到最新")
	if !ok {
		t.Fatal("找不到「回到最新」按钮")
	}
	p := ui.Point{X: r.X, Y: r.Y + 200} // 按钮正下方就是图表区
	tt.Wheel(p, -400, 0, true, 0)
	settle(tt)
	saveShot(t, tt, "main-kline-back")
	if !hasBack() {
		t.Fatalf("向左划(看更早的)后应显示「距最新 N 根」,实际: %q", tt.Texts())
	}
	// 点「回到最新」复位。
	if err := tt.Click("回到最新"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if hasBack() {
		t.Error("点「回到最新」后应贴着最新")
	}
	// 放大:一屏根数减少,范围文字里的根数随之变化。
	rangeText := func() string {
		for _, x := range tt.Texts() {
			if strings.Contains(x, " ~ ") {
				return x
			}
		}
		return ""
	}
	before := rangeText()
	if err := tt.Click("放大:一屏显示更少根"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if after := rangeText(); after == "" || after == before {
		t.Errorf("放大后可见范围应变化,前 %q 后 %q", before, after)
	}
	saveShot(t, tt, "main-kline-zoom")
}

func TestMainWindowIndexAndFuture(t *testing.T) {
	_, tt := newMainTester(t)
	if err := tt.Click("上证指数"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	saveShot(t, tt, "main-index")
	if !tt.HasText("指数概览") {
		t.Errorf("指数应显示指数概览,实际: %q", tt.Texts())
	}
	if err := tt.Click("沪金主连"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	saveShot(t, tt, "main-future")
	if !tt.HasText("合约信息") {
		t.Errorf("期货应显示合约信息,实际: %q", tt.Texts())
	}
}

func TestMainWindowDialogs(t *testing.T) {
	m, tt := newMainTester(t)
	if err := tt.Click("搜索并添加自选"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	saveShot(t, tt, "main-add")
	tt.Key(0, ui.KeyEscape)
	if err := tt.Click("管理分类"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	saveShot(t, tt, "main-groups")
	if !tt.HasText("新建分组名称") && !tt.HasText("管理分类") {
		t.Errorf("管理分组对话框未出现: %q", tt.Texts())
	}
	_ = m
}

func TestMainWindowContextMenu(t *testing.T) {
	m, tt := newMainTester(t)
	if err := tt.RightClick("贵州茅台"); err != nil {
		t.Fatal(err)
	}
	saveShot(t, tt, "main-menu")
	if err := tt.ChooseMenuItem("固定到菜单栏"); err != nil {
		t.Fatal(err)
	}
	if len(m.Prefs.Get().Pinned) == 0 {
		t.Error("固定到菜单栏后偏好里应有固定项")
	}
}

// 拖动图表向前翻看:根数不变,只有位置移动。
func TestMainWindowKLineDrag(t *testing.T) {
	_, tt := newMainTester(t)
	if err := tt.Click("日K"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	rangeText := func() string {
		for _, x := range tt.Texts() {
			if strings.Contains(x, " ~ ") {
				return x
			}
		}
		return ""
	}
	before := rangeText()
	r, ok := tt.Find("回到最新")
	if !ok {
		t.Fatal("找不到「回到最新」")
	}
	from := ui.Point{X: r.X, Y: r.Y + 200}
	tt.PressButton(from, 0, 1)
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: from.X + float32(i)*20, Y: from.Y})
	}
	tt.ReleaseButton(ui.Point{X: from.X + 120, Y: from.Y}, 0)
	settle(tt)
	after := rangeText()
	t.Logf("拖动前 %q 拖动后 %q", before, after)
	if !strings.Contains(after, "距最新") {
		t.Errorf("拖动后应离开最新,实际 %q", after)
	}
	if !strings.Contains(before, "· 90/") || !strings.Contains(after, "· 90/") {
		t.Errorf("拖动不应改变一屏根数,前 %q 后 %q", before, after)
	}
}

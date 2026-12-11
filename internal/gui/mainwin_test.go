package gui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// newMainTester 构造主窗口测试器,并等待首批异步数据(自选与分时)到位。
func newMainTester(t *testing.T) (*Model, *ui.Tester) {
	t.Helper()
	m := newTestModel(t)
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
	if err := tt.Click("管理分组"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	saveShot(t, tt, "main-groups")
	if !tt.HasText("新建分组名称") && !tt.HasText("管理分组") {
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

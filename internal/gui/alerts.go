package gui

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 价格提醒:规则存在 core.AlertStore,行情每次同步后在这里判断,触发时只发 macOS 系统通知(不在应用内弹窗)。
// 对应 prototype 的「提醒」弹窗与设置里的「提醒」分区。

// hasActiveAlert 该标的是否有生效中的价格提醒(列表上显示小铃铛)。
func (m *Model) hasActiveAlert(full string) bool {
	for _, r := range m.AlertsSig.Get() {
		if r.Symbol == full && r.On {
			return true
		}
	}
	return false
}

// evalAlerts 用最新行情判断提醒规则,把触发的规则发成系统通知。
// 受偏好约束:总开关、「休市不提醒」(只对 A 股时段生效;期货与全球品种近乎全天交易,不受限)、提示音。
func (m *Model) evalAlerts() {
	p := m.Prefs.Get()
	if !p.AlertsOn || !m.Alerts.AnyActive() {
		return
	}
	now := m.now()
	sess := m.Clock.SessionAt(now)
	quote := func(full string) (data.Quote, bool) {
		sym, ok := data.ParseSymbol(full)
		if !ok {
			return data.Quote{}, false
		}
		vm := m.readQuote(sym)
		if !vm.OK {
			return data.Quote{}, false
		}
		if !sym.IsFuture() {
			if p.AlertQuietClosed && !sess.IsOpenForAlerts() {
				return data.Quote{}, false
			}
			// 行情时间不是今天:是上个交易日的旧数据,不拿它判断。
			if !vm.Q.Time.IsZero() && !chinatime.IsSameDay(vm.Q.Time, now) {
				return data.Quote{}, false
			}
		}
		return vm.Q, true
	}
	for _, t := range m.Alerts.Evaluate(now, quote) {
		m.sendAlert(t, p.AlertSound)
	}
}

// sendAlert 发一条系统通知;失败(权限被拒 / 不可用)时记下原因,设置页与提醒弹窗会提示。
func (m *Model) sendAlert(t core.AlertTrigger, sound bool) {
	name := m.SymbolName(t.Rule.Symbol)
	dec := 2
	if sym, ok := data.ParseSymbol(t.Rule.Symbol); ok {
		dec = sym.Kind().Decimals()
	}
	n := Notice{
		ID:     "alert:" + t.Rule.ID,
		Title:  "TrendDash · " + name,
		Body:   fmt.Sprintf("%s 已触发,现价 %s(%s)", t.Rule.Describe(), fmtPrice(t.Price, dec), fmtPercent(t.Pct)),
		Silent: !sound,
	}
	m.deliver(n)
}

// deliver 通过 Hooks.Notify 发送;没有接入(测试)时静默。
func (m *Model) deliver(n Notice) {
	if m.Hooks.Notify == nil {
		return
	}
	if err := m.Hooks.Notify(n); err != nil {
		m.NotifyErr.Set("系统通知被拒绝或不可用:请到 系统设置 › 通知 中允许 TrendDash(" + err.Error() + ")")
		return
	}
	m.NotifyErr.Set("")
}

// SendTestNotice 发一条测试通知,让用户确认系统通知权限与样式。
func (m *Model) SendTestNotice() {
	m.deliver(Notice{ID: "alert:test", Title: "TrendDash · 测试通知", Body: "这是一条系统通知。真实提醒会走 macOS 通知中心,而不是应用内弹窗。", Silent: !m.Prefs.Get().AlertSound})
	if m.Hooks.Notify == nil {
		m.NotifyErr.Set("当前环境未接入系统通知")
	}
}

// alertKinds 提醒条件的选项。
var alertKinds = []segOpt{
	{string(core.AlertPriceGE), "价格 ≥"}, {string(core.AlertPriceLE), "价格 ≤"},
	{string(core.AlertPctGE), "涨幅 ≥"}, {string(core.AlertPctLE), "跌幅 ≤"},
}

// alertDialog 某只标的的提醒管理弹窗:已有规则(开关 / 删除)+ 新增规则表单。
func (m *Model) alertDialog(c *ui.Context, st *mainState) {
	open := ui.NewSignal(false)
	ui.Watch(m.AlertFor.Get, func(full, _ string) { open.Set(full != "") })
	ui.Watch(open.Get, func(on, _ bool) {
		if !on {
			m.AlertFor.Set("")
		}
	})
	ui.Dialog(open, func(panel ui.Element) {
		panel.Label("价格提醒")
		panel.Style(s.Width(400), s.Padding(0), s.Radius(14), s.Gap(0))
		kind := ui.NewSignal(string(core.AlertPriceGE))
		repeat := ui.NewSignal(string(core.AlertOnce))
		value := ui.NewSignal("")
		full := func() string { return m.AlertFor.Get() }
		rules := ui.NewMemoFunc(func() []core.AlertRule {
			var out []core.AlertRule
			for _, r := range m.AlertsSig.Get() {
				if r.Symbol == full() {
					out = append(out, r)
				}
			}
			return out
		}, func(a, b []core.AlertRule) bool { return fmt.Sprint(a) == fmt.Sprint(b) })
		add := func() {
			v, err := strconv.ParseFloat(strings.TrimSpace(value.Peek()), 64)
			if err != nil {
				c.Toast("请输入有效的数值")
				return
			}
			if _, ok := m.Alerts.Add(full(), core.AlertKind(kind.Peek()), v, core.AlertRepeat(repeat.Peek())); !ok {
				c.Toast("数值不合法:价格需大于 0")
				return
			}
			value.Set("")
			c.Toast("已添加提醒")
		}
		ui.Row().Style(s.Width(s.Fill), s.PaddingX(18), s.PaddingTop(16), s.PaddingBottom(8), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(func() string { return "「" + m.SymbolName(full()) + "」价格提醒" }).Style(s.FontSize(14), s.FontWeight(s.Semibold))
				ui.Text(func() string {
					vm := m.Quote(full()).Get()
					if !vm.OK {
						return "等待行情"
					}
					return "现价 " + vm.text(fPrice) + "  " + vm.text(fPct)
				}).Style(s.FontSize(11.5), s.TextColor(colT2), tnum)
			})
			textBtn("完成", btnOpt{kind: btnPrimary}, func() { open.Set(false) })
		})
		// 通知不可用时的提示。
		ui.Show(func() bool { return m.NotifyErr.Get() != "" }, func() {
			ui.Text(m.NotifyErr.Get).Style(s.Width(s.Fill), s.PaddingX(18), s.PaddingBottom(8), s.FontSize(11.5), s.TextColor(colWarn), s.LineHeight(1.4))
		})
		hairline()
		ui.Column().Style(s.Width(s.Fill), s.MinHeight(60), s.MaxHeight(200), s.Overflow(s.Scroll)).Children(func() {
			ui.Dynamic(func() {
				list := rules.Get()
				if len(list) == 0 {
					emptyHint("bell", "还没有提醒", "在下面添加条件,触发时会发系统通知")
					return
				}
				for _, r := range list {
					r := r
					ui.Row().Style(s.Width(s.Fill), s.PaddingX(18), s.PaddingY(7), s.Gap(10), s.Align(s.Center)).Children(func() {
						ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
							ui.Text(r.Describe()).Style(s.FontSize(13), tnum)
							ui.Text(map[core.AlertRepeat]string{core.AlertOnce: "仅一次", core.AlertDaily: "每个交易日一次"}[r.Repeat]).Style(s.FontSize(11), s.TextColor(colT2))
						})
						switchBtn("启用提醒 "+r.Describe(), func() bool {
							for _, x := range m.AlertsSig.Get() {
								if x.ID == r.ID {
									return x.On
								}
							}
							return false
						}, func(on bool) { m.Alerts.SetOn(r.ID, on) })
						plainIconBtn("trash", "删除提醒", 14, func() { m.Alerts.Remove(r.ID) })
					})
				}
			})
		})
		hairline()
		ui.Column().Style(s.Width(s.Fill), s.PaddingX(18), s.PaddingTop(12), s.PaddingBottom(16), s.Gap(10)).Children(func() {
			segmented(alertKinds, kind.Get, kind.Set)
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(value).Placeholder(func() string {
					if kind.Get() == string(core.AlertPctGE) || kind.Get() == string(core.AlertPctLE) {
						return "涨跌幅 %(如 3)"
					}
					return "价格(如 1600)"
				}).OnSubmit(add).Label("提醒数值").Style(s.Grow(1), s.Height(28), s.Radius(8), s.FontSize(12.5), s.Background(colChip), s.BorderWidth(0))
				segmented([]segOpt{{string(core.AlertOnce), "仅一次"}, {string(core.AlertDaily), "每日一次"}}, repeat.Get, repeat.Set)
				textBtn("添加", btnOpt{kind: btnPrimary}, add)
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text("触发时发送 macOS 系统通知,不会在应用内弹窗").Style(s.FontSize(11), s.TextColor(colT2))
				ui.Spacer()
				textBtn("发送测试通知", btnOpt{small: true, kind: btnPlain}, m.SendTestNotice)
			})
		})
	})
}

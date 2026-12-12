package gui

import (
	"context"
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/history"
)

// histUIState 详情页展示的历史同步状态。
type histUIState struct {
	Info     history.Info
	Eligible bool
	HistAuto bool
	Syncing  bool
}

// histInitial 详情页历史状态信号的初始值。
func (m *Model) histInitial(sym data.Symbol) histUIState {
	if m.svc == nil || m.svc.History == nil {
		return histUIState{}
	}
	return histUIState{
		Info:     m.svc.History.Info(sym),
		Eligible: history.Eligible(sym),
		HistAuto: m.Prefs.Get().HistAuto,
	}
}

func (m *Model) watchHistInfo(sym data.Symbol, st *ui.Signal[histUIState]) func() {
	if m.svc == nil || m.svc.History == nil {
		return func() {}
	}
	cancel := m.svc.History.Subscribe(func(s data.Symbol, info history.Info) {
		if s.Full() != sym.Full() {
			return
		}
		m.post(func() {
			st.Update(func(h histUIState) histUIState {
				h.Info = info
				h.HistAuto = m.PrefsSig.Peek().HistAuto
				return h
			})
		})
	})
	ui.Watch(func() bool { return m.PrefsSig.Get().HistAuto }, func(_, _ bool) {
		st.Update(func(h histUIState) histUIState {
			h.HistAuto = m.PrefsSig.Peek().HistAuto
			return h
		})
	})
	return cancel
}

func (m *Model) histBadgeRow(sym data.Symbol, period data.KLinePeriod, hist *ui.Signal[histUIState]) {
	if period.IsMinute() {
		return
	}
	ui.DynamicOn(hist.Get, func(h histUIState) {
		if !h.Eligible {
			ui.Text("本机累积").Style(s.FontSize(10.5), s.PaddingX(8), s.PaddingY(2), s.Radius(99),
				s.Background(colChip), s.TextColor(colT2), s.NoWrap(true))
			return
		}
		switch h.Info.State {
		case history.StateOK, history.StateIdle:
			txt := fmt.Sprintf("全部历史 · %d 根 · %s 起", h.Info.Count, h.Info.First)
			ui.Text(txt).Style(s.FontSize(10.5), s.PaddingX(8), s.PaddingY(2), s.Radius(99),
				s.Background(colOk.Alpha(.13)), s.TextColor(colOk), s.NoWrap(true))
		case history.StateSyncing:
			pct := int(h.Info.Progress * 100)
			if pct < 1 {
				pct = 1
			}
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(fmt.Sprintf("正在补全历史 %d%%", pct)).Style(s.FontSize(10.5), s.TextColor(colAccent), s.NoWrap(true))
				ui.Box().Style(s.Width(80), s.Height(4), s.Radius(2), s.Background(colChip), s.Overflow(s.Clip)).Children(func() {
					ui.Box().Style(s.Height(s.Fill), s.Width(s.Percent(float32(h.Info.Progress))), s.Background(colAccent), s.Radius(2))
				})
			})
		default:
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				msg := "历史不完整"
				if h.Info.Err != "" {
					msg = h.Info.Err
				}
				ui.Text(msg).Style(s.FontSize(10.5), s.TextColor(colWarn), s.NoWrap(true))
				textBtn("重试", btnOpt{small: true}, func() {
					go func() { _ = m.svc.History.Sync(context.Background(), sym, true) }()
				})
			})
		}
		if !h.HistAuto && h.Info.State != history.StateOK && h.Info.Count == 0 {
			textBtn("补全历史", btnOpt{small: true}, func() {
				go func() { _ = m.svc.History.Sync(context.Background(), sym, true) }()
			})
		}
	})
}

func (m *Model) histBanner(hist *ui.Signal[histUIState], sym data.Symbol, mode *ui.Signal[string], c *ui.Context) {
	_ = c
	ui.Show(func() bool {
		p, ok := modePeriod(mode.Get())
		if !ok || p.IsMinute() {
			return false
		}
		h := hist.Get()
		return h.Eligible && (h.Info.State == history.StateSyncing || h.Info.State == history.StatePartial || h.Info.State == history.StateFailed)
	}, func() {
		ui.DynamicOn(hist.Get, func(h histUIState) {
			switch h.Info.State {
			case history.StateSyncing:
				pct := int(h.Info.Progress * 100)
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Padding(10), s.Radius(8), s.Background(colAccent.Alpha(.08)), s.Align(s.Center)).Children(func() {
					ui.Spinner()
					ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
						ui.Text(fmt.Sprintf("正在补全 %s 的全部历史 K 线", m.SymbolName(sym.Full()))).Style(s.FontWeight(s.Semibold), s.FontSize(12))
						ui.Text("已可浏览最近数据;完成后自动合并,无需重新打开。").Style(s.FontSize(11), s.TextColor(colT2))
					})
					ui.Text(fmt.Sprintf("%d%%", pct)).Style(s.TextColor(colT2), tnum)
				})
			case history.StatePartial, history.StateFailed:
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Padding(10), s.Radius(8), s.Background(colWarn.Alpha(.12)), s.Align(s.Center)).Children(func() {
					ui.Text("更早的历史暂未补全,已有数据不受影响").Style(s.FontSize(12))
					textBtn("立即重试", btnOpt{small: true}, func() {
						go func() { _ = m.svc.History.Sync(context.Background(), sym, true) }()
					})
				})
			}
		})
	})
}

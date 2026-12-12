package gui

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 批量添加:粘贴一串代码 / 名称 / 拼音,逐个解析后预览,确认后一次性加入某个分类。
// 对应 prototype 的「批量添加」对话框。

// batchRes 一个 token 的解析结果;miss 表示搜索后仍无法识别。
type batchRes struct {
	Result data.SearchResult
	Miss   bool
}

// batchVM 批量添加对话框的状态。
type batchVM struct {
	m        *Model
	text     *ui.Signal[string]
	target   *ui.Signal[string]              // 目标分类名称(下拉框的值)
	resolved *ui.Signal[map[string]batchRes] // token → 解析结果
	rows     *ui.Memo[[]batchRow]            // 预览行
	inflight map[string]bool                 // 正在解析的 token(只在界面线程读写)
	ctx      context.Context                 // 对话框关闭时取消,丢弃迟到的结果
	cancel   context.CancelFunc
}

// batchRow 预览里的一行:解析中或已有结果。
type batchRow struct {
	core.BatchRow
	Pending bool
}

func (m *Model) newBatchVM(initialTarget string) *batchVM {
	v := &batchVM{m: m, inflight: map[string]bool{}}
	v.ctx, v.cancel = context.WithCancel(context.Background())
	v.text = ui.NewSignal("")
	v.target = ui.NewSignal(initialTarget)
	v.resolved = ui.NewSignalFunc(map[string]batchRes{}, anyChanged[map[string]batchRes])
	v.rows = ui.NewMemoFunc(func() []batchRow {
		tokens, _ := core.SplitBatch(v.text.Get())
		res := v.resolved.Get()
		classified := core.ClassifyBatch(tokens, func(tok string) (data.SearchResult, bool) {
			r, ok := res[tok]
			return r.Result, ok && !r.Miss
		}, func(sym data.Symbol) bool { return m.Watch.ContainsIn(sym, v.targetID()) })
		out := make([]batchRow, len(classified))
		for i, r := range classified {
			_, known := res[r.Token]
			out[i] = batchRow{BatchRow: r, Pending: !known}
		}
		return out
	}, func(a, b []batchRow) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
	// 文本变化后(停顿 350ms)解析新出现的 token。
	c := ui.Current()
	var stop func()
	ui.Watch(v.text.Get, func(txt, _ string) {
		if stop != nil {
			stop()
		}
		stop = c.After(350*time.Millisecond, func() { v.resolve(txt) })
	})
	ui.OnCleanup(func() {
		if stop != nil {
			stop()
		}
		v.cancel()
	})
	return v
}

// targetID 目标分类 ID(名称无效时回退第一个分类)。
func (v *batchVM) targetID() string {
	gs := v.m.GroupsSig.Get()
	for _, g := range gs {
		if g.Name == v.target.Get() {
			return g.ID
		}
	}
	if len(gs) > 0 {
		return gs[0].ID
	}
	return ""
}

// resolve 对还没解析过的 token 并发(最多 4 路)发起搜索。
func (v *batchVM) resolve(text string) {
	tokens, _ := core.SplitBatch(text)
	cur := v.resolved.Peek()
	var todo []string
	seen := map[string]bool{}
	for _, t := range tokens {
		if _, ok := cur[t]; ok || v.inflight[t] || seen[t] {
			continue
		}
		seen[t] = true
		todo = append(todo, t)
		v.inflight[t] = true
	}
	if len(todo) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(v.ctx, 20*time.Second)
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for _, tok := range todo {
		tok := tok
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			list, _ := v.m.Searcher.Search(ctx, tok)
			res := batchRes{Miss: true}
			if best, ok := pickBatchMatch(tok, list); ok && ctx.Err() == nil {
				res = batchRes{Result: best}
			}
			v.m.post(func() {
				if v.ctx.Err() != nil {
					return // 对话框已关闭
				}
				delete(v.inflight, tok)
				next := make(map[string]batchRes, len(v.resolved.Peek())+1)
				for k, x := range v.resolved.Peek() {
					next[k] = x
				}
				next[tok] = res
				v.resolved.Set(next)
			})
		}()
	}
	go func() { wg.Wait(); cancel() }()
}

// pickBatchMatch 从搜索结果里挑最匹配 token 的一条:代码精确匹配优先,其次名称完全一致,否则取第一条。
func pickBatchMatch(token string, list []data.SearchResult) (data.SearchResult, bool) {
	if len(list) == 0 {
		return data.SearchResult{}, false
	}
	low := strings.ToLower(token)
	for _, r := range list {
		if strings.ToLower(r.Symbol.DisplayCode()) == low || strings.ToLower(r.Symbol.Code) == low {
			return r, true
		}
	}
	for _, r := range list {
		if strings.ToLower(r.Name) == low {
			return r, true
		}
	}
	return list[0], true
}

// batchDialog 批量添加对话框。
func (m *Model) batchDialog(c *ui.Context, st *mainState) {
	ui.Dialog(st.batchOpen, func(panel ui.Element) {
		panel.Label("批量添加")
		panel.Style(s.Width(440), s.Padding(0), s.Radius(14), s.Gap(0))
		// 当前分类是普通分类时默认加入它,否则用「添加」弹层里选的目标。
		initial := st.addName.Peek()
		if id := st.curCat.Peek(); id != core.CatAll && !core.IsSmartCategory(id) {
			initial = m.catName(id)
		}
		v := m.newBatchVM(initial)
		names := ui.NewMemoFunc(func() []string {
			var out []string
			for _, g := range m.GroupsSig.Get() {
				out = append(out, g.Name)
			}
			return out
		}, func(a, b []string) bool { return strings.Join(a, "\x00") == strings.Join(b, "\x00") })
		ui.Watch(func() string {
			list := names.Get()
			if len(list) == 0 || contains(list, v.target.Get()) {
				return ""
			}
			return list[0]
		}, func(first, _ string) {
			if first != "" {
				v.target.Set(first)
			}
		})
		addable := ui.NewMemo(func() int {
			n := 0
			for _, r := range v.rows.Get() {
				if r.Status == core.BatchOK && !r.Pending {
					n++
				}
			}
			return n
		})
		submit := func() {
			gid := v.targetID()
			var added int
			for _, r := range v.rows.Peek() {
				if r.Status == core.BatchOK && !r.Pending && m.AddSymbol(r.Result, gid) {
					added++
				}
			}
			st.batchOpen.Set(false)
			c.Toast(fmt.Sprintf("已加入 %d 个标的到「%s」", added, m.groupName(gid)))
		}

		ui.Column().Style(s.Width(s.Fill), s.PaddingX(18), s.PaddingTop(16), s.PaddingBottom(10), s.Gap(8)).Children(func() {
			ui.Text("批量添加").Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.Text("粘贴代码、名称或拼音首字母,用空格、逗号或换行分隔,一次最多 "+fmt.Sprint(core.BatchMax)+" 个。").
				Style(s.FontSize(12), s.TextColor(colT2), s.LineHeight(1.45))
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text("加入分类").Style(s.FontSize(12), s.TextColor(colT2))
				ui.Select(v.target, names.Get).Label("加入分类").Style(s.Width(150), s.FontSize(12))
				ui.Spacer()
				textBtn("填入示例", btnOpt{small: true, kind: btnPlain}, func() {
					v.text.Set("600519, 000858\n贵州茅台 腾讯控股\nzgpa 300750 abc123")
				})
			})
			ta := ui.TextArea(v.text).Lines(3, 5).Placeholder("例如:600519, 000858\n贵州茅台 宁德时代").Label("批量添加的代码")
			ta.Style(s.Width(s.Fill), s.FontSize(12.5), s.Background(colChip), s.Radius(8), s.BorderWidth(0), s.Padding(8))
			ta.Focus()
		})
		hairline()
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(190)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Dynamic(func() {
					rows := v.rows.Get()
					if len(rows) == 0 {
						emptyHint("search", "还没有内容", "粘贴后会在这里预览解析结果")
						return
					}
					for _, r := range rows {
						batchPreviewRow(r)
					}
				})
			})
		})
		hairline()
		ui.Row().Style(s.Width(s.Fill), s.PaddingX(18), s.PaddingY(12), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				rows := v.rows.Get()
				var ok, dup, bad, pend int
				for _, r := range rows {
					switch {
					case r.Pending:
						pend++
					case r.Status == core.BatchOK:
						ok++
					case r.Status == core.BatchBad:
						bad++
					default:
						dup++
					}
				}
				if len(rows) == 0 {
					return ""
				}
				txt := fmt.Sprintf("可添加 %d", ok)
				if dup > 0 {
					txt += fmt.Sprintf(" · 重复 %d", dup)
				}
				if bad > 0 {
					txt += fmt.Sprintf(" · 无法识别 %d", bad)
				}
				if pend > 0 {
					txt += fmt.Sprintf(" · 解析中 %d", pend)
				}
				return txt
			}).Style(s.Grow(1), s.FontSize(11.5), s.TextColor(colT2), s.SingleLine(true))
			textBtn("取消", btnOpt{}, func() { st.batchOpen.Set(false) })
			textBtn("添加", btnOpt{kind: btnPrimary, disabled: func() bool { return addable.Get() == 0 }}, submit)
		})
	})
}

// batchPreviewRow 预览里的一行:输入 → 识别结果 + 状态。
func batchPreviewRow(r batchRow) {
	ui.Row().Style(s.Width(s.Fill), s.PaddingX(18), s.PaddingY(5), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(r.Token).Style(s.FontSize(12), s.TextColor(colT2), s.Width(84), s.SingleLine(true), s.NoShrink(true))
		ui.Icon(icon("chevr")).Style(s.Width(10), s.Height(10), s.TextColor(colT3), s.NoShrink(true))
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			if !r.Pending && r.Status != core.BatchBad {
				ui.Text(r.Result.Name).Style(s.FontSize(12.5), s.SingleLine(true))
				ui.Text(r.Result.Symbol.MarketTag()+" "+r.Result.Symbol.DisplayCode()).Style(s.FontSize(10.5), s.TextColor(colT2), tnum, s.NoWrap(true))
			}
		})
		label, col := "", colT2
		switch {
		case r.Pending:
			label = "解析中…"
		case r.Status == core.BatchOK:
			label, col = "可添加", colOk
		case r.Status == core.BatchDup:
			label = "已在分类中"
		case r.Status == core.BatchRepeat:
			label = "重复"
		default:
			label, col = "无法识别", colDanger
		}
		ui.Text(label).Style(s.FontSize(11), s.TextColor(col), s.NoWrap(true), s.NoShrink(true))
	})
}

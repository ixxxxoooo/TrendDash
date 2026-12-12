package gui

import "math"

// K 线视图状态:一屏显示几根、向前翻到哪里。
// 与原型 prototype/js/charts.js 的 kvOf / kclamp 一一对应。

const (
	klineMinCount = 20   // 最多放大到一屏 20 根
	klineMaxCount = 9000 // 最多缩小到一屏 9000 根(与原型 KMAX 一致)
)

// klineView 视图窗口:Count 为一屏显示的根数,Off 为右侧被隐藏(更新)的根数,0 表示贴着最新一根。
type klineView struct {
	Count, Off int
}

// defaultKLineView 默认视图:最近 N 根(N 见 data.KLineVisibleCount)。
func defaultKLineView(defaultCount int) klineView { return klineView{Count: defaultCount} }

// clamp 把视图限制在合法范围:Count 在 [20, min(300, n)],Off 在 [0, n-Count]。
func (v klineView) clamp(n int) klineView {
	if n <= 0 {
		return klineView{Count: max(v.Count, klineMinCount)}
	}
	v.Count = min(max(v.Count, klineMinCount), min(klineMaxCount, n))
	v.Off = min(max(v.Off, 0), max(n-v.Count, 0))
	return v
}

// window 返回可见区在完整序列中的 [start, end)。
func (v klineView) window(n int) (start, end int) {
	v = v.clamp(n)
	end = n - v.Off
	start = max(end-v.Count, 0)
	return start, end
}

// panBars 向前(bars > 0,看更早的)或向后(bars < 0)平移若干根。
func (v klineView) panBars(bars, n int) klineView {
	v.Off += bars
	return v.clamp(n)
}

// zoomBy 按比例缩放一屏的根数,并让锚点(可见区内横向占比 0...1)下的那根 K 线尽量不动;
// factor > 1 缩小(显示更多根),< 1 放大。
func (v klineView) zoomBy(factor float64, anchor float32, n int) klineView {
	v = v.clamp(n)
	if factor <= 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
		return v
	}
	oldCount := v.Count
	// 锚点在完整序列中的位置(浮点根序号),缩放后应保持不变。
	end := n - v.Off
	pos := float64(end-oldCount) + float64(anchor)*float64(oldCount)
	count := int(math.Round(float64(oldCount) * factor))
	if count == oldCount { // 缩放幅度太小时至少动一根,否则按钮「按了没反应」
		if factor > 1 {
			count++
		} else if factor < 1 {
			count--
		}
	}
	v.Count = count
	v = v.clamp(n)
	newEnd := int(math.Round(pos + float64(1-anchor)*float64(v.Count)))
	v.Off = n - newEnd
	return v.clamp(n)
}

// isDefault 是否就是默认视图(用来禁用「回到最新」按钮)。
func (v klineView) isDefault(defaultCount int) bool {
	return v.Off == 0 && v.Count == defaultCount
}

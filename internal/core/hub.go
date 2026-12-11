// Package core 是 TrendDash 核心层:偏好、自选、备份、行情与调度,与界面层解耦。
package core

import "sync"

// Hub 是最小的发布订阅,零值可用。
type Hub struct {
	mu   sync.Mutex
	subs map[int]func()
	seq  int
}

// Subscribe 注册变更回调,返回取消函数。
// 回调可能在任意 goroutine 中触发;不要在回调里长时间阻塞。
func (h *Hub) Subscribe(fn func()) (cancel func()) {
	if fn == nil {
		return func() {}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs == nil {
		h.subs = make(map[int]func())
	}
	h.seq++
	id := h.seq
	h.subs[id] = fn
	return func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.subs, id)
	}
}

// Notify 通知所有订阅者;在锁外调用回调,避免死锁。
func (h *Hub) Notify() {
	h.mu.Lock()
	list := make([]func(), 0, len(h.subs))
	for _, fn := range h.subs {
		list = append(list, fn)
	}
	h.mu.Unlock()
	for _, fn := range list {
		fn()
	}
}

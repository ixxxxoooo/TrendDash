package core

import (
	"sync"
	"testing"
	"time"
)

func TestHub无死锁可在回调内再次订阅(t *testing.T) {
	var h Hub
	var wg sync.WaitGroup
	wg.Add(1)
	cancel := h.Subscribe(func() {
		_ = h.Subscribe(func() {})
		wg.Done()
	})
	defer cancel()
	h.Notify()
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Notify 死锁")
	}
}

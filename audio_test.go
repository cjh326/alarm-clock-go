package main

import (
	"testing"
	"time"
)

// TestPreviewStopCycle 模拟用户反复试听/停止（回归 stopPreviewMusic 自死锁）
// 旧实现 speaker.Lock() + speaker.Clear()（Clear 内部再拿锁）→ Mutex 不可重入 → 卡死
func TestPreviewStopCycle(t *testing.T) {
	for i := 0; i < 3; i++ {
		if err := startPreviewMusic("builtin:water", 0.8); err != nil {
			t.Fatalf("第%d次 startPreviewMusic: %v", i+1, err)
		}
		time.Sleep(2 * time.Second)
		stopPreviewMusic() // 修复后应立即返回，不卡锁
		time.Sleep(500 * time.Millisecond)
	}
	// 长播放跨过 Loop 回绕点（seekCloser 回归），再停止
	if err := startPreviewMusic("builtin:piano", 0.8); err != nil {
		t.Fatalf("startPreviewMusic(piano): %v", err)
	}
	time.Sleep(10 * time.Second)
	stopPreviewMusic()
}

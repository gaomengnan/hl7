package utils

import (
	"sync"
	"testing"
	"time"
)

func TestRateLimiter_Allow(t *testing.T) {
	// 创建每秒最多2个请求的限制器
	limiter := NewRateLimiter(2, 2)

	// 前两个请求应该立即通过
	if !limiter.Allow() {
		t.Error("第1个请求应该被允许")
	}
	if !limiter.Allow() {
		t.Error("第2个请求应该被允许")
	}

	// 第三个请求应该被拒绝
	if limiter.Allow() {
		t.Error("第3个请求应该被拒绝")
	}

	// 等待1秒后应该有新的令牌
	time.Sleep(1100 * time.Millisecond)
	if !limiter.Allow() {
		t.Error("等待后的请求应该被允许")
	}
}

func TestRateLimiter_Concurrent(t *testing.T) {
	limiter := NewRateLimiter(10, 10)
	var wg sync.WaitGroup
	allowed := 0
	mu := sync.Mutex{}

	// 并发发送20个请求
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if limiter.Allow() {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	// 应该只有10个请求被允许（容量限制）
	if allowed > 10 {
		t.Errorf("允许的请求数过多: got %d, want <= 10", allowed)
	}
}

func TestSlidingWindowRateLimiter_Allow(t *testing.T) {
	// 创建5秒窗口内最多3个请求的限制器
	limiter := NewSlidingWindowRateLimiter(3, 5*time.Second)

	// 前3个请求应该通过
	for i := 1; i <= 3; i++ {
		if !limiter.Allow() {
			t.Errorf("第%d个请求应该被允许", i)
		}
	}

	// 第4个请求应该被拒绝
	if limiter.Allow() {
		t.Error("第4个请求应该被拒绝（超出窗口限制）")
	}

	// 等待6秒后，窗口应该重置
	time.Sleep(6 * time.Second)
	if !limiter.Allow() {
		t.Error("窗口重置后的请求应该被允许")
	}
}

func TestSlidingWindowRateLimiter_SlidingBehavior(t *testing.T) {
	// 创建2秒窗口内最多2个请求的限制器
	limiter := NewSlidingWindowRateLimiter(2, 2*time.Second)

	// 发送2个请求
	limiter.Allow()
	limiter.Allow()

	// 等待1秒（窗口未完全过期）
	time.Sleep(1 * time.Second)

	// 第3个请求应该被拒绝（仍在窗口内）
	if limiter.Allow() {
		t.Error("请求应该被拒绝（窗口未完全过期）")
	}

	// 再等待1.5秒（总共2.5秒，超过窗口）
	time.Sleep(1500 * time.Millisecond)

	// 现在应该可以发送新请求
	if !limiter.Allow() {
		t.Error("窗口过期后的请求应该被允许")
	}
}

func TestSlidingWindowRateLimiter_GetWaitTime(t *testing.T) {
	limiter := NewSlidingWindowRateLimiter(1, 3*time.Second)

	// 发送1个请求
	if !limiter.Allow() {
		t.Error("第一个请求应该被允许")
	}

	// 获取等待时间
	waitTime := limiter.GetWaitTime()

	// 等待时间应该接近3秒
	if waitTime < 2800*time.Millisecond || waitTime > 3200*time.Millisecond {
		t.Errorf("等待时间不正确: got %v, want ~3s", waitTime)
	}

	// 等待窗口过期
	time.Sleep(3200 * time.Millisecond)

	// 窗口过期后应该可以发送新请求
	if !limiter.Allow() {
		t.Error("窗口过期后的请求应该被允许")
	}
}

func TestSlidingWindowRateLimiter_Concurrent(t *testing.T) {
	limiter := NewSlidingWindowRateLimiter(5, 1*time.Second)
	var wg sync.WaitGroup
	allowed := 0
	mu := sync.Mutex{}

	// 并发发送10个请求
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if limiter.Allow() {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	// 应该只有5个请求被允许
	if allowed != 5 {
		t.Errorf("允许的请求数不正确: got %d, want 5", allowed)
	}
}

func BenchmarkRateLimiter_Allow(b *testing.B) {
	limiter := NewRateLimiter(1000, 1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		limiter.Allow()
	}
}

func BenchmarkSlidingWindowRateLimiter_Allow(b *testing.B) {
	limiter := NewSlidingWindowRateLimiter(1000, 1*time.Second)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		limiter.Allow()
	}
}

package utils

import (
	"sync"
	"time"
)

// RateLimiter 速率限制器（令牌桶算法）
type RateLimiter struct {
	rate       int        // 每秒允许的请求数
	capacity   int        // 桶的容量
	tokens     int        // 当前令牌数
	lastUpdate time.Time  // 上次更新时间
	mu         sync.Mutex // 互斥锁
}

// NewRateLimiter 创建新的速率限制器
// rate: 每秒允许的请求数
// capacity: 桶的容量（允许的突发流量）
func NewRateLimiter(rate, capacity int) *RateLimiter {
	return &RateLimiter{
		rate:       rate,
		capacity:   capacity,
		tokens:     capacity,
		lastUpdate: time.Now(),
	}
}

// Allow 检查是否允许请求通过
func (r *RateLimiter) Allow() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	// 计算从上次更新到现在应该添加的令牌数
	elapsed := now.Sub(r.lastUpdate)
	tokensToAdd := int(elapsed.Seconds() * float64(r.rate))

	if tokensToAdd > 0 {
		r.tokens += tokensToAdd
		if r.tokens > r.capacity {
			r.tokens = r.capacity
		}
		r.lastUpdate = now
	}

	// 如果有令牌，消耗一个令牌并允许请求
	if r.tokens > 0 {
		r.tokens--
		return true
	}

	return false
}

// Wait 阻塞等待直到可以处理请求
func (r *RateLimiter) Wait() {
	for !r.Allow() {
		time.Sleep(100 * time.Millisecond)
	}
}

// SlidingWindowRateLimiter 滑动窗口速率限制器
type SlidingWindowRateLimiter struct {
	maxRequests int           // 时间窗口内允许的最大请求数
	window      time.Duration // 时间窗口大小
	requests    []time.Time   // 请求时间戳列表
	mu          sync.Mutex    // 互斥锁
}

// NewSlidingWindowRateLimiter 创建滑动窗口速率限制器
// maxRequests: 时间窗口内允许的最大请求数
// window: 时间窗口大小
func NewSlidingWindowRateLimiter(maxRequests int, window time.Duration) *SlidingWindowRateLimiter {
	return &SlidingWindowRateLimiter{
		maxRequests: maxRequests,
		window:      window,
		requests:    make([]time.Time, 0),
	}
}

// Allow 检查是否允许请求通过
func (r *SlidingWindowRateLimiter) Allow() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-r.window)

	// 移除窗口外的请求记录
	validRequests := make([]time.Time, 0)
	for _, reqTime := range r.requests {
		if reqTime.After(cutoff) {
			validRequests = append(validRequests, reqTime)
		}
	}
	r.requests = validRequests

	// 检查是否达到限制
	if len(r.requests) < r.maxRequests {
		r.requests = append(r.requests, now)
		return true
	}

	return false
}

// Wait 阻塞等待直到可以处理请求
func (r *SlidingWindowRateLimiter) Wait() {
	for !r.Allow() {
		time.Sleep(100 * time.Millisecond)
	}
}

// GetWaitTime 获取需要等待的时间
func (r *SlidingWindowRateLimiter) GetWaitTime() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.requests) < r.maxRequests {
		return 0
	}

	now := time.Now()
	cutoff := now.Add(-r.window)

	// 找到最早的在窗口内的请求
	oldestInWindow := now
	for _, reqTime := range r.requests {
		if reqTime.After(cutoff) && reqTime.Before(oldestInWindow) {
			oldestInWindow = reqTime
		}
	}

	// 计算需要等待的时间
	return oldestInWindow.Add(r.window).Sub(now)
}

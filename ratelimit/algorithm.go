package ratelimit

import (
	"sync"
	"time"
)

// RateLimitAlgorithm is the interface that all rate limiting algorithms must implement
type RateLimitAlgorithm interface {
	Allow(key string, cost int, rate int, window time.Duration, burst int) (*Response, error)
	Reset(key string) error
}

// TokenBucketAlgorithm implements the token bucket algorithm
type TokenBucketAlgorithm struct {
	buckets map[string]*BucketState
	mu      sync.RWMutex
}

func NewTokenBucketAlgorithm() *TokenBucketAlgorithm {
	return &TokenBucketAlgorithm{
		buckets: make(map[string]*BucketState),
	}
}

func (tb *TokenBucketAlgorithm) Allow(key string, cost int, rate int, window time.Duration, burst int) (*Response, error) {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	bucket, exists := tb.buckets[key]

	if !exists {
		bucket = &BucketState{
			Tokens:     float64(burst),
			LastRefill: now,
		}
		tb.buckets[key] = bucket
	}

	// Calculate tokens to add based on time elapsed
	elapsed := now.Sub(bucket.LastRefill)
	tokensToAdd := elapsed.Seconds() * (float64(rate) / window.Seconds())
	bucket.Tokens = min(bucket.Tokens+tokensToAdd, float64(burst))
	bucket.LastRefill = now

	allowed := bucket.Tokens >= float64(cost)
	remaining := int(bucket.Tokens)

	if allowed {
		bucket.Tokens -= float64(cost)
		remaining = int(bucket.Tokens)
	}

	// Calculate reset time (when bucket will be full again)
	tokensNeeded := float64(burst) - bucket.Tokens
	secondsToFull := tokensNeeded / (float64(rate) / window.Seconds())
	resetAt := now.Add(time.Duration(secondsToFull * float64(time.Second)))

	retryAfter := time.Duration(0)
	if !allowed {
		tokensNeeded := float64(cost) - bucket.Tokens
		secondsToWait := tokensNeeded / (float64(rate) / window.Seconds())
		retryAfter = time.Duration(secondsToWait * float64(time.Second))
	}

	return &Response{
		Allowed:     allowed,
		Limit:       burst,
		Remaining:   remaining,
		ResetAt:     resetAt,
		RetryAfter:  retryAfter,
		RequestCost: cost,
	}, nil
}

func (tb *TokenBucketAlgorithm) Reset(key string) error {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	delete(tb.buckets, key)
	return nil
}

// LeakyBucketAlgorithm implements the leaky bucket algorithm
type LeakyBucketAlgorithm struct {
	buckets map[string]*BucketState
	mu      sync.RWMutex
}

func NewLeakyBucketAlgorithm() *LeakyBucketAlgorithm {
	return &LeakyBucketAlgorithm{
		buckets: make(map[string]*BucketState),
	}
}

func (lb *LeakyBucketAlgorithm) Allow(key string, cost int, rate int, window time.Duration, burst int) (*Response, error) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	now := time.Now()
	bucket, exists := lb.buckets[key]

	if !exists {
		bucket = &BucketState{
			Tokens:      0,
			LeakStarted: now,
		}
		lb.buckets[key] = bucket
	}

	// Calculate leaked tokens
	elapsed := now.Sub(bucket.LeakStarted)
	leaked := elapsed.Seconds() * (float64(rate) / window.Seconds())
	bucket.Tokens = max(0, bucket.Tokens-leaked)
	bucket.LeakStarted = now

	// Try to add the request
	newTokens := bucket.Tokens + float64(cost)
	allowed := newTokens <= float64(burst)

	if allowed {
		bucket.Tokens = newTokens
	}

	remaining := burst - int(bucket.Tokens)
	if remaining < 0 {
		remaining = 0
	}

	resetAt := now.Add(time.Duration(bucket.Tokens / (float64(rate) / window.Seconds()) * float64(time.Second)))

	retryAfter := time.Duration(0)
	if !allowed {
		overflow := newTokens - float64(burst)
		secondsToWait := overflow / (float64(rate) / window.Seconds())
		retryAfter = time.Duration(secondsToWait * float64(time.Second))
	}

	return &Response{
		Allowed:     allowed,
		Limit:       burst,
		Remaining:   remaining,
		ResetAt:     resetAt,
		RetryAfter:  retryAfter,
		RequestCost: cost,
	}, nil
}

func (lb *LeakyBucketAlgorithm) Reset(key string) error {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	delete(lb.buckets, key)
	return nil
}

// SlidingWindowAlgorithm implements the sliding window algorithm
type SlidingWindowAlgorithm struct {
	windows map[string]*SlidingWindowState
	mu      sync.RWMutex
}

func NewSlidingWindowAlgorithm() *SlidingWindowAlgorithm {
	return &SlidingWindowAlgorithm{
		windows: make(map[string]*SlidingWindowState),
	}
}

func (sw *SlidingWindowAlgorithm) Allow(key string, cost int, rate int, window time.Duration, burst int) (*Response, error) {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	now := time.Now()
	state, exists := sw.windows[key]

	if !exists {
		state = &SlidingWindowState{
			Entries: []WindowEntry{},
		}
		sw.windows[key] = state
	}

	// Remove entries outside the window
	cutoff := now.Add(-window)
	validEntries := []WindowEntry{}
	totalCost := 0

	for _, entry := range state.Entries {
		if entry.Timestamp.After(cutoff) {
			validEntries = append(validEntries, entry)
			totalCost += entry.Cost
		}
	}

	state.Entries = validEntries

	// Check if we can allow this request
	allowed := totalCost+cost <= rate

	if allowed {
		state.Entries = append(state.Entries, WindowEntry{
			Timestamp: now,
			Cost:      cost,
		})
		totalCost += cost
	}

	remaining := rate - totalCost
	if remaining < 0 {
		remaining = 0
	}

	resetAt := now.Add(window)
	if len(state.Entries) > 0 {
		resetAt = state.Entries[0].Timestamp.Add(window)
	}

	retryAfter := time.Duration(0)
	if !allowed && len(state.Entries) > 0 {
		retryAfter = state.Entries[0].Timestamp.Add(window).Sub(now)
	}

	return &Response{
		Allowed:     allowed,
		Limit:       rate,
		Remaining:   remaining,
		ResetAt:     resetAt,
		RetryAfter:  retryAfter,
		RequestCost: cost,
	}, nil
}

func (sw *SlidingWindowAlgorithm) Reset(key string) error {
	sw.mu.Lock()
	defer sw.mu.Unlock()
	delete(sw.windows, key)
	return nil
}

// FixedWindowAlgorithm implements the fixed window algorithm
type FixedWindowAlgorithm struct {
	windows map[string]*FixedWindowState
	mu      sync.RWMutex
}

func NewFixedWindowAlgorithm() *FixedWindowAlgorithm {
	return &FixedWindowAlgorithm{
		windows: make(map[string]*FixedWindowState),
	}
}

func (fw *FixedWindowAlgorithm) Allow(key string, cost int, rate int, window time.Duration, burst int) (*Response, error) {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	now := time.Now()
	state, exists := fw.windows[key]

	if !exists || now.Sub(state.WindowStart) >= window {
		state = &FixedWindowState{
			Count:       0,
			WindowStart: now,
		}
		fw.windows[key] = state
	}

	// Check if we can allow this request
	allowed := state.Count+cost <= rate

	if allowed {
		state.Count += cost
	}

	remaining := rate - state.Count
	if remaining < 0 {
		remaining = 0
	}

	resetAt := state.WindowStart.Add(window)

	retryAfter := time.Duration(0)
	if !allowed {
		retryAfter = resetAt.Sub(now)
	}

	return &Response{
		Allowed:     allowed,
		Limit:       rate,
		Remaining:   remaining,
		ResetAt:     resetAt,
		RetryAfter:  retryAfter,
		RequestCost: cost,
	}, nil
}

func (fw *FixedWindowAlgorithm) Reset(key string) error {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	delete(fw.windows, key)
	return nil
}

// Helper functions
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

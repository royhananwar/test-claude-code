package ratelimit

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Limiter is the main rate limiter that orchestrates all features
type Limiter struct {
	config    *Config
	algorithm RateLimitAlgorithm
	analytics *Analytics
	mu        sync.RWMutex
	ctx       context.Context
	cancel    context.CancelFunc
}

// New creates a new rate limiter with the given configuration
func New(config *Config) (*Limiter, error) {
	if config == nil {
		config = DefaultConfig()
	}

	var algo RateLimitAlgorithm

	switch config.Algorithm {
	case TokenBucket:
		algo = NewTokenBucketAlgorithm()
	case LeakyBucket:
		algo = NewLeakyBucketAlgorithm()
	case SlidingWindow:
		algo = NewSlidingWindowAlgorithm()
	case FixedWindow:
		algo = NewFixedWindowAlgorithm()
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", config.Algorithm)
	}

	ctx, cancel := context.WithCancel(context.Background())

	limiter := &Limiter{
		config:    config,
		algorithm: algo,
		analytics: NewAnalytics(),
		ctx:       ctx,
		cancel:    cancel,
	}

	// Start cleanup routine
	if config.CleanupInterval > 0 {
		go limiter.cleanupRoutine()
	}

	return limiter, nil
}

// Allow checks if a request should be allowed
func (l *Limiter) Allow(req *Request) (*Response, error) {
	startTime := time.Now()

	// Set defaults
	if req.Cost == 0 {
		req.Cost = 1
	}
	if req.Timestamp.IsZero() {
		req.Timestamp = time.Now()
	}

	// Check blacklist first
	if l.config.IsBlacklisted(req.Key) {
		resp := &Response{
			Allowed:     false,
			Limit:       0,
			Remaining:   0,
			ResetAt:     time.Now(),
			RetryAfter:  time.Hour * 24, // Block for 24 hours
			RequestCost: req.Cost,
		}
		if l.config.EnableAnalytics {
			l.analytics.RecordRequest(req.Key, false, time.Since(startTime))
		}
		return resp, nil
	}

	// Check whitelist
	if l.config.IsWhitelisted(req.Key) {
		resp := &Response{
			Allowed:      true,
			Limit:        999999,
			Remaining:    999999,
			ResetAt:      time.Now().Add(time.Hour),
			RetryAfter:   0,
			RequestCost:  req.Cost,
			LimitBypass:  true,
			BypassReason: "whitelisted",
		}
		if l.config.EnableAnalytics {
			l.analytics.RecordRequest(req.Key, true, time.Since(startTime))
		}
		return resp, nil
	}

	// Check custom bypass function
	if l.config.BypassFunc != nil {
		if bypass, reason := l.config.BypassFunc(req); bypass {
			resp := &Response{
				Allowed:      true,
				Limit:        999999,
				Remaining:    999999,
				ResetAt:      time.Now().Add(time.Hour),
				RetryAfter:   0,
				RequestCost:  req.Cost,
				LimitBypass:  true,
				BypassReason: reason,
			}
			if l.config.EnableAnalytics {
				l.analytics.RecordRequest(req.Key, true, time.Since(startTime))
			}
			return resp, nil
		}
	}

	// Get configuration for this request
	rate, window, burst, algo := l.getConfigForRequest(req)

	// Apply custom cost function if configured
	cost := req.Cost
	if l.config.CustomCostFunc != nil {
		cost = l.config.CustomCostFunc(req)
	}

	// Create composite key for rate limiting that includes endpoint and tier
	// This ensures different endpoints and tiers have separate limits
	rateLimitKey := req.Key
	if req.Endpoint != "" {
		rateLimitKey = req.Key + ":" + req.Endpoint
	}
	if req.Metadata != nil {
		if tierStr, ok := req.Metadata["tier"]; ok {
			rateLimitKey = req.Key + ":tier:" + tierStr
		}
	}

	// Use the appropriate algorithm
	resp, err := algo.Allow(rateLimitKey, cost, rate, window, burst)
	if err != nil {
		return nil, err
	}

	// Record analytics (use original key, not composite)
	if l.config.EnableAnalytics {
		l.analytics.RecordRequest(req.Key, resp.Allowed, time.Since(startTime))
	}

	return resp, nil
}

// getConfigForRequest determines the rate limit configuration for a specific request
func (l *Limiter) getConfigForRequest(req *Request) (rate int, window time.Duration, burst int, algo RateLimitAlgorithm) {
	// Start with defaults
	rate = l.config.Rate
	window = l.config.Window
	burst = l.config.Burst
	algo = l.algorithm

	// Check for endpoint-specific config
	if req.Endpoint != "" {
		if endpointCfg := l.config.GetEndpointConfig(req.Endpoint); endpointCfg != nil {
			if endpointCfg.Disabled {
				// Return very high limits to effectively disable
				return 999999, time.Hour, 999999, algo
			}
			if endpointCfg.Rate > 0 {
				rate = endpointCfg.Rate
			}
			if endpointCfg.Window > 0 {
				window = endpointCfg.Window
			}
			if endpointCfg.Burst > 0 {
				burst = endpointCfg.Burst
			}
			// Note: We use the same algorithm instance for all configs
			// to maintain shared state per key
		}
	}

	// Check for tier-specific config (overrides endpoint config)
	if req.Metadata != nil {
		if tierStr, ok := req.Metadata["tier"]; ok {
			tier := UserTier(tierStr)
			if tierCfg := l.config.GetTierConfig(tier); tierCfg != nil {
				if tierCfg.Rate > 0 {
					rate = tierCfg.Rate
				}
				if tierCfg.Window > 0 {
					window = tierCfg.Window
				}
				if tierCfg.Burst > 0 {
					burst = tierCfg.Burst
				}
				// Note: We use the same algorithm instance for all configs
				// to maintain shared state per key
			}
		}
	}

	return rate, window, burst, algo
}

// Reset resets the rate limit for a specific key
func (l *Limiter) Reset(key string) error {
	return l.algorithm.Reset(key)
}

// GetStats returns statistics for a specific key
func (l *Limiter) GetStats(key string) *Stats {
	return l.analytics.GetStats(key)
}

// GetAllStats returns statistics for all keys
func (l *Limiter) GetAllStats() map[string]*Stats {
	return l.analytics.GetAllStats()
}

// GetTopKeys returns the top N keys by request count
func (l *Limiter) GetTopKeys(n int) []*Stats {
	return l.analytics.GetTopKeys(n)
}

// GetSummary returns a summary of all analytics
func (l *Limiter) GetSummary() *AnalyticsSummary {
	return l.analytics.GetSummary()
}

// ClearStats clears all statistics
func (l *Limiter) ClearStats() {
	l.analytics.Clear()
}

// ClearKeyStats clears statistics for a specific key
func (l *Limiter) ClearKeyStats(key string) {
	l.analytics.ClearKey(key)
}

// UpdateConfig updates the limiter configuration
func (l *Limiter) UpdateConfig(config *Config) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if config.Algorithm != l.config.Algorithm {
		// Switch algorithm
		switch config.Algorithm {
		case TokenBucket:
			l.algorithm = NewTokenBucketAlgorithm()
		case LeakyBucket:
			l.algorithm = NewLeakyBucketAlgorithm()
		case SlidingWindow:
			l.algorithm = NewSlidingWindowAlgorithm()
		case FixedWindow:
			l.algorithm = NewFixedWindowAlgorithm()
		default:
			return fmt.Errorf("unsupported algorithm: %s", config.Algorithm)
		}
	}

	l.config = config
	return nil
}

// GetConfig returns the current configuration
func (l *Limiter) GetConfig() *Config {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.config
}

// cleanupRoutine periodically cleans up old entries
func (l *Limiter) cleanupRoutine() {
	ticker := time.NewTicker(l.config.CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Cleanup logic can be implemented here
			// For now, it's a placeholder for future enhancements
		case <-l.ctx.Done():
			return
		}
	}
}

// Close stops the limiter and cleans up resources
func (l *Limiter) Close() error {
	l.cancel()
	return nil
}

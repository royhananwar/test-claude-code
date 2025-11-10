package ratelimit

import (
	"testing"
	"time"
)

func TestTokenBucketAlgorithm(t *testing.T) {
	config := DefaultConfig().
		WithAlgorithm(TokenBucket).
		WithRate(10, time.Second).
		WithBurst(5)

	limiter, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// First requests should be allowed (burst)
	for i := 0; i < 5; i++ {
		resp, err := limiter.Allow(&Request{Key: "test-key", Cost: 1})
		if err != nil {
			t.Fatalf("Request %d failed: %v", i, err)
		}
		if !resp.Allowed {
			t.Errorf("Request %d should be allowed", i)
		}
	}

	// Next request should be blocked (burst exhausted)
	resp, err := limiter.Allow(&Request{Key: "test-key", Cost: 1})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp.Allowed {
		t.Error("Request should be blocked after burst exhausted")
	}

	// Wait for token refill
	time.Sleep(200 * time.Millisecond)

	// Should be allowed again
	resp, err = limiter.Allow(&Request{Key: "test-key", Cost: 1})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if !resp.Allowed {
		t.Error("Request should be allowed after waiting")
	}
}

func TestLeakyBucketAlgorithm(t *testing.T) {
	config := DefaultConfig().
		WithAlgorithm(LeakyBucket).
		WithRate(10, time.Second).
		WithBurst(5)

	limiter, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Fill up the bucket
	for i := 0; i < 5; i++ {
		resp, err := limiter.Allow(&Request{Key: "test-key", Cost: 1})
		if err != nil {
			t.Fatalf("Request %d failed: %v", i, err)
		}
		if !resp.Allowed {
			t.Errorf("Request %d should be allowed", i)
		}
	}

	// Next request should be blocked
	resp, err := limiter.Allow(&Request{Key: "test-key", Cost: 1})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp.Allowed {
		t.Error("Request should be blocked when bucket is full")
	}
}

func TestSlidingWindowAlgorithm(t *testing.T) {
	config := DefaultConfig().
		WithAlgorithm(SlidingWindow).
		WithRate(5, time.Second)

	limiter, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Use up the limit
	for i := 0; i < 5; i++ {
		resp, err := limiter.Allow(&Request{Key: "test-key", Cost: 1})
		if err != nil {
			t.Fatalf("Request %d failed: %v", i, err)
		}
		if !resp.Allowed {
			t.Errorf("Request %d should be allowed", i)
		}
	}

	// Next request should be blocked
	resp, err := limiter.Allow(&Request{Key: "test-key", Cost: 1})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp.Allowed {
		t.Error("Request should be blocked after limit reached")
	}
}

func TestFixedWindowAlgorithm(t *testing.T) {
	config := DefaultConfig().
		WithAlgorithm(FixedWindow).
		WithRate(5, time.Second)

	limiter, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Use up the limit
	for i := 0; i < 5; i++ {
		resp, err := limiter.Allow(&Request{Key: "test-key", Cost: 1})
		if err != nil {
			t.Fatalf("Request %d failed: %v", i, err)
		}
		if !resp.Allowed {
			t.Errorf("Request %d should be allowed", i)
		}
	}

	// Next request should be blocked
	resp, err := limiter.Allow(&Request{Key: "test-key", Cost: 1})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp.Allowed {
		t.Error("Request should be blocked after limit reached")
	}

	// Wait for window to reset
	time.Sleep(1100 * time.Millisecond)

	// Should be allowed again
	resp, err = limiter.Allow(&Request{Key: "test-key", Cost: 1})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if !resp.Allowed {
		t.Error("Request should be allowed in new window")
	}
}

func TestWhitelist(t *testing.T) {
	config := DefaultConfig().
		WithRate(1, time.Second).
		WithWhitelist("whitelisted-key")

	limiter, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Whitelisted key should always be allowed
	for i := 0; i < 100; i++ {
		resp, err := limiter.Allow(&Request{Key: "whitelisted-key", Cost: 1})
		if err != nil {
			t.Fatalf("Request %d failed: %v", i, err)
		}
		if !resp.Allowed {
			t.Errorf("Whitelisted request %d should be allowed", i)
		}
		if !resp.LimitBypass {
			t.Error("Response should indicate limit bypass")
		}
	}
}

func TestBlacklist(t *testing.T) {
	config := DefaultConfig().
		WithRate(100, time.Second).
		WithBlacklist("blacklisted-key")

	limiter, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Blacklisted key should always be blocked
	resp, err := limiter.Allow(&Request{Key: "blacklisted-key", Cost: 1})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp.Allowed {
		t.Error("Blacklisted request should be blocked")
	}
}

func TestCustomCost(t *testing.T) {
	config := DefaultConfig().
		WithRate(10, time.Second).
		WithBurst(10)

	limiter, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Request with cost 5
	resp, err := limiter.Allow(&Request{Key: "test-key", Cost: 5})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if !resp.Allowed {
		t.Error("First request should be allowed")
	}

	// Request with cost 6 should be blocked (5 + 6 > 10)
	resp, err = limiter.Allow(&Request{Key: "test-key", Cost: 6})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp.Allowed {
		t.Error("Second request should be blocked due to high cost")
	}
}

func TestEndpointConfig(t *testing.T) {
	config := DefaultConfig().
		WithAlgorithm(FixedWindow).
		WithRate(10, time.Second).
		WithBurst(10).
		WithEndpoint("/api/expensive", &EndpointConfig{
			Rate:   2,
			Window: time.Second,
			Burst:  2,
		})

	limiter, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Test endpoint-specific limit
	for i := 0; i < 2; i++ {
		resp, err := limiter.Allow(&Request{
			Key:      "test-key",
			Endpoint: "/api/expensive",
			Cost:     1,
		})
		if err != nil {
			t.Fatalf("Request %d failed: %v", i, err)
		}
		if !resp.Allowed {
			t.Errorf("Request %d should be allowed", i)
		}
	}

	// Third request should be blocked
	resp, err := limiter.Allow(&Request{
		Key:      "test-key",
		Endpoint: "/api/expensive",
		Cost:     1,
	})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp.Allowed {
		t.Error("Third request should be blocked")
	}

	// Different endpoint should use default limit
	resp, err = limiter.Allow(&Request{
		Key:      "test-key",
		Endpoint: "/api/cheap",
		Cost:     1,
	})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if !resp.Allowed {
		t.Error("Request to different endpoint should be allowed")
	}
}

func TestTierConfig(t *testing.T) {
	config := DefaultConfig().
		WithAlgorithm(FixedWindow).
		WithRate(10, time.Second).
		WithBurst(10).
		WithTier(TierPremium, &TierConfig{
			Rate:   100,
			Window: time.Second,
			Burst:  100,
		})

	limiter, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Test premium tier
	for i := 0; i < 100; i++ {
		resp, err := limiter.Allow(&Request{
			Key:      "premium-user",
			Cost:     1,
			Metadata: map[string]string{"tier": string(TierPremium)},
		})
		if err != nil {
			t.Fatalf("Request %d failed: %v", i, err)
		}
		if !resp.Allowed {
			t.Errorf("Premium request %d should be allowed", i)
		}
	}

	// Test free tier (should have lower limit)
	for i := 0; i < 10; i++ {
		resp, err := limiter.Allow(&Request{
			Key:  "free-user",
			Cost: 1,
		})
		if err != nil {
			t.Fatalf("Request %d failed: %v", i, err)
		}
		if !resp.Allowed {
			t.Errorf("Free request %d should be allowed", i)
		}
	}

	// 11th request for free tier should be blocked
	resp, err := limiter.Allow(&Request{
		Key:  "free-user",
		Cost: 1,
	})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp.Allowed {
		t.Error("11th free tier request should be blocked")
	}
}

func TestAnalytics(t *testing.T) {
	config := DefaultConfig().
		WithAlgorithm(FixedWindow).
		WithRate(5, time.Second).
		WithBurst(5).
		WithAnalytics(true)

	limiter, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Make some requests
	for i := 0; i < 10; i++ {
		limiter.Allow(&Request{Key: "test-key", Cost: 1})
	}

	// Check stats
	stats := limiter.GetStats("test-key")
	if stats == nil {
		t.Fatal("Stats should not be nil")
	}
	if stats.TotalRequests != 10 {
		t.Errorf("Expected 10 total requests, got %d", stats.TotalRequests)
	}
	if stats.AllowedReqs != 5 {
		t.Errorf("Expected 5 allowed requests, got %d", stats.AllowedReqs)
	}
	if stats.BlockedReqs != 5 {
		t.Errorf("Expected 5 blocked requests, got %d", stats.BlockedReqs)
	}
}

func TestReset(t *testing.T) {
	config := DefaultConfig().
		WithAlgorithm(FixedWindow).
		WithRate(1, time.Second).
		WithBurst(1)

	limiter, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Use up the limit
	resp, _ := limiter.Allow(&Request{Key: "test-key", Cost: 1})
	if !resp.Allowed {
		t.Error("First request should be allowed")
	}

	// Second request should be blocked
	resp, _ = limiter.Allow(&Request{Key: "test-key", Cost: 1})
	if resp.Allowed {
		t.Error("Second request should be blocked")
	}

	// Reset the key
	err = limiter.Reset("test-key")
	if err != nil {
		t.Fatalf("Reset failed: %v", err)
	}

	// Should be allowed again
	resp, _ = limiter.Allow(&Request{Key: "test-key", Cost: 1})
	if !resp.Allowed {
		t.Error("Request should be allowed after reset")
	}
}

func TestBypassFunction(t *testing.T) {
	config := DefaultConfig().
		WithRate(1, time.Second)

	config.BypassFunc = func(req *Request) (bool, string) {
		if req.Metadata != nil && req.Metadata["admin"] == "true" {
			return true, "admin user"
		}
		return false, ""
	}

	limiter, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Admin requests should always be allowed
	for i := 0; i < 100; i++ {
		resp, err := limiter.Allow(&Request{
			Key:      "admin-key",
			Cost:     1,
			Metadata: map[string]string{"admin": "true"},
		})
		if err != nil {
			t.Fatalf("Request %d failed: %v", i, err)
		}
		if !resp.Allowed {
			t.Errorf("Admin request %d should be allowed", i)
		}
		if resp.BypassReason != "admin user" {
			t.Errorf("Expected bypass reason 'admin user', got '%s'", resp.BypassReason)
		}
	}
}

func BenchmarkTokenBucket(b *testing.B) {
	config := DefaultConfig().WithAlgorithm(TokenBucket)
	limiter, _ := New(config)
	defer limiter.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		limiter.Allow(&Request{Key: "bench-key", Cost: 1})
	}
}

func BenchmarkSlidingWindow(b *testing.B) {
	config := DefaultConfig().WithAlgorithm(SlidingWindow)
	limiter, _ := New(config)
	defer limiter.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		limiter.Allow(&Request{Key: "bench-key", Cost: 1})
	}
}

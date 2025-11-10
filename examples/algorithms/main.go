package main

import (
	"fmt"
	"log"
	"time"

	"github.com/royhananwar/advanced-ratelimit/ratelimit"
)

func main() {
	fmt.Println("=== Rate Limiting Algorithms Demo ===")

	// Test different algorithms
	algorithms := []ratelimit.Algorithm{
		ratelimit.TokenBucket,
		ratelimit.LeakyBucket,
		ratelimit.SlidingWindow,
		ratelimit.FixedWindow,
	}

	for _, algo := range algorithms {
		fmt.Printf("Testing %s algorithm:\n", algo)
		fmt.Println(string(make([]byte, 50)))

		testAlgorithm(algo)
		fmt.Println()
	}
}

func testAlgorithm(algo ratelimit.Algorithm) {
	// Create limiter with 5 requests per second
	config := ratelimit.DefaultConfig().
		WithAlgorithm(algo).
		WithRate(5, time.Second).
		WithBurst(3)

	limiter, err := ratelimit.New(config)
	if err != nil {
		log.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Make requests and observe behavior
	key := "test-key"

	// Burst: First 3 requests should succeed immediately
	fmt.Println("Phase 1: Burst (should allow 3 requests)")
	for i := 1; i <= 5; i++ {
		resp, _ := limiter.Allow(&ratelimit.Request{Key: key, Cost: 1})
		status := "✓ ALLOWED"
		if !resp.Allowed {
			status = "✗ BLOCKED"
		}
		fmt.Printf("  Request %d: %s (Remaining: %d, Reset in: %v)\n",
			i, status, resp.Remaining, time.Until(resp.ResetAt).Round(time.Millisecond))
		time.Sleep(50 * time.Millisecond)
	}

	fmt.Println("\nPhase 2: Wait 500ms and try again")
	time.Sleep(500 * time.Millisecond)

	for i := 1; i <= 3; i++ {
		resp, _ := limiter.Allow(&ratelimit.Request{Key: key, Cost: 1})
		status := "✓ ALLOWED"
		if !resp.Allowed {
			status = "✗ BLOCKED"
		}
		fmt.Printf("  Request %d: %s (Remaining: %d, Reset in: %v)\n",
			i, status, resp.Remaining, time.Until(resp.ResetAt).Round(time.Millisecond))
		time.Sleep(50 * time.Millisecond)
	}

	// Show statistics
	stats := limiter.GetStats(key)
	if stats != nil {
		fmt.Printf("\nStatistics for %s:\n", algo)
		fmt.Printf("  Total Requests: %d\n", stats.TotalRequests)
		fmt.Printf("  Allowed: %d\n", stats.AllowedReqs)
		fmt.Printf("  Blocked: %d\n", stats.BlockedReqs)
		fmt.Printf("  Block Rate: %.1f%%\n", float64(stats.BlockedReqs)/float64(stats.TotalRequests)*100)
	}
}

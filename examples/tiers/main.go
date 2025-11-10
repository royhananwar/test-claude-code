package main

import (
	"fmt"
	"log"
	"time"

	"github.com/royhananwar/advanced-ratelimit/ratelimit"
)

func main() {
	fmt.Println("=== Multi-Tier Rate Limiting Demo ===")

	// Create limiter with tier-based configuration
	config := ratelimit.DefaultConfig()

	// Configure different tiers
	config.WithTier(ratelimit.TierFree, &ratelimit.TierConfig{
		Rate:      10,
		Window:    time.Minute,
		Burst:     2,
		Algorithm: ratelimit.FixedWindow,
	})

	config.WithTier(ratelimit.TierBasic, &ratelimit.TierConfig{
		Rate:      50,
		Window:    time.Minute,
		Burst:     10,
		Algorithm: ratelimit.SlidingWindow,
	})

	config.WithTier(ratelimit.TierPremium, &ratelimit.TierConfig{
		Rate:      200,
		Window:    time.Minute,
		Burst:     50,
		Algorithm: ratelimit.TokenBucket,
	})

	config.WithTier(ratelimit.TierEnterprise, &ratelimit.TierConfig{
		Rate:      1000,
		Window:    time.Minute,
		Burst:     200,
		Algorithm: ratelimit.TokenBucket,
	})

	limiter, err := ratelimit.New(config)
	if err != nil {
		log.Fatalf("Failed to create limiter: %v", err)
	}
	defer limiter.Close()

	// Simulate users from different tiers
	users := []struct {
		ID   string
		Tier ratelimit.UserTier
		Name string
	}{
		{"user-free-001", ratelimit.TierFree, "Free User"},
		{"user-basic-001", ratelimit.TierBasic, "Basic User"},
		{"user-premium-001", ratelimit.TierPremium, "Premium User"},
		{"user-enterprise-001", ratelimit.TierEnterprise, "Enterprise User"},
	}

	// Make requests for each user
	for _, user := range users {
		fmt.Printf("Testing %s (%s):\n", user.Name, user.Tier)
		fmt.Println(string(make([]byte, 50)))

		allowed := 0
		blocked := 0

		// Try 15 requests quickly
		for i := 1; i <= 15; i++ {
			resp, _ := limiter.Allow(&ratelimit.Request{
				Key:      user.ID,
				Cost:     1,
				Metadata: map[string]string{"tier": string(user.Tier)},
			})

			if resp.Allowed {
				allowed++
			} else {
				blocked++
			}

			status := "✓"
			if !resp.Allowed {
				status = "✗"
			}

			if i <= 5 || !resp.Allowed {
				fmt.Printf("  Request %2d: %s (Limit: %d, Remaining: %d)\n",
					i, status, resp.Limit, resp.Remaining)
			} else if i == 6 {
				fmt.Printf("  ... (showing only first 5 allowed)\n")
			}

			time.Sleep(10 * time.Millisecond)
		}

		fmt.Printf("\nSummary:\n")
		fmt.Printf("  Allowed: %d\n", allowed)
		fmt.Printf("  Blocked: %d\n", blocked)
		fmt.Printf("  Success Rate: %.1f%%\n\n", float64(allowed)/15*100)

		// Show detailed stats
		stats := limiter.GetStats(user.ID)
		if stats != nil {
			fmt.Printf("  Statistics:\n")
			fmt.Printf("    Total Requests: %d\n", stats.TotalRequests)
			fmt.Printf("    Allowed: %d\n", stats.AllowedReqs)
			fmt.Printf("    Blocked: %d\n", stats.BlockedReqs)
			fmt.Printf("    First Request: %s\n", stats.FirstRequest.Format(time.RFC3339))
			fmt.Printf("    Last Request: %s\n\n", stats.LastRequest.Format(time.RFC3339))
		}
	}

	// Show overall summary
	fmt.Println("=== Overall Summary ===")
	summary := limiter.GetSummary()
	fmt.Printf("Total Users: %d\n", summary.TotalKeys)
	fmt.Printf("Total Requests: %d\n", summary.TotalRequests)
	fmt.Printf("Total Allowed: %d\n", summary.TotalAllowed)
	fmt.Printf("Total Blocked: %d\n", summary.TotalBlocked)
	fmt.Printf("Overall Block Rate: %.2f%%\n", summary.BlockRate)
}

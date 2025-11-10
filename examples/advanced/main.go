package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/royhananwar/advanced-ratelimit/dashboard"
	"github.com/royhananwar/advanced-ratelimit/middleware"
	"github.com/royhananwar/advanced-ratelimit/ratelimit"
)

func main() {
	// Create an advanced configuration with multiple features
	config := ratelimit.DefaultConfig().
		WithAlgorithm(ratelimit.SlidingWindow).
		WithRate(100, time.Minute).
		WithBurst(20)

	// Configure endpoint-specific limits
	config.WithEndpoint("/api/expensive", &ratelimit.EndpointConfig{
		Rate:      10,
		Window:    time.Minute,
		Algorithm: ratelimit.LeakyBucket,
	}).WithEndpoint("/api/upload", &ratelimit.EndpointConfig{
		Rate:      5,
		Window:    time.Minute,
		Burst:     2,
		Algorithm: ratelimit.TokenBucket,
	})

	// Configure tier-based limits
	config.WithTier(ratelimit.TierFree, &ratelimit.TierConfig{
		Rate:      50,
		Window:    time.Minute,
		Burst:     5,
		Algorithm: ratelimit.FixedWindow,
	}).WithTier(ratelimit.TierPremium, &ratelimit.TierConfig{
		Rate:      500,
		Window:    time.Minute,
		Burst:     50,
		Algorithm: ratelimit.TokenBucket,
	}).WithTier(ratelimit.TierEnterprise, &ratelimit.TierConfig{
		Rate:      5000,
		Window:    time.Minute,
		Burst:     500,
		Algorithm: ratelimit.TokenBucket,
	})

	// Configure whitelist and blacklist
	config.WithWhitelist("admin-api-key", "monitoring-service")
	config.WithBlacklist("blocked-user-123", "abusive-ip")

	// Custom cost function based on request size
	config.CustomCostFunc = func(req *ratelimit.Request) int {
		// Base cost
		cost := req.Cost

		// Increase cost for expensive operations
		if req.Endpoint == "/api/expensive" {
			cost *= 3
		}

		// Increase cost based on custom metadata
		if req.Metadata != nil {
			if req.Metadata["batch"] == "true" {
				cost *= 5
			}
		}

		return cost
	}

	// Custom bypass function for special cases
	config.BypassFunc = func(req *ratelimit.Request) (bool, string) {
		// Bypass for internal services
		if req.Metadata != nil && req.Metadata["internal"] == "true" {
			return true, "internal service"
		}

		// Bypass for emergency endpoints during incidents
		if req.Endpoint == "/api/emergency" && req.Metadata["incident"] == "true" {
			return true, "emergency incident response"
		}

		return false, ""
	}

	// Create the rate limiter
	limiter, err := ratelimit.New(config)
	if err != nil {
		log.Fatalf("Failed to create rate limiter: %v", err)
	}
	defer limiter.Close()

	// Create custom key extractor that considers user tier
	customKeyExtractor := func(r *http.Request) string {
		// Try API key first
		if apiKey := r.Header.Get("X-API-Key"); apiKey != "" {
			return apiKey
		}

		// Try user ID
		if userID := r.Header.Get("X-User-ID"); userID != "" {
			return "user:" + userID
		}

		// Fall back to IP
		return middleware.GetClientIP(r)
	}

	// Create HTTP middleware
	rateLimitMiddleware := middleware.NewHTTPMiddleware(limiter, customKeyExtractor)

	// Create handlers for different endpoints
	standardHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"message": "Standard endpoint", "timestamp": "%s"}`, time.Now().Format(time.RFC3339))
	})

	expensiveHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate expensive operation
		time.Sleep(100 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"message": "Expensive operation completed", "timestamp": "%s"}`, time.Now().Format(time.RFC3339))
	})

	uploadHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"message": "File uploaded successfully", "timestamp": "%s"}`, time.Now().Format(time.RFC3339))
	})

	// Apply rate limiting to all endpoints
	http.Handle("/api/standard", rateLimitMiddleware.Middleware(standardHandler))
	http.Handle("/api/expensive", rateLimitMiddleware.Middleware(expensiveHandler))
	http.Handle("/api/upload", rateLimitMiddleware.Middleware(uploadHandler))

	// Stats endpoint (no rate limiting)
	http.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		summary := limiter.GetSummary()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
  "total_keys": %d,
  "total_requests": %d,
  "total_allowed": %d,
  "total_blocked": %d,
  "block_rate": %.2f
}`, summary.TotalKeys, summary.TotalRequests, summary.TotalAllowed, summary.TotalBlocked, summary.BlockRate)
	})

	// Start dashboard
	dashboardServer := dashboard.NewServer(limiter)
	go func() {
		log.Println("Dashboard available at http://localhost:8081")
		if err := dashboardServer.Start(":8081"); err != nil {
			log.Printf("Dashboard server error: %v", err)
		}
	}()

	// Start the API server
	log.Println("API server starting on http://localhost:8080")
	log.Println("\nTry these commands:")
	log.Println("  curl http://localhost:8080/api/standard")
	log.Println("  curl http://localhost:8080/api/expensive")
	log.Println("  curl -H 'X-User-Tier: premium' http://localhost:8080/api/standard")
	log.Println("  curl http://localhost:8080/api/stats")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

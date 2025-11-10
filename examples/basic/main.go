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
	// Create a basic rate limiter configuration
	// Allows 10 requests per minute with a burst of 5
	config := ratelimit.DefaultConfig().
		WithAlgorithm(ratelimit.TokenBucket).
		WithRate(10, time.Minute).
		WithBurst(5)

	// Create the rate limiter
	limiter, err := ratelimit.New(config)
	if err != nil {
		log.Fatalf("Failed to create rate limiter: %v", err)
	}
	defer limiter.Close()

	// Create HTTP middleware
	rateLimitMiddleware := middleware.NewHTTPMiddleware(limiter, middleware.DefaultKeyExtractor)

	// Create a simple HTTP handler
	apiHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"message": "Hello, World!", "timestamp": "%s"}`, time.Now().Format(time.RFC3339))
	})

	// Apply rate limiting middleware
	http.Handle("/api/hello", rateLimitMiddleware.Middleware(apiHandler))

	// Health check endpoint (no rate limiting)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	})

	// Start dashboard on a separate port
	dashboardServer := dashboard.NewServer(limiter)
	go func() {
		log.Println("Dashboard available at http://localhost:8081")
		if err := dashboardServer.Start(":8081"); err != nil {
			log.Printf("Dashboard server error: %v", err)
		}
	}()

	// Start the API server
	log.Println("API server starting on http://localhost:8080")
	log.Println("Try: curl http://localhost:8080/api/hello")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

# 🚦 Advanced Rate Limiter for Go

A comprehensive, feature-rich rate limiting library for Go with multiple algorithms, advanced configuration options, analytics, and a beautiful web dashboard.

## ✨ Features

### Core Capabilities
- **Multiple Algorithms**: Token Bucket, Leaky Bucket, Sliding Window, Fixed Window
- **Flexible Key Management**: Rate limit by IP, User ID, API Key, or custom identifiers
- **Per-Endpoint Configuration**: Different limits for different API endpoints
- **Multi-Tier Support**: Dynamic rate limits based on user subscription tiers
- **Whitelist/Blacklist**: Bypass or block specific keys
- **Custom Request Costs**: Assign different costs to different operations
- **Burst Allowance**: Allow temporary bursts beyond the base rate
- **Custom Bypass Logic**: Implement custom rules for bypassing rate limits
- **In-Memory Storage**: Fast, zero-dependency storage (Redis support planned)

### HTTP Integration
- **Easy Middleware**: Drop-in middleware for standard `net/http`
- **Rate Limit Headers**: Automatic `X-RateLimit-*` headers
- **Custom Key Extractors**: Extract keys from headers, query params, or request body
- **Flexible Response Handlers**: Customize rate limit exceeded responses

### Analytics & Monitoring
- **Detailed Statistics**: Track requests, allows, blocks, and more per key
- **Summary Metrics**: Overall statistics across all keys
- **Top Keys Tracking**: Identify your heaviest users
- **Average Latency**: Monitor rate limiter performance
- **Web Dashboard**: Beautiful real-time monitoring UI

## 📦 Installation

```bash
go get github.com/royhananwar/advanced-ratelimit
```

## 🚀 Quick Start

### Basic Usage

```go
package main

import (
    "time"
    "github.com/royhananwar/advanced-ratelimit/ratelimit"
)

func main() {
    // Create a rate limiter: 100 requests per minute, burst of 10
    config := ratelimit.DefaultConfig().
        WithAlgorithm(ratelimit.TokenBucket).
        WithRate(100, time.Minute).
        WithBurst(10)

    limiter, err := ratelimit.New(config)
    if err != nil {
        panic(err)
    }
    defer limiter.Close()

    // Check if a request should be allowed
    resp, err := limiter.Allow(&ratelimit.Request{
        Key:  "user-123",
        Cost: 1,
    })

    if resp.Allowed {
        // Process the request
    } else {
        // Return 429 Too Many Requests
        // Retry after: resp.RetryAfter
    }
}
```

### HTTP Middleware

```go
package main

import (
    "net/http"
    "time"
    "github.com/royhananwar/advanced-ratelimit/ratelimit"
    "github.com/royhananwar/advanced-ratelimit/middleware"
)

func main() {
    // Create rate limiter
    config := ratelimit.DefaultConfig().
        WithRate(100, time.Minute)

    limiter, _ := ratelimit.New(config)
    defer limiter.Close()

    // Create middleware
    rateLimitMiddleware := middleware.NewHTTPMiddleware(
        limiter,
        middleware.DefaultKeyExtractor, // Extract key from IP or API key
    )

    // Apply to your handlers
    http.Handle("/api/hello", rateLimitMiddleware.Middleware(
        http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            w.Write([]byte("Hello, World!"))
        }),
    ))

    http.ListenAndServe(":8080", nil)
}
```

## 📚 Algorithms

### Token Bucket
Best for allowing bursts while maintaining average rate.

```go
config := ratelimit.DefaultConfig().
    WithAlgorithm(ratelimit.TokenBucket).
    WithRate(100, time.Minute).
    WithBurst(20) // Allow bursts up to 20 tokens
```

**Use Cases**: APIs that benefit from burst tolerance, general-purpose rate limiting

### Leaky Bucket
Enforces a constant processing rate, smoothing out bursts.

```go
config := ratelimit.DefaultConfig().
    WithAlgorithm(ratelimit.LeakyBucket).
    WithRate(100, time.Minute).
    WithBurst(10)
```

**Use Cases**: Protecting downstream services, traffic shaping

### Sliding Window
Accurate rate limiting over a rolling time window.

```go
config := ratelimit.DefaultConfig().
    WithAlgorithm(ratelimit.SlidingWindow).
    WithRate(100, time.Minute)
```

**Use Cases**: Strict rate enforcement, analytics APIs

### Fixed Window
Simple, efficient counter that resets at fixed intervals.

```go
config := ratelimit.DefaultConfig().
    WithAlgorithm(ratelimit.FixedWindow).
    WithRate(100, time.Minute)
```

**Use Cases**: Simple quotas, cost-effective rate limiting

## 🎯 Advanced Features

### Per-Endpoint Configuration

```go
config := ratelimit.DefaultConfig().
    WithRate(100, time.Minute). // Default rate
    WithEndpoint("/api/expensive", &ratelimit.EndpointConfig{
        Rate:      10,
        Window:    time.Minute,
        Algorithm: ratelimit.LeakyBucket,
    }).
    WithEndpoint("/api/upload", &ratelimit.EndpointConfig{
        Rate:   5,
        Window: time.Minute,
        Burst:  2,
    })
```

### Multi-Tier Rate Limiting

```go
config := ratelimit.DefaultConfig().
    WithTier(ratelimit.TierFree, &ratelimit.TierConfig{
        Rate:   50,
        Window: time.Minute,
        Burst:  5,
    }).
    WithTier(ratelimit.TierPremium, &ratelimit.TierConfig{
        Rate:   500,
        Window: time.Minute,
        Burst:  50,
    }).
    WithTier(ratelimit.TierEnterprise, &ratelimit.TierConfig{
        Rate:   5000,
        Window: time.Minute,
        Burst:  500,
    })

// Use in requests
limiter.Allow(&ratelimit.Request{
    Key: "user-123",
    Metadata: map[string]string{"tier": "premium"},
})
```

### Whitelist & Blacklist

```go
config := ratelimit.DefaultConfig().
    WithWhitelist("admin-api-key", "monitoring-service"). // Never rate limited
    WithBlacklist("abusive-user", "blocked-ip")            // Always blocked
```

### Custom Request Cost

```go
config := ratelimit.DefaultConfig()
config.CustomCostFunc = func(req *ratelimit.Request) int {
    // Expensive operations cost more
    if req.Endpoint == "/api/ml/train" {
        return 10
    }

    // Batch operations
    if req.Metadata["batch"] == "true" {
        return 5
    }

    return 1 // Default cost
}
```

### Custom Bypass Logic

```go
config := ratelimit.DefaultConfig()
config.BypassFunc = func(req *ratelimit.Request) (bool, string) {
    // Bypass for internal services
    if req.Metadata["internal"] == "true" {
        return true, "internal service"
    }

    // Bypass during emergencies
    if req.Metadata["emergency"] == "true" {
        return true, "emergency override"
    }

    return false, ""
}
```

## 📊 Analytics & Monitoring

### Get Statistics

```go
// Statistics for a specific key
stats := limiter.GetStats("user-123")
fmt.Printf("Total: %d, Allowed: %d, Blocked: %d\n",
    stats.TotalRequests, stats.AllowedReqs, stats.BlockedReqs)

// Top keys by request count
topKeys := limiter.GetTopKeys(10)

// Overall summary
summary := limiter.GetSummary()
fmt.Printf("Block Rate: %.2f%%\n", summary.BlockRate)
```

### Web Dashboard

```go
import "github.com/royhananwar/advanced-ratelimit/dashboard"

// Create dashboard server
dashboardServer := dashboard.NewServer(limiter)
go dashboardServer.Start(":8081")

// Access at http://localhost:8081
```

Features:
- 📈 Real-time statistics
- 📊 Top keys by usage
- ⚙️ Configuration display
- 🔄 Auto-refresh
- 🎨 Beautiful, responsive UI

## 🔧 Configuration Reference

### Config Options

| Option | Type | Description | Default |
|--------|------|-------------|---------|
| `Algorithm` | `Algorithm` | Rate limiting algorithm | `TokenBucket` |
| `Rate` | `int` | Requests allowed per window | `100` |
| `Window` | `time.Duration` | Time window for rate | `1 minute` |
| `Burst` | `int` | Burst allowance | `10` |
| `EndpointConfigs` | `map[string]*EndpointConfig` | Per-endpoint configs | `{}` |
| `TierConfigs` | `map[UserTier]*TierConfig` | Per-tier configs | `{}` |
| `Whitelist` | `[]string` | Keys that bypass limits | `[]` |
| `Blacklist` | `[]string` | Keys that are always blocked | `[]` |
| `CustomCostFunc` | `func(*Request) int` | Custom cost calculator | `nil` |
| `BypassFunc` | `func(*Request) (bool, string)` | Custom bypass logic | `nil` |
| `EnableAnalytics` | `bool` | Enable statistics tracking | `true` |
| `CleanupInterval` | `time.Duration` | How often to cleanup old data | `10 minutes` |
| `MaxKeys` | `int` | Maximum keys to track (0 = unlimited) | `10000` |
| `IncludeHeaders` | `bool` | Include rate limit headers | `true` |

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `Allowed` | `bool` | Whether request is allowed |
| `Limit` | `int` | Total limit for this key |
| `Remaining` | `int` | Remaining requests |
| `ResetAt` | `time.Time` | When the limit resets |
| `RetryAfter` | `time.Duration` | Time to wait before retrying |
| `RequestCost` | `int` | Cost of this request |
| `LimitBypass` | `bool` | Whether limit was bypassed |
| `BypassReason` | `string` | Reason for bypass |

## 🧪 Examples

The `examples/` directory contains comprehensive examples:

- **basic**: Simple HTTP API with rate limiting
- **advanced**: All features including tiers, endpoints, custom costs
- **algorithms**: Compare different algorithms
- **tiers**: Multi-tier rate limiting demonstration

Run examples:

```bash
# Basic example
go run examples/basic/main.go

# Advanced example with all features
go run examples/advanced/main.go

# Algorithm comparison
go run examples/algorithms/main.go

# Multi-tier demonstration
go run examples/tiers/main.go
```

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run benchmarks
go test -bench=. ./...
```

## 🎯 Use Cases

- **API Rate Limiting**: Protect your APIs from abuse
- **DDoS Protection**: First line of defense against attacks
- **Resource Management**: Prevent resource exhaustion
- **Fair Usage**: Ensure fair access for all users
- **Cost Control**: Limit expensive operations
- **Multi-Tenant SaaS**: Different limits for different tiers
- **Microservices**: Rate limit inter-service communication

## 📈 Performance

Benchmarks on a typical development machine:

```
BenchmarkTokenBucket-8      3000000    450 ns/op
BenchmarkSlidingWindow-8    2000000    780 ns/op
```

- **Low Latency**: Sub-microsecond overhead
- **High Throughput**: Millions of requests per second
- **Memory Efficient**: Minimal memory footprint per key
- **Thread Safe**: Concurrent-safe with minimal locking

## 🗺️ Roadmap

- [ ] Redis backend for distributed rate limiting
- [ ] PostgreSQL/MySQL backend
- [ ] gRPC support
- [ ] Prometheus metrics exporter
- [ ] Rate limit warming/cooldown
- [ ] Dynamic configuration updates
- [ ] Circuit breaker integration
- [ ] GraphQL support

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📝 License

MIT License - see LICENSE file for details

## 🙏 Acknowledgments

Built with ❤️ for the Go community.

## 📞 Support

- Issues: [GitHub Issues](https://github.com/royhananwar/advanced-ratelimit/issues)
- Documentation: This README
- Examples: See `examples/` directory

---

**Star ⭐ this repo if you find it useful!**

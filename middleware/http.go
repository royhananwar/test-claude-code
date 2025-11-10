package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/royhananwar/advanced-ratelimit/ratelimit"
)

// KeyExtractor is a function that extracts the rate limit key from a request
type KeyExtractor func(*http.Request) string

// HTTPMiddleware wraps the rate limiter for use with HTTP handlers
type HTTPMiddleware struct {
	limiter      *ratelimit.Limiter
	keyExtractor KeyExtractor
	onRateLimit  func(http.ResponseWriter, *http.Request, *ratelimit.Response)
}

// NewHTTPMiddleware creates a new HTTP middleware
func NewHTTPMiddleware(limiter *ratelimit.Limiter, keyExtractor KeyExtractor) *HTTPMiddleware {
	if keyExtractor == nil {
		keyExtractor = DefaultKeyExtractor
	}

	return &HTTPMiddleware{
		limiter:      limiter,
		keyExtractor: keyExtractor,
		onRateLimit:  DefaultRateLimitHandler,
	}
}

// WithOnRateLimit sets a custom handler for rate limit exceeded
func (m *HTTPMiddleware) WithOnRateLimit(handler func(http.ResponseWriter, *http.Request, *ratelimit.Response)) *HTTPMiddleware {
	m.onRateLimit = handler
	return m
}

// Middleware returns the HTTP middleware handler
func (m *HTTPMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract key from request
		key := m.keyExtractor(r)

		// Extract tier from headers or query params (if any)
		metadata := make(map[string]string)
		if tier := r.Header.Get("X-User-Tier"); tier != "" {
			metadata["tier"] = tier
		}

		// Create rate limit request
		req := &ratelimit.Request{
			Key:      key,
			Endpoint: r.URL.Path,
			Metadata: metadata,
			Cost:     GetRequestCost(r),
		}

		// Check rate limit
		resp, err := m.limiter.Allow(req)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Add rate limit headers if configured
		if m.limiter.GetConfig().IncludeHeaders {
			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(resp.Limit))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(resp.Remaining))
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resp.ResetAt.Unix(), 10))

			if resp.LimitBypass {
				w.Header().Set("X-RateLimit-Bypass", "true")
				w.Header().Set("X-RateLimit-Bypass-Reason", resp.BypassReason)
			}
		}

		// Check if request is allowed
		if !resp.Allowed {
			w.Header().Set("Retry-After", strconv.FormatInt(int64(resp.RetryAfter.Seconds()), 10))
			m.onRateLimit(w, r, resp)
			return
		}

		// Continue to next handler
		next.ServeHTTP(w, r)
	})
}

// Handler wraps an http.HandlerFunc with rate limiting
func (m *HTTPMiddleware) Handler(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.Middleware(http.HandlerFunc(next)).ServeHTTP(w, r)
	}
}

// DefaultKeyExtractor extracts the key from the client IP and API key header
func DefaultKeyExtractor(r *http.Request) string {
	// Try API key first
	if apiKey := r.Header.Get("X-API-Key"); apiKey != "" {
		return "apikey:" + apiKey
	}

	// Try Authorization header
	if auth := r.Header.Get("Authorization"); auth != "" {
		// Extract bearer token or basic auth
		parts := strings.Split(auth, " ")
		if len(parts) == 2 {
			return "auth:" + parts[1]
		}
	}

	// Fall back to IP address
	ip := GetClientIP(r)
	return "ip:" + ip
}

// IPKeyExtractor extracts only the IP address
func IPKeyExtractor(r *http.Request) string {
	return GetClientIP(r)
}

// APIKeyExtractor extracts only the API key
func APIKeyExtractor(r *http.Request) string {
	if apiKey := r.Header.Get("X-API-Key"); apiKey != "" {
		return apiKey
	}
	return ""
}

// UserIDExtractor extracts the user ID from a custom header
func UserIDExtractor(headerName string) KeyExtractor {
	return func(r *http.Request) string {
		if userID := r.Header.Get(headerName); userID != "" {
			return userID
		}
		return DefaultKeyExtractor(r)
	}
}

// GetClientIP extracts the client IP from the request
func GetClientIP(r *http.Request) string {
	// Try X-Forwarded-For header first
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Try X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}

	return ip
}

// GetRequestCost calculates the cost of a request (default: 1)
// Can be customized based on request properties
func GetRequestCost(r *http.Request) int {
	// Check for custom cost header
	if costStr := r.Header.Get("X-Request-Cost"); costStr != "" {
		if cost, err := strconv.Atoi(costStr); err == nil && cost > 0 {
			return cost
		}
	}

	// Default cost based on method
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		return 1
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		return 2
	case http.MethodDelete:
		return 3
	default:
		return 1
	}
}

// DefaultRateLimitHandler is the default handler for rate limit exceeded
func DefaultRateLimitHandler(w http.ResponseWriter, r *http.Request, resp *ratelimit.Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusTooManyRequests)

	response := fmt.Sprintf(`{
  "error": "rate_limit_exceeded",
  "message": "Rate limit exceeded. Please try again later.",
  "limit": %d,
  "remaining": %d,
  "reset_at": %d,
  "retry_after": %d
}`, resp.Limit, resp.Remaining, resp.ResetAt.Unix(), int64(resp.RetryAfter.Seconds()))

	w.Write([]byte(response))
}

// CustomRateLimitHandler creates a custom handler with a custom message
func CustomRateLimitHandler(message string) func(http.ResponseWriter, *http.Request, *ratelimit.Response) {
	return func(w http.ResponseWriter, r *http.Request, resp *ratelimit.Response) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)

		response := fmt.Sprintf(`{
  "error": "rate_limit_exceeded",
  "message": "%s",
  "limit": %d,
  "remaining": %d,
  "reset_at": %d,
  "retry_after": %d
}`, message, resp.Limit, resp.Remaining, resp.ResetAt.Unix(), int64(resp.RetryAfter.Seconds()))

		w.Write([]byte(response))
	}
}

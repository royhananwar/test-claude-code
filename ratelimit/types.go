package ratelimit

import (
	"sync"
	"time"
)

// Algorithm represents the rate limiting algorithm type
type Algorithm string

const (
	TokenBucket   Algorithm = "token_bucket"
	LeakyBucket   Algorithm = "leaky_bucket"
	SlidingWindow Algorithm = "sliding_window"
	FixedWindow   Algorithm = "fixed_window"
)

// UserTier represents different user subscription tiers
type UserTier string

const (
	TierFree       UserTier = "free"
	TierBasic      UserTier = "basic"
	TierPremium    UserTier = "premium"
	TierEnterprise UserTier = "enterprise"
)

// Request represents a rate limit request
type Request struct {
	Key       string            // User ID, IP, API key, etc.
	Cost      int               // Custom cost for this request (default: 1)
	Endpoint  string            // API endpoint
	Metadata  map[string]string // Additional metadata
	Timestamp time.Time         // Request timestamp
}

// Response represents the result of a rate limit check
type Response struct {
	Allowed       bool          // Whether the request is allowed
	Limit         int           // Total limit
	Remaining     int           // Remaining requests
	ResetAt       time.Time     // When the limit resets
	RetryAfter    time.Duration // How long to wait before retrying (if not allowed)
	RequestCost   int           // Cost of this request
	LimitBypass   bool          // Whether limit was bypassed
	BypassReason  string        // Reason for bypass
}

// Stats represents statistics for a key
type Stats struct {
	Key            string
	TotalRequests  int64
	AllowedReqs    int64
	BlockedReqs    int64
	LastRequest    time.Time
	FirstRequest   time.Time
	AverageLatency time.Duration
	mu             sync.RWMutex
}

// WindowEntry represents a request in a sliding window
type WindowEntry struct {
	Timestamp time.Time
	Cost      int
}

// BucketState represents the state of a token/leaky bucket
type BucketState struct {
	Tokens       float64
	LastRefill   time.Time
	LeakStarted  time.Time
	mu           sync.RWMutex
}

// FixedWindowState represents the state of a fixed window
type FixedWindowState struct {
	Count      int
	WindowStart time.Time
	mu         sync.RWMutex
}

// SlidingWindowState represents the state of a sliding window
type SlidingWindowState struct {
	Entries []WindowEntry
	mu      sync.RWMutex
}

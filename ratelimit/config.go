package ratelimit

import (
	"time"
)

// Config represents the rate limiter configuration
type Config struct {
	// Algorithm specifies which rate limiting algorithm to use
	Algorithm Algorithm

	// Rate is the number of requests allowed per Window
	Rate int

	// Window is the time window for rate limiting
	Window time.Duration

	// Burst allows a burst of requests beyond the rate (for token bucket)
	Burst int

	// Per-endpoint configurations
	EndpointConfigs map[string]*EndpointConfig

	// Per-tier configurations (for dynamic limits based on user tier)
	TierConfigs map[UserTier]*TierConfig

	// Whitelist contains keys that bypass rate limiting
	Whitelist []string

	// Blacklist contains keys that are always blocked
	Blacklist []string

	// CustomCostFunc allows custom cost calculation per request
	CustomCostFunc func(*Request) int

	// BypassFunc allows custom bypass logic
	BypassFunc func(*Request) (bypass bool, reason string)

	// EnableAnalytics enables detailed analytics collection
	EnableAnalytics bool

	// CleanupInterval specifies how often to clean up old entries
	CleanupInterval time.Duration

	// MaxKeys is the maximum number of keys to track (0 = unlimited)
	MaxKeys int

	// DefaultTier is the tier to use when user tier is not specified
	DefaultTier UserTier

	// IncludeHeaders specifies whether to include X-RateLimit-* headers
	IncludeHeaders bool
}

// EndpointConfig represents configuration for a specific endpoint
type EndpointConfig struct {
	Rate      int
	Window    time.Duration
	Burst     int
	Algorithm Algorithm
	Disabled  bool // If true, rate limiting is disabled for this endpoint
}

// TierConfig represents configuration for a specific user tier
type TierConfig struct {
	Rate      int
	Window    time.Duration
	Burst     int
	Algorithm Algorithm
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		Algorithm:       TokenBucket,
		Rate:            100,
		Window:          time.Minute,
		Burst:           10,
		EndpointConfigs: make(map[string]*EndpointConfig),
		TierConfigs:     make(map[UserTier]*TierConfig),
		Whitelist:       []string{},
		Blacklist:       []string{},
		EnableAnalytics: true,
		CleanupInterval: 10 * time.Minute,
		MaxKeys:         10000,
		DefaultTier:     TierFree,
		IncludeHeaders:  true,
	}
}

// GetEndpointConfig returns the configuration for a specific endpoint
func (c *Config) GetEndpointConfig(endpoint string) *EndpointConfig {
	if cfg, ok := c.EndpointConfigs[endpoint]; ok {
		return cfg
	}
	return nil
}

// GetTierConfig returns the configuration for a specific tier
func (c *Config) GetTierConfig(tier UserTier) *TierConfig {
	if cfg, ok := c.TierConfigs[tier]; ok {
		return cfg
	}
	return nil
}

// IsWhitelisted checks if a key is whitelisted
func (c *Config) IsWhitelisted(key string) bool {
	for _, wk := range c.Whitelist {
		if wk == key {
			return true
		}
	}
	return false
}

// IsBlacklisted checks if a key is blacklisted
func (c *Config) IsBlacklisted(key string) bool {
	for _, bk := range c.Blacklist {
		if bk == key {
			return true
		}
	}
	return false
}

// WithAlgorithm sets the algorithm
func (c *Config) WithAlgorithm(algo Algorithm) *Config {
	c.Algorithm = algo
	return c
}

// WithRate sets the rate and window
func (c *Config) WithRate(rate int, window time.Duration) *Config {
	c.Rate = rate
	c.Window = window
	return c
}

// WithBurst sets the burst allowance
func (c *Config) WithBurst(burst int) *Config {
	c.Burst = burst
	return c
}

// WithEndpoint adds an endpoint-specific configuration
func (c *Config) WithEndpoint(endpoint string, cfg *EndpointConfig) *Config {
	c.EndpointConfigs[endpoint] = cfg
	return c
}

// WithTier adds a tier-specific configuration
func (c *Config) WithTier(tier UserTier, cfg *TierConfig) *Config {
	c.TierConfigs[tier] = cfg
	return c
}

// WithWhitelist sets the whitelist
func (c *Config) WithWhitelist(keys ...string) *Config {
	c.Whitelist = keys
	return c
}

// WithBlacklist sets the blacklist
func (c *Config) WithBlacklist(keys ...string) *Config {
	c.Blacklist = keys
	return c
}

// WithAnalytics enables or disables analytics
func (c *Config) WithAnalytics(enabled bool) *Config {
	c.EnableAnalytics = enabled
	return c
}

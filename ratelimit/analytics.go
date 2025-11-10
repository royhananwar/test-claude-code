package ratelimit

import (
	"sync"
	"time"
)

// Analytics tracks detailed metrics for rate limiting
type Analytics struct {
	stats map[string]*Stats
	mu    sync.RWMutex
}

// NewAnalytics creates a new analytics instance
func NewAnalytics() *Analytics {
	return &Analytics{
		stats: make(map[string]*Stats),
	}
}

// RecordRequest records a request in analytics
func (a *Analytics) RecordRequest(key string, allowed bool, latency time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()

	stat, exists := a.stats[key]
	if !exists {
		stat = &Stats{
			Key:          key,
			FirstRequest: time.Now(),
		}
		a.stats[key] = stat
	}

	stat.mu.Lock()
	defer stat.mu.Unlock()

	stat.TotalRequests++
	stat.LastRequest = time.Now()

	if allowed {
		stat.AllowedReqs++
	} else {
		stat.BlockedReqs++
	}

	// Calculate average latency
	if stat.TotalRequests == 1 {
		stat.AverageLatency = latency
	} else {
		// Incremental average calculation
		stat.AverageLatency = time.Duration(
			(int64(stat.AverageLatency)*int64(stat.TotalRequests-1) + int64(latency)) / int64(stat.TotalRequests),
		)
	}
}

// GetStats returns statistics for a specific key
func (a *Analytics) GetStats(key string) *Stats {
	a.mu.RLock()
	defer a.mu.RUnlock()

	stat, exists := a.stats[key]
	if !exists {
		return nil
	}

	stat.mu.RLock()
	defer stat.mu.RUnlock()

	// Return a copy to avoid race conditions
	return &Stats{
		Key:            stat.Key,
		TotalRequests:  stat.TotalRequests,
		AllowedReqs:    stat.AllowedReqs,
		BlockedReqs:    stat.BlockedReqs,
		LastRequest:    stat.LastRequest,
		FirstRequest:   stat.FirstRequest,
		AverageLatency: stat.AverageLatency,
	}
}

// GetAllStats returns statistics for all keys
func (a *Analytics) GetAllStats() map[string]*Stats {
	a.mu.RLock()
	defer a.mu.RUnlock()

	result := make(map[string]*Stats, len(a.stats))
	for key, stat := range a.stats {
		stat.mu.RLock()
		result[key] = &Stats{
			Key:            stat.Key,
			TotalRequests:  stat.TotalRequests,
			AllowedReqs:    stat.AllowedReqs,
			BlockedReqs:    stat.BlockedReqs,
			LastRequest:    stat.LastRequest,
			FirstRequest:   stat.FirstRequest,
			AverageLatency: stat.AverageLatency,
		}
		stat.mu.RUnlock()
	}

	return result
}

// GetTopKeys returns the top N keys by total requests
func (a *Analytics) GetTopKeys(n int) []*Stats {
	allStats := a.GetAllStats()

	// Convert map to slice
	statsList := make([]*Stats, 0, len(allStats))
	for _, stat := range allStats {
		statsList = append(statsList, stat)
	}

	// Simple selection sort for top N (good enough for small N)
	for i := 0; i < n && i < len(statsList); i++ {
		maxIdx := i
		for j := i + 1; j < len(statsList); j++ {
			if statsList[j].TotalRequests > statsList[maxIdx].TotalRequests {
				maxIdx = j
			}
		}
		statsList[i], statsList[maxIdx] = statsList[maxIdx], statsList[i]
	}

	if n > len(statsList) {
		n = len(statsList)
	}

	return statsList[:n]
}

// Clear removes all statistics
func (a *Analytics) Clear() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stats = make(map[string]*Stats)
}

// ClearKey removes statistics for a specific key
func (a *Analytics) ClearKey(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.stats, key)
}

// GetSummary returns a summary of all analytics
func (a *Analytics) GetSummary() *AnalyticsSummary {
	a.mu.RLock()
	defer a.mu.RUnlock()

	summary := &AnalyticsSummary{
		TotalKeys: len(a.stats),
	}

	for _, stat := range a.stats {
		stat.mu.RLock()
		summary.TotalRequests += stat.TotalRequests
		summary.TotalAllowed += stat.AllowedReqs
		summary.TotalBlocked += stat.BlockedReqs
		stat.mu.RUnlock()
	}

	if summary.TotalRequests > 0 {
		summary.BlockRate = float64(summary.TotalBlocked) / float64(summary.TotalRequests) * 100
	}

	return summary
}

// AnalyticsSummary represents a summary of all analytics
type AnalyticsSummary struct {
	TotalKeys      int
	TotalRequests  int64
	TotalAllowed   int64
	TotalBlocked   int64
	BlockRate      float64 // Percentage of blocked requests
}

package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"

	"github.com/royhananwar/advanced-ratelimit/ratelimit"
)

// Server represents the dashboard HTTP server
type Server struct {
	limiter *ratelimit.Limiter
	mux     *http.ServeMux
}

// NewServer creates a new dashboard server
func NewServer(limiter *ratelimit.Limiter) *Server {
	s := &Server{
		limiter: limiter,
		mux:     http.NewServeMux(),
	}

	s.setupRoutes()
	return s
}

// setupRoutes configures all dashboard routes
func (s *Server) setupRoutes() {
	s.mux.HandleFunc("/", s.handleIndex)
	s.mux.HandleFunc("/api/summary", s.handleSummary)
	s.mux.HandleFunc("/api/stats", s.handleStats)
	s.mux.HandleFunc("/api/top", s.handleTop)
	s.mux.HandleFunc("/api/config", s.handleConfig)
	s.mux.HandleFunc("/api/clear", s.handleClear)
	s.mux.HandleFunc("/api/reset", s.handleReset)
}

// ServeHTTP implements http.Handler
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// handleIndex serves the dashboard HTML
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(dashboardHTML))
}

// handleSummary returns overall statistics
func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	summary := s.limiter.GetSummary()
	respondJSON(w, summary)
}

// handleStats returns statistics for all keys
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats := s.limiter.GetAllStats()

	// Convert to sorted slice for consistent ordering
	type statEntry struct {
		Key   string            `json:"key"`
		Stats *ratelimit.Stats `json:"stats"`
	}

	entries := make([]statEntry, 0, len(stats))
	for key, stat := range stats {
		entries = append(entries, statEntry{Key: key, Stats: stat})
	}

	// Sort by total requests (descending)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Stats.TotalRequests > entries[j].Stats.TotalRequests
	})

	respondJSON(w, entries)
}

// handleTop returns top N keys by request count
func (s *Server) handleTop(w http.ResponseWriter, r *http.Request) {
	topKeys := s.limiter.GetTopKeys(10)
	respondJSON(w, topKeys)
}

// handleConfig returns the current configuration
func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	config := s.limiter.GetConfig()

	// Create a simplified config response
	configResp := map[string]interface{}{
		"algorithm":        config.Algorithm,
		"rate":             config.Rate,
		"window":           config.Window.String(),
		"burst":            config.Burst,
		"enableAnalytics":  config.EnableAnalytics,
		"cleanupInterval":  config.CleanupInterval.String(),
		"maxKeys":          config.MaxKeys,
		"includeHeaders":   config.IncludeHeaders,
		"whitelistCount":   len(config.Whitelist),
		"blacklistCount":   len(config.Blacklist),
		"endpointCount":    len(config.EndpointConfigs),
		"tierCount":        len(config.TierConfigs),
	}

	respondJSON(w, configResp)
}

// handleClear clears all statistics
func (s *Server) handleClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.limiter.ClearStats()
	respondJSON(w, map[string]string{"status": "success", "message": "All statistics cleared"})
}

// handleReset resets rate limit for a specific key
func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "Missing key parameter", http.StatusBadRequest)
		return
	}

	err := s.limiter.Reset(key)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error resetting key: %v", err), http.StatusInternalServerError)
		return
	}

	respondJSON(w, map[string]string{"status": "success", "message": fmt.Sprintf("Rate limit reset for key: %s", key)})
}

// respondJSON writes a JSON response
func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// Start starts the dashboard server
func (s *Server) Start(addr string) error {
	fmt.Printf("Dashboard server starting on %s\n", addr)
	return http.ListenAndServe(addr, s)
}

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Rate Limiter Dashboard</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: #333;
            padding: 20px;
            min-height: 100vh;
        }

        .container {
            max-width: 1400px;
            margin: 0 auto;
        }

        h1 {
            color: white;
            text-align: center;
            margin-bottom: 30px;
            font-size: 2.5em;
            text-shadow: 2px 2px 4px rgba(0,0,0,0.2);
        }

        .cards {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 20px;
            margin-bottom: 30px;
        }

        .card {
            background: white;
            border-radius: 12px;
            padding: 25px;
            box-shadow: 0 4px 6px rgba(0,0,0,0.1);
            transition: transform 0.2s;
        }

        .card:hover {
            transform: translateY(-5px);
            box-shadow: 0 8px 12px rgba(0,0,0,0.15);
        }

        .card h2 {
            color: #667eea;
            font-size: 1.2em;
            margin-bottom: 10px;
        }

        .card .value {
            font-size: 2.5em;
            font-weight: bold;
            color: #333;
        }

        .card .label {
            color: #666;
            font-size: 0.9em;
            margin-top: 5px;
        }

        .section {
            background: white;
            border-radius: 12px;
            padding: 25px;
            margin-bottom: 20px;
            box-shadow: 0 4px 6px rgba(0,0,0,0.1);
        }

        .section h2 {
            color: #667eea;
            margin-bottom: 20px;
            font-size: 1.5em;
            border-bottom: 2px solid #667eea;
            padding-bottom: 10px;
        }

        table {
            width: 100%;
            border-collapse: collapse;
        }

        th, td {
            padding: 12px;
            text-align: left;
            border-bottom: 1px solid #eee;
        }

        th {
            background: #f8f9fa;
            color: #667eea;
            font-weight: 600;
        }

        tr:hover {
            background: #f8f9fa;
        }

        .progress-bar {
            width: 100%;
            height: 8px;
            background: #e0e0e0;
            border-radius: 4px;
            overflow: hidden;
            margin-top: 5px;
        }

        .progress-fill {
            height: 100%;
            background: linear-gradient(90deg, #667eea 0%, #764ba2 100%);
            transition: width 0.3s;
        }

        .btn {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            padding: 10px 20px;
            border-radius: 6px;
            cursor: pointer;
            font-size: 1em;
            transition: opacity 0.2s;
        }

        .btn:hover {
            opacity: 0.9;
        }

        .btn-danger {
            background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
        }

        .actions {
            display: flex;
            gap: 10px;
            margin-bottom: 20px;
        }

        .status {
            display: inline-block;
            padding: 4px 12px;
            border-radius: 12px;
            font-size: 0.85em;
            font-weight: 600;
        }

        .status-allowed {
            background: #d4edda;
            color: #155724;
        }

        .status-blocked {
            background: #f8d7da;
            color: #721c24;
        }

        .loading {
            text-align: center;
            padding: 40px;
            color: #666;
        }

        .config-item {
            display: flex;
            justify-content: space-between;
            padding: 10px 0;
            border-bottom: 1px solid #eee;
        }

        .config-item:last-child {
            border-bottom: none;
        }

        .config-label {
            font-weight: 600;
            color: #667eea;
        }

        .config-value {
            color: #333;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚦 Rate Limiter Dashboard</h1>

        <div class="cards" id="summaryCards">
            <div class="card">
                <h2>Total Keys</h2>
                <div class="value" id="totalKeys">-</div>
                <div class="label">Tracked identifiers</div>
            </div>
            <div class="card">
                <h2>Total Requests</h2>
                <div class="value" id="totalRequests">-</div>
                <div class="label">All time</div>
            </div>
            <div class="card">
                <h2>Allowed</h2>
                <div class="value" id="totalAllowed" style="color: #28a745;">-</div>
                <div class="label">Successful requests</div>
            </div>
            <div class="card">
                <h2>Blocked</h2>
                <div class="value" id="totalBlocked" style="color: #dc3545;">-</div>
                <div class="label">Rate limited</div>
            </div>
            <div class="card">
                <h2>Block Rate</h2>
                <div class="value" id="blockRate">-</div>
                <div class="label">Percentage</div>
            </div>
        </div>

        <div class="section">
            <h2>Configuration</h2>
            <div id="config">
                <div class="loading">Loading configuration...</div>
            </div>
        </div>

        <div class="section">
            <h2>Top Keys</h2>
            <div class="actions">
                <button class="btn" onclick="refresh()">🔄 Refresh</button>
                <button class="btn btn-danger" onclick="clearStats()">🗑️ Clear All Stats</button>
            </div>
            <div id="topKeys">
                <div class="loading">Loading statistics...</div>
            </div>
        </div>

        <div class="section">
            <h2>All Statistics</h2>
            <div id="allStats">
                <div class="loading">Loading statistics...</div>
            </div>
        </div>
    </div>

    <script>
        let refreshInterval;

        async function fetchData(url) {
            const response = await fetch(url);
            return response.json();
        }

        async function updateSummary() {
            try {
                const summary = await fetchData('/api/summary');
                document.getElementById('totalKeys').textContent = summary.TotalKeys || 0;
                document.getElementById('totalRequests').textContent = (summary.TotalRequests || 0).toLocaleString();
                document.getElementById('totalAllowed').textContent = (summary.TotalAllowed || 0).toLocaleString();
                document.getElementById('totalBlocked').textContent = (summary.TotalBlocked || 0).toLocaleString();
                document.getElementById('blockRate').textContent = (summary.BlockRate || 0).toFixed(2) + '%';
            } catch (error) {
                console.error('Error fetching summary:', error);
            }
        }

        async function updateConfig() {
            try {
                const config = await fetchData('/api/config');
                const configDiv = document.getElementById('config');

                let html = '';
                html += '<div class="config-item"><span class="config-label">Algorithm:</span><span class="config-value">' + config.algorithm + '</span></div>';
                html += '<div class="config-item"><span class="config-label">Rate:</span><span class="config-value">' + config.rate + ' requests</span></div>';
                html += '<div class="config-item"><span class="config-label">Window:</span><span class="config-value">' + config.window + '</span></div>';
                html += '<div class="config-item"><span class="config-label">Burst:</span><span class="config-value">' + config.burst + ' requests</span></div>';
                html += '<div class="config-item"><span class="config-label">Analytics:</span><span class="config-value">' + (config.enableAnalytics ? 'Enabled' : 'Disabled') + '</span></div>';
                html += '<div class="config-item"><span class="config-label">Endpoints:</span><span class="config-value">' + config.endpointCount + ' configured</span></div>';
                html += '<div class="config-item"><span class="config-label">Tiers:</span><span class="config-value">' + config.tierCount + ' configured</span></div>';
                html += '<div class="config-item"><span class="config-label">Whitelist:</span><span class="config-value">' + config.whitelistCount + ' entries</span></div>';
                html += '<div class="config-item"><span class="config-label">Blacklist:</span><span class="config-value">' + config.blacklistCount + ' entries</span></div>';

                configDiv.innerHTML = html;
            } catch (error) {
                console.error('Error fetching config:', error);
            }
        }

        async function updateTopKeys() {
            try {
                const topKeys = await fetchData('/api/top');
                const topKeysDiv = document.getElementById('topKeys');

                if (topKeys.length === 0) {
                    topKeysDiv.innerHTML = '<p style="text-align: center; color: #666;">No data available yet</p>';
                    return;
                }

                let html = '<table><thead><tr><th>Key</th><th>Total Requests</th><th>Allowed</th><th>Blocked</th><th>Block Rate</th></tr></thead><tbody>';

                topKeys.forEach(stat => {
                    const blockRate = stat.TotalRequests > 0 ? (stat.BlockedReqs / stat.TotalRequests * 100).toFixed(2) : 0;
                    html += '<tr>';
                    html += '<td><strong>' + stat.Key + '</strong></td>';
                    html += '<td>' + stat.TotalRequests.toLocaleString() + '</td>';
                    html += '<td><span class="status status-allowed">' + stat.AllowedReqs.toLocaleString() + '</span></td>';
                    html += '<td><span class="status status-blocked">' + stat.BlockedReqs.toLocaleString() + '</span></td>';
                    html += '<td>' + blockRate + '%<div class="progress-bar"><div class="progress-fill" style="width: ' + blockRate + '%"></div></div></td>';
                    html += '</tr>';
                });

                html += '</tbody></table>';
                topKeysDiv.innerHTML = html;
            } catch (error) {
                console.error('Error fetching top keys:', error);
            }
        }

        async function updateAllStats() {
            try {
                const stats = await fetchData('/api/stats');
                const allStatsDiv = document.getElementById('allStats');

                if (stats.length === 0) {
                    allStatsDiv.innerHTML = '<p style="text-align: center; color: #666;">No data available yet</p>';
                    return;
                }

                let html = '<table><thead><tr><th>Key</th><th>Total</th><th>Allowed</th><th>Blocked</th><th>Last Request</th></tr></thead><tbody>';

                stats.forEach(entry => {
                    const stat = entry.stats;
                    const lastRequest = new Date(stat.LastRequest).toLocaleString();
                    html += '<tr>';
                    html += '<td><strong>' + entry.key + '</strong></td>';
                    html += '<td>' + stat.TotalRequests.toLocaleString() + '</td>';
                    html += '<td><span class="status status-allowed">' + stat.AllowedReqs.toLocaleString() + '</span></td>';
                    html += '<td><span class="status status-blocked">' + stat.BlockedReqs.toLocaleString() + '</span></td>';
                    html += '<td>' + lastRequest + '</td>';
                    html += '</tr>';
                });

                html += '</tbody></table>';
                allStatsDiv.innerHTML = html;
            } catch (error) {
                console.error('Error fetching all stats:', error);
            }
        }

        async function clearStats() {
            if (!confirm('Are you sure you want to clear all statistics?')) {
                return;
            }

            try {
                await fetch('/api/clear', { method: 'POST' });
                refresh();
            } catch (error) {
                console.error('Error clearing stats:', error);
                alert('Failed to clear statistics');
            }
        }

        async function refresh() {
            await Promise.all([
                updateSummary(),
                updateConfig(),
                updateTopKeys(),
                updateAllStats()
            ]);
        }

        // Initial load
        refresh();

        // Auto-refresh every 5 seconds
        refreshInterval = setInterval(refresh, 5000);
    </script>
</body>
</html>`

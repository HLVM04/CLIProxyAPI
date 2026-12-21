package auth

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// QuotaUsageEndpointProvider reports which provider's usage endpoint rawURL
// targets, so a management usage probe can double as a quota observation.
// It returns an empty string for any other URL.
func QuotaUsageEndpointProvider(rawURL string) string {
	parsed, errParse := url.Parse(strings.TrimSpace(rawURL))
	if errParse != nil {
		return ""
	}
	host := strings.ToLower(parsed.Hostname())
	path := strings.TrimRight(parsed.EscapedPath(), "/")
	switch {
	case host == "api.anthropic.com" && path == "/api/oauth/usage":
		return "claude"
	case host == "chatgpt.com" && path == "/backend-api/wham/usage":
		return "codex"
	default:
		return ""
	}
}

// QuotaHeadersFromUsagePayload converts a provider usage-endpoint response body
// into the response-header form understood by passive quota observation.
// It returns nil when the payload carries no recognizable window.
func QuotaHeadersFromUsagePayload(provider string, payload []byte) http.Header {
	var root map[string]any
	if len(payload) == 0 || json.Unmarshal(payload, &root) != nil || root == nil {
		return nil
	}
	var headers http.Header
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "claude":
		headers = claudeUsageHeaders(root)
	case "codex":
		headers = codexUsageHeaders(root)
	}
	if len(headers) == 0 {
		return nil
	}
	return headers
}

// usageObject returns the JSON object stored under key, or nil.
func usageObject(parent map[string]any, key string) map[string]any {
	obj, _ := parent[key].(map[string]any)
	return obj
}

// usageNumber returns the JSON number stored under key.
func usageNumber(parent map[string]any, key string) (float64, bool) {
	value, ok := parent[key].(float64)
	return value, ok
}

func claudeUsageHeaders(root map[string]any) http.Header {
	headers := make(http.Header)
	for _, spec := range []struct{ key, id string }{
		{"five_hour", QuotaWindowClaudeSession},
		{"seven_day", QuotaWindowClaudeWeekly},
	} {
		window := usageObject(root, spec.key)
		if window == nil {
			continue
		}
		prefix := "Anthropic-Ratelimit-Unified-" + spec.id + "-"
		// The usage endpoint reports utilization in percent; the response
		// headers use a 0..1 fraction.
		if utilization, ok := usageNumber(window, "utilization"); ok {
			headers.Set(prefix+"Utilization", strconv.FormatFloat(clampPercent(utilization)/100, 'f', -1, 64))
		}
		if reset, ok := parseUsageResetTime(window["resets_at"]); ok {
			headers.Set(prefix+"Reset", strconv.FormatInt(reset.Unix(), 10))
		}
	}
	return headers
}

func codexUsageHeaders(root map[string]any) http.Header {
	rateLimit := usageObject(root, "rate_limit")
	if rateLimit == nil {
		return nil
	}
	headers := make(http.Header)
	for _, spec := range []struct{ key, prefix string }{
		{"primary_window", "X-Codex-Primary-"},
		{"secondary_window", "X-Codex-Secondary-"},
	} {
		window := usageObject(rateLimit, spec.key)
		if window == nil {
			continue
		}
		used, ok := usageNumber(window, "used_percent")
		if !ok {
			continue
		}
		headers.Set(spec.prefix+"Used-Percent", strconv.FormatFloat(clampPercent(used), 'f', -1, 64))
		if seconds, ok := usageNumber(window, "limit_window_seconds"); ok && int64(seconds) > 0 {
			headers.Set(spec.prefix+"Window-Minutes", strconv.FormatInt(int64(seconds)/60, 10))
		}
		if resetAt, ok := usageNumber(window, "reset_at"); ok && int64(resetAt) > 0 {
			headers.Set(spec.prefix+"Reset-At", strconv.FormatInt(int64(resetAt), 10))
		}
		if resetAfter, ok := usageNumber(window, "reset_after_seconds"); ok && resetAfter >= 0 {
			headers.Set(spec.prefix+"Reset-After-Seconds", strconv.FormatInt(int64(resetAfter), 10))
		}
	}
	if len(headers) == 0 {
		return nil
	}
	if allowed, ok := rateLimit["allowed"].(bool); ok {
		headers.Set("X-Codex-Allowed", strconv.FormatBool(allowed))
	}
	if reached, ok := rateLimit["limit_reached"].(bool); ok {
		headers.Set("X-Codex-Limit-Reached", strconv.FormatBool(reached))
	}
	planType, _ := root["plan_type"].(string)
	if plan := strings.TrimSpace(planType); plan != "" && validQuotaSignalValue(plan) {
		headers.Set("X-Codex-Plan-Type", plan)
	}
	return headers
}

func parseUsageResetTime(value any) (time.Time, bool) {
	switch typed := value.(type) {
	case string:
		raw := strings.TrimSpace(typed)
		if raw == "" {
			return time.Time{}, false
		}
		if parsed, errParse := time.Parse(time.RFC3339Nano, raw); errParse == nil {
			return parsed, true
		}
		if seconds, errParse := strconv.ParseInt(raw, 10, 64); errParse == nil && seconds > 0 {
			return time.Unix(seconds, 0), true
		}
	case float64:
		if seconds := int64(typed); seconds > 0 {
			return time.Unix(seconds, 0), true
		}
	}
	return time.Time{}, false
}

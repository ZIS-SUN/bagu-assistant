package llm

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

var defaultProviderHosts = map[string][]string{
	"openai":   {"api.openai.com"},
	"deepseek": {"api.deepseek.com"},
	"qwen":     {"dashscope.aliyuncs.com"},
}

// ValidateBaseURL validates outbound LLM endpoint to reduce SSRF risk.
func ValidateBaseURL(provider, rawBaseURL string) error {
	baseURL := strings.TrimSpace(rawBaseURL)
	p := strings.TrimSpace(strings.ToLower(provider))

	if baseURL == "" {
		return nil
	}
	if p == "minimax" {
		return fmt.Errorf("provider minimax does not support base_url")
	}

	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("invalid base_url")
	}
	if strings.ToLower(u.Scheme) != "https" {
		return fmt.Errorf("base_url must use https")
	}

	host := strings.ToLower(u.Hostname())
	if host == "" {
		return fmt.Errorf("invalid base_url host")
	}
	if isLocalOrPrivateHost(host) {
		return fmt.Errorf("base_url host is not allowed")
	}

	// "custom" provider allows any non-local HTTPS host
	if p == "custom" {
		return nil
	}

	allowedHosts := make(map[string]struct{})
	for _, h := range defaultProviderHosts[p] {
		allowedHosts[h] = struct{}{}
	}
	for _, h := range parseAllowlistHosts(os.Getenv("LLM_BASE_URL_ALLOWLIST")) {
		allowedHosts[h] = struct{}{}
	}

	if len(allowedHosts) == 0 {
		return fmt.Errorf("base_url is not allowed for provider %s", provider)
	}
	if _, ok := allowedHosts[host]; !ok {
		return fmt.Errorf("base_url host is not in allowlist")
	}
	return nil
}

func parseAllowlistHosts(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	hosts := make([]string, 0, len(parts))
	for _, p := range parts {
		h := strings.ToLower(strings.TrimSpace(p))
		h = strings.TrimPrefix(h, "https://")
		h = strings.TrimPrefix(h, "http://")
		h = strings.TrimSuffix(h, "/")
		if h == "" {
			continue
		}
		if u, err := url.Parse("https://" + h); err == nil && u.Hostname() != "" {
			hosts = append(hosts, strings.ToLower(u.Hostname()))
		}
	}
	return hosts
}

func isLocalOrPrivateHost(host string) bool {
	if host == "localhost" || strings.HasSuffix(host, ".local") {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsPrivate() ||
		ip.IsLoopback() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() ||
		ip.IsMulticast()
}

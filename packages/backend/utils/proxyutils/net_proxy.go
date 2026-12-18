package proxyutils

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type ProxyConfigProvider interface {
	NetworkProxyConfig() (string, string)
}

const (
	ProxyModeSystem = "system"
	ProxyModeManual = "manual"
	ProxyModeDirect = "direct"
)

type ProxySelection struct {
	HTTPProxy  *url.URL
	HTTPSProxy *url.URL
	AllProxy   *url.URL
	Source     string
	Bypass     []string
}

func (s *ProxySelection) HasProxy() bool {
	return s != nil && (s.HTTPProxy != nil || s.HTTPSProxy != nil || s.AllProxy != nil)
}

func (s *ProxySelection) Proxy(req *http.Request) (*url.URL, error) {
	if s == nil || req == nil || req.URL == nil {
		return nil, nil
	}
	if shouldBypassProxy(req.URL.Hostname(), s.Bypass) {
		return nil, nil
	}

	switch strings.ToLower(req.URL.Scheme) {
	case "http":
		if s.HTTPProxy != nil {
			return s.HTTPProxy, nil
		}
	case "https":
		if s.HTTPSProxy != nil {
			return s.HTTPSProxy, nil
		}
	}

	if s.AllProxy != nil {
		return s.AllProxy, nil
	}
	if s.HTTPSProxy != nil {
		return s.HTTPSProxy, nil
	}
	return s.HTTPProxy, nil
}

func (s *ProxySelection) AllowedDialTargets() map[string]struct{} {
	targets := make(map[string]struct{})
	for _, proxyURL := range []*url.URL{s.HTTPProxy, s.HTTPSProxy, s.AllProxy} {
		target := proxyDialTarget(proxyURL)
		if target == "" {
			continue
		}
		targets[target] = struct{}{}
	}
	return targets
}

func (s *ProxySelection) Description() string {
	if !s.HasProxy() {
		return ProxyModeDirect
	}

	parts := make([]string, 0, 3)
	if s.HTTPProxy != nil {
		parts = append(parts, "http="+s.HTTPProxy.Redacted())
	}
	if s.HTTPSProxy != nil {
		parts = append(parts, "https="+s.HTTPSProxy.Redacted())
	}
	if s.AllProxy != nil {
		parts = append(parts, "all="+s.AllProxy.Redacted())
	}
	if s.Source == "" {
		return strings.Join(parts, ", ")
	}
	return fmt.Sprintf("%s (%s)", s.Source, strings.Join(parts, ", "))
}

func ResolveProxy(mode string, manualURL string) (*ProxySelection, string, error) {
	switch normalizeProxyMode(mode) {
	case ProxyModeDirect:
		return nil, ProxyModeDirect, nil
	case ProxyModeManual:
		proxyURL, err := parseProxyURL(manualURL, "http")
		if err != nil {
			return nil, "", err
		}
		if proxyURL == nil {
			return nil, ProxyModeManual + " (empty)", nil
		}
		selection := &ProxySelection{
			HTTPProxy:  proxyURL,
			HTTPSProxy: proxyURL,
			AllProxy:   proxyURL,
			Source:     "manual",
		}
		return selection, selection.Description(), nil
	default:
		systemSelection, systemNote, err := loadSystemProxySelection()
		if err != nil {
			return nil, "", err
		}
		if systemSelection != nil && systemSelection.HasProxy() {
			return systemSelection, systemSelection.Description(), nil
		}

		envSelection, err := loadEnvironmentProxySelection()
		if err != nil {
			return nil, "", err
		}
		if envSelection.HasProxy() {
			return envSelection, envSelection.Description(), nil
		}
		if systemNote != "" {
			return nil, ProxyModeSystem + " (" + systemNote + ", no static proxy)", nil
		}
		return nil, ProxyModeSystem + " (no proxy)", nil
	}
}

// Keep one pool per mode. Replacing the manual entry bounds the number of
// cached transports even when users frequently change proxy addresses.
var transportPools = map[string]*transportPool{
	ProxyModeDirect: {},
	ProxyModeSystem: {},
	ProxyModeManual: {},
}

type transportPool struct {
	mu              sync.Mutex
	manualURL       string
	base, transport *http.Transport
	resolver        *Resolver
}

// NewHTTPClient returns an independent client with a shared transport.
// Callers must not modify the transport after construction.
func NewHTTPClient(timeout time.Duration, mode string, manualURL string) (*http.Client, string, error) {
	mode = normalizeProxyMode(mode)
	if mode != ProxyModeManual {
		manualURL = ""
	} else {
		manualURL = normalizeProxyURL(manualURL, "http")
	}
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, "", fmt.Errorf("default http transport is %T, not *http.Transport", http.DefaultTransport)
	}

	pool := transportPools[mode]
	pool.mu.Lock()
	defer pool.mu.Unlock()
	if pool.transport == nil || pool.base != base || pool.manualURL != manualURL {
		resolver, _, err := NewResolver(mode, manualURL)
		if err != nil {
			return nil, "", err
		}
		// Only the downloader needs a history of allowed dial targets.
		resolver.knownTargets = nil
		if pool.transport != nil {
			pool.transport.CloseIdleConnections()
		}
		pool.transport = base.Clone()
		pool.transport.Proxy = resolver.Proxy
		pool.base, pool.manualURL, pool.resolver = base, manualURL, resolver
	}
	_, desc := pool.resolver.snapshot()
	return &http.Client{Timeout: timeout, Transport: pool.transport}, desc, nil
}

func NewHTTPClientFromConfig(timeout time.Duration, config ProxyConfigProvider) (*http.Client, string, error) {
	mode := ProxyModeSystem
	manualURL := ""
	if config != nil {
		mode, manualURL = config.NetworkProxyConfig()
	}
	return NewHTTPClient(timeout, mode, manualURL)
}

func NewSystemHTTPClient(timeout time.Duration) (*http.Client, string, error) {
	return NewHTTPClient(timeout, ProxyModeSystem, "")
}

func normalizeProxyMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", ProxyModeSystem:
		return ProxyModeSystem
	case ProxyModeManual:
		return ProxyModeManual
	case ProxyModeDirect:
		return ProxyModeDirect
	default:
		return ProxyModeSystem
	}
}

func normalizeProxyURL(raw, defaultScheme string) string {
	value := strings.TrimSpace(raw)
	if value != "" && !strings.Contains(value, "://") {
		value = defaultScheme + "://" + value
	}

	return value
}

func parseProxyURL(raw string, defaultScheme string) (*url.URL, error) {
	value := normalizeProxyURL(raw, defaultScheme)
	if value == "" {
		return nil, nil
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return nil, fmt.Errorf("parse proxy url: %w", err)
	}
	if parsed.Host == "" {
		return nil, fmt.Errorf("proxy host is required")
	}

	switch strings.ToLower(parsed.Scheme) {
	case "http", "https", "socks5", "socks5h":
		return parsed, nil
	default:
		return nil, fmt.Errorf("unsupported proxy scheme: %s", parsed.Scheme)
	}
}

func proxyDialTarget(proxyURL *url.URL) string {
	if proxyURL == nil {
		return ""
	}

	host := proxyURL.Hostname()
	if host == "" {
		return ""
	}

	port := proxyURL.Port()
	if port == "" {
		switch strings.ToLower(proxyURL.Scheme) {
		case "https":
			port = "443"
		case "socks5", "socks5h":
			port = "1080"
		default:
			port = "80"
		}
	}

	return net.JoinHostPort(host, port)
}

func parseWindowsProxyServer(raw string) (*ProxySelection, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return &ProxySelection{Source: "system"}, nil
	}
	if !strings.Contains(value, "=") {
		proxyURL, err := parseProxyURL(value, "http")
		if err != nil {
			return nil, err
		}
		return &ProxySelection{
			HTTPProxy:  proxyURL,
			HTTPSProxy: proxyURL,
			Source:     "system",
		}, nil
	}

	selection := &ProxySelection{Source: "system"}
	for _, entry := range strings.Split(value, ";") {
		if err := applyWindowsProxyEntry(selection, entry); err != nil {
			return nil, err
		}
	}
	return selection, nil
}

func applyWindowsProxyEntry(selection *ProxySelection, entry string) error {
	name, value, ok := strings.Cut(strings.TrimSpace(entry), "=")
	if !ok || value == "" {
		return nil
	}

	key := strings.ToLower(strings.TrimSpace(name))
	defaultScheme := "http"
	if key == "socks" || key == "socks5" {
		defaultScheme = "socks5"
	}

	proxyURL, err := parseProxyURL(value, defaultScheme)
	if err != nil {
		return err
	}

	switch key {
	case "http":
		selection.HTTPProxy = proxyURL
	case "https":
		selection.HTTPSProxy = proxyURL
	case "socks", "socks5":
		selection.AllProxy = proxyURL
	default:
		selection.AllProxy = proxyURL
	}
	return nil
}

func loadEnvironmentProxySelection() (*ProxySelection, error) {
	httpProxy, err := proxyFromEnvironment("http://example.invalid")
	if err != nil {
		return nil, err
	}
	httpsProxy, err := proxyFromEnvironment("https://example.invalid")
	if err != nil {
		return nil, err
	}

	return &ProxySelection{
		HTTPProxy:  httpProxy,
		HTTPSProxy: httpsProxy,
		Source:     "environment",
	}, nil
}

func proxyFromEnvironment(rawURL string) (*url.URL, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build proxy probe request: %w", err)
	}
	proxyURL, err := http.ProxyFromEnvironment(req)
	if err != nil {
		return nil, fmt.Errorf("resolve proxy from environment: %w", err)
	}
	return proxyURL, nil
}

func shouldBypassProxy(host string, rules []string) bool {
	host = normalizeBypassHost(host)
	if host == "" || len(rules) == 0 {
		return false
	}

	ip := net.ParseIP(host)
	for _, rawRule := range rules {
		rule := strings.ToLower(strings.TrimSpace(rawRule))
		if rule == "" {
			continue
		}
		if rule == "<local>" {
			if !strings.Contains(host, ".") {
				return true
			}
			continue
		}
		if _, cidr, err := net.ParseCIDR(rule); err == nil && ip != nil {
			if cidr.Contains(ip) {
				return true
			}
			continue
		}
		if ip != nil && net.ParseIP(rule) != nil {
			if ip.Equal(net.ParseIP(rule)) {
				return true
			}
			continue
		}

		rule = strings.TrimSuffix(rule, ".")
		if strings.HasPrefix(rule, "*.") {
			suffix := strings.TrimPrefix(rule, "*")
			if strings.HasSuffix(host, suffix) {
				return true
			}
			continue
		}
		if strings.HasPrefix(rule, ".") {
			if strings.HasSuffix(host, rule) {
				return true
			}
			continue
		}
		if host == rule || strings.HasSuffix(host, "."+rule) {
			return true
		}
	}
	return false
}

func normalizeBypassHost(host string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}
	if strings.Contains(host, ":") {
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
	}
	host = strings.Trim(host, "[]")
	host = strings.TrimSuffix(host, ".")
	return strings.ToLower(host)
}

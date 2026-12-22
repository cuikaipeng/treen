package github

import (
	"net/http"
	"net/url"
	"strings"
)

var liveTransport = func() *http.Transport {
	if base, ok := http.DefaultTransport.(*http.Transport); ok && base != nil {
		tr := base.Clone()
		tr.Proxy = liveProxyForRequest
		return tr
	}
	return &http.Transport{Proxy: liveProxyForRequest}
}()

func liveProxyForRequest(req *http.Request) (*url.URL, error) {
	if req == nil || req.URL == nil {
		return nil, nil
	}
	host := req.URL.Hostname()
	if isLoopbackHost(host) {
		return nil, nil
	}

	noProxy := firstNonEmpty(platformLiveEnv("NO_PROXY"), platformLiveEnv("no_proxy"))
	if matchesProxyBypass(host, noProxy) {
		return nil, nil
	}

	scheme := strings.ToLower(req.URL.Scheme)
	var raw string
	if scheme == "https" {
		raw = firstNonEmpty(
			platformLiveEnv("HTTPS_PROXY"),
			platformLiveEnv("https_proxy"),
			platformLiveEnv("ALL_PROXY"),
			platformLiveEnv("all_proxy"),
		)
	} else {
		raw = firstNonEmpty(
			platformLiveEnv("HTTP_PROXY"),
			platformLiveEnv("http_proxy"),
			platformLiveEnv("ALL_PROXY"),
			platformLiveEnv("all_proxy"),
		)
	}
	if raw == "" {
		raw = platformSystemProxy(req.URL)
	}
	if raw == "" {
		return nil, nil
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, nil
	}
	return u, nil
}

func parseWindowsProxyServer(raw, scheme string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "=") {
		if strings.Contains(raw, "://") {
			return raw
		}
		return "http://" + raw
	}
	byScheme := make(map[string]string)
	for _, entry := range strings.Split(raw, ";") {
		entry = strings.TrimSpace(entry)
		k, v, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		if k != "" && v != "" {
			byScheme[k] = v
		}
	}
	scheme = strings.ToLower(scheme)
	for _, k := range []string{scheme, "https", "http", "socks"} {
		if v := byScheme[k]; v != "" {
			if strings.Contains(v, "://") {
				return v
			}
			if k == "socks" {
				return "socks5://" + v
			}
			return "http://" + v
		}
	}
	return ""
}

func matchesProxyBypass(host, rules string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	rules = strings.TrimSpace(rules)
	if host == "" || rules == "" {
		return false
	}
	for _, part := range strings.FieldsFunc(rules, func(r rune) bool { return r == ',' || r == ';' }) {
		p := strings.ToLower(strings.TrimSpace(part))
		if p == "" {
			continue
		}
		if p == "*" {
			return true
		}
		if p == "<local>" {
			if !strings.Contains(host, ".") {
				return true
			}
			continue
		}
		if idx := strings.LastIndex(p, ":"); idx > 0 && !strings.Contains(p, "]") {
			p = p[:idx]
		}
		if p == host {
			return true
		}
		if strings.HasPrefix(p, "*.") {
			suffix := p[1:]
			if strings.HasSuffix(host, suffix) || host == p[2:] {
				return true
			}
		} else if strings.HasPrefix(p, ".") {
			if strings.HasSuffix(host, p) || host == p[1:] {
				return true
			}
		} else if strings.HasSuffix(host, "."+p) {
			return true
		}
	}
	return false
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

package platform

import (
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type rateEntry struct {
	count int
	until time.Time
}

func secureHandler(next http.Handler, demo bool) http.Handler {
	var mu sync.Mutex
	entries := map[string]rateEntry{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		if r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" {
			if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				fail(w, 403, "Cross-site request rejected")
				return
			}
			if origin := r.Header.Get("Origin"); origin != "" {
				u, e := url.Parse(origin)
				allowed := false
				if e == nil {
					allowed = origin == strings.TrimRight(publicURL(), "/") || u.Host == r.Host
					if demo && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1") {
						allowed = true
					}
				}
				if !allowed {
					fail(w, 403, "Origin rejected")
					return
				}
			}
		}
		if r.Method == "POST" && (r.URL.Path == "/api/v1/login" || r.URL.Path == "/api/v1/register" || r.URL.Path == "/api/v1/customer-register" || r.URL.Path == "/api/v1/reservations" || r.URL.Path == "/api/v1/waitlist") {
			host, _, e := net.SplitHostPort(r.RemoteAddr)
			if e != nil {
				host = r.RemoteAddr
			}
			key := host + "|" + r.URL.Path
			now := time.Now()
			mu.Lock()
			if len(entries) > 10000 {
				for k, v := range entries {
					if now.After(v.until) {
						delete(entries, k)
					}
				}
			}
			entry := entries[key]
			if now.After(entry.until) {
				entry = rateEntry{until: now.Add(time.Minute)}
			}
			entry.count++
			if len(entries) < 10000 || entries[key].count > 0 {
				entries[key] = entry
			}
			mu.Unlock()
			limit := 60
			if r.URL.Path == "/api/v1/reservations" {
				limit = 600
			}
			if entry.count > limit {
				w.Header().Set("Retry-After", "60")
				fail(w, 429, "Too many requests")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

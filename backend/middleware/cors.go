package middleware

import (
	"net/http"
	"net/url"
	"strings"

	"portfolio/utils"
)

type corsMiddleware struct {
	allowedOrigins string
	next           http.Handler
}

func CORS(allowedOrigins string, next http.Handler) http.Handler {
	m := &corsMiddleware{allowedOrigins: allowedOrigins, next: next}
	return m
}

func (m *corsMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	w.Header().Add("Vary", "Origin")

	if origin != "" {
		allowed := false
		originURL, err := url.Parse(origin)
		if err == nil && (originURL.Scheme == "http" || originURL.Scheme == "https") && originURL.Host == r.Host {
			allowed = true
		}
		for _, value := range strings.Split(m.allowedOrigins, ",") {
			if origin == strings.TrimSpace(value) {
				allowed = true
				break
			}
		}
		if !allowed {
			utils.Error(w, http.StatusForbidden, "Origin not allowed")
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	}

	if r.Method == http.MethodOptions && origin != "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	m.next.ServeHTTP(w, r)
}

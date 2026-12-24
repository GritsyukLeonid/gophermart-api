package middleware

import (
	"compress/gzip"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Requests limits decompressed bodies to one MiB and logs request timing.
func Requests(m http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Encoding") == "gzip" {
			z, err := gzip.NewReader(r.Body)
			if err != nil {
				w.WriteHeader(400)
				return
			}
			defer z.Close()
			r.Body = z
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		start := time.Now()
		m.ServeHTTP(w, r)
		slog.Info("request", "method", r.Method, "route", r.Pattern, "duration", time.Since(start))
	})
}

// WriteJSON negotiates gzip for a non-empty JSON response.
func WriteJSON(w http.ResponseWriter, r *http.Request, data []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Vary", "Accept-Encoding")
	for _, encoding := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		if strings.TrimSpace(encoding) == "gzip" {
			w.Header().Set("Content-Encoding", "gzip")
			z := gzip.NewWriter(w)
			z.Write(data)
			z.Close()
			return
		}
	}
	w.Write(data)
}

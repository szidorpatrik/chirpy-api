package api

import "net/http"

func (cfg *ApiConfig) MiddlewareMetricsInt(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Cache-Control", "no-cache")
		cfg.FileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

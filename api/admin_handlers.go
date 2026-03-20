package api

import (
	"fmt"
	"net/http"
)

func (cfg *ApiConfig) MetricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(200)
	w.Write([]byte(fmt.Sprintf(`
<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>
`, cfg.FileServerHits.Load())))
}

func (cfg *ApiConfig) ResetMetricsHandler(w http.ResponseWriter, r *http.Request) {
	if cfg.Platform != "dev" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	
	cfg.FileServerHits.Swap(0)
	cfg.DbQueries.ResetUsers(r.Context())
	w.WriteHeader(http.StatusOK)
}

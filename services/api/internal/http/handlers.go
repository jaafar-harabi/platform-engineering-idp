package http

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jaafar-harabi/platform-engineering-idp/services/api/internal/version"
)

type healthResponse struct {
	Status  string `json:"status"`
	TimeUTC string `json:"timeUtc"`
	Version string `json:"version"`
}

func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		resp := healthResponse{
			Status:  "ok",
			TimeUTC: time.Now().UTC().Format(time.RFC3339),
			Version: version.Value(),
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})
}

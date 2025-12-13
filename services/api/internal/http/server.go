package http

import (
	"net/http"
	"time"
)

func NewServer(addr string) *http.Server {
	mux := http.NewServeMux()
	registerRoutes(mux)

	return &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

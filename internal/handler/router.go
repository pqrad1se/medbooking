package handler

import "net/http"

func NewRouter(health *HealthHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", health.Get)
	return mux
}

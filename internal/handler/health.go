package handler

import (
	"net/http"
	"time"

	"github.com/pqrad1se/medbooking/internal/service"
)

type HealthHandler struct {
	svc *service.HealthService
}

func NewHealthHandler(svc *service.HealthService) *HealthHandler {
	return &HealthHandler{svc: svc}
}

type healthResponse struct {
	Status      string `json:"status"`
	AppName     string `json:"app_name"`
	Version     string `json:"version"`
	Environment string `json:"environment"`
	Uptime      string `json:"uptime"`
}

func (h *HealthHandler) Get(w http.ResponseWriter, r *http.Request) {
	info := h.svc.Check(r.Context())
	writeJSON(w, http.StatusOK, healthResponse{
		Status:      info.Status,
		AppName:     info.AppName,
		Version:     info.Version,
		Environment: info.Environment,
		Uptime:      info.Uptime.Round(time.Second).String(),
	})
}

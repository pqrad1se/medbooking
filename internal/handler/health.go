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
	DB          string `json:"db"`
	AppName     string `json:"app_name"`
	Version     string `json:"version"`
	Environment string `json:"environment"`
	Uptime      string `json:"uptime"`
}

func (h *HealthHandler) Get(w http.ResponseWriter, r *http.Request) {
	info := h.svc.Check(r.Context())

	status := http.StatusOK
	if info.Status != "pass" {
		status = http.StatusServiceUnavailable
	}

	writeJSON(w, status, healthResponse{
		Status:      info.Status,
		DB:          info.DB,
		AppName:     info.AppName,
		Version:     info.Version,
		Environment: info.Environment,
		Uptime:      info.Uptime.Round(time.Second).String(),
	})
}

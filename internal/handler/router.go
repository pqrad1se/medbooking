package handler

import "net/http"

type Handlers struct {
	Health       *HealthHandler
	Procedures   *ProcedureHandler
	Specialists  *SpecialistHandler
	Appointments *AppointmentHandler
}

func NewRouter(h Handlers) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", h.Health.Get)

	mux.HandleFunc("GET /api/v1/procedures", h.Procedures.List)
	mux.HandleFunc("POST /api/v1/procedures", h.Procedures.Create)
	mux.HandleFunc("GET /api/v1/procedures/{id}", h.Procedures.Get)
	mux.HandleFunc("PUT /api/v1/procedures/{id}", h.Procedures.Update)
	mux.HandleFunc("DELETE /api/v1/procedures/{id}", h.Procedures.Delete)

	mux.HandleFunc("GET /api/v1/specialists", h.Specialists.List)
	mux.HandleFunc("GET /api/v1/specialists/{id}", h.Specialists.Get)

	mux.HandleFunc("GET /api/v1/appointments", h.Appointments.List)
	mux.HandleFunc("POST /api/v1/appointments", h.Appointments.Create)
	mux.HandleFunc("GET /api/v1/appointments/{id}", h.Appointments.Get)
	mux.HandleFunc("POST /api/v1/appointments/{id}/cancel", h.Appointments.Cancel)

	return mux
}

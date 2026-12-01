package handler

import (
	"net/http"

	"github.com/pqrad1se/medbooking/internal/domain"
)

type Handlers struct {
	Health       *HealthHandler
	Procedures   *ProcedureHandler
	Specialists  *SpecialistHandler
	Appointments *AppointmentHandler
}

func NewRouter(h Handlers) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", h.Health.Get)

	mux.HandleFunc("GET /api/v1/procedures", handle(h.Procedures.List))
	mux.HandleFunc("POST /api/v1/procedures", handle(h.Procedures.Create))
	mux.HandleFunc("GET /api/v1/procedures/{id}", handle(h.Procedures.Get))
	mux.HandleFunc("PUT /api/v1/procedures/{id}", handle(h.Procedures.Update))
	mux.HandleFunc("DELETE /api/v1/procedures/{id}", handle(h.Procedures.Delete))

	mux.HandleFunc("GET /api/v1/specialists", handle(h.Specialists.List))
	mux.HandleFunc("GET /api/v1/specialists/{id}", handle(h.Specialists.Get))

	mux.HandleFunc("GET /api/v1/appointments", handle(h.Appointments.List))
	mux.HandleFunc("POST /api/v1/appointments", handle(h.Appointments.Create))
	mux.HandleFunc("GET /api/v1/appointments/{id}", handle(h.Appointments.Get))
	mux.HandleFunc("POST /api/v1/appointments/{id}/cancel", handle(h.Appointments.Cancel))

	mux.HandleFunc("/", handle(func(w http.ResponseWriter, r *http.Request) error {
		return domain.NewError(domain.ErrNotFound, "route %s %s not found", r.Method, r.URL.Path)
	}))

	return RequestID(AccessLog(Recover(mux)))
}

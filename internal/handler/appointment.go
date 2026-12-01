package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/pqrad1se/medbooking/internal/domain"
	"github.com/pqrad1se/medbooking/internal/service"
)

type AppointmentService interface {
	Create(ctx context.Context, in service.CreateAppointmentInput) (*domain.Appointment, error)
	Get(ctx context.Context, id string) (*domain.Appointment, error)
	ListBySpecialist(ctx context.Context, specialistID string, from, to time.Time, limit, offset int) ([]domain.Appointment, error)
	Cancel(ctx context.Context, id string) (*domain.Appointment, error)
}

type AppointmentHandler struct {
	svc AppointmentService
}

func NewAppointmentHandler(svc AppointmentService) *AppointmentHandler {
	return &AppointmentHandler{svc: svc}
}

func (h *AppointmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateAppointmentRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, r, err)
		return
	}

	a, err := h.svc.Create(r.Context(), service.CreateAppointmentInput{
		ClientID:     req.ClientID,
		SpecialistID: req.SpecialistID,
		ProcedureID:  req.ProcedureID,
		StartAt:      req.StartAt,
		Comment:      req.Comment,
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/appointments/"+a.ID)
	writeJSON(w, http.StatusCreated, toAppointmentResponse(a))
}

func (h *AppointmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	a, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toAppointmentResponse(a))
}

func (h *AppointmentHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from, err := time.Parse(time.RFC3339, q.Get("from"))
	if err != nil {
		writeError(w, r, domain.NewError(domain.ErrInvalidInput, "'from' must be RFC3339 date-time"))
		return
	}
	to, err := time.Parse(time.RFC3339, q.Get("to"))
	if err != nil {
		writeError(w, r, domain.NewError(domain.ErrInvalidInput, "'to' must be RFC3339 date-time"))
		return
	}
	limit, err := queryInt(r, "limit", 20)
	if err != nil {
		writeError(w, r, err)
		return
	}
	offset, err := queryInt(r, "offset", 0)
	if err != nil {
		writeError(w, r, err)
		return
	}

	list, err := h.svc.ListBySpecialist(r.Context(), q.Get("specialistId"), from, to, limit, offset)
	if err != nil {
		writeError(w, r, err)
		return
	}
	resp := make([]AppointmentResponse, 0, len(list))
	for i := range list {
		resp = append(resp, toAppointmentResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *AppointmentHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	a, err := h.svc.Cancel(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toAppointmentResponse(a))
}

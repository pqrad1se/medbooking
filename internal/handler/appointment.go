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

func (h *AppointmentHandler) Create(w http.ResponseWriter, r *http.Request) error {
	var req CreateAppointmentRequest
	if err := readJSON(w, r, &req); err != nil {
		return err
	}
	if err := validateStruct(req); err != nil {
		return err
	}

	a, err := h.svc.Create(r.Context(), service.CreateAppointmentInput{
		ClientID:     req.ClientID,
		SpecialistID: req.SpecialistID,
		ProcedureID:  req.ProcedureID,
		StartAt:      *req.StartAt,
		Comment:      req.Comment,
	})
	if err != nil {
		return err
	}
	w.Header().Set("Location", "/api/v1/appointments/"+a.ID)
	writeJSON(w, http.StatusCreated, toAppointmentResponse(a))
	return nil
}

func (h *AppointmentHandler) Get(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	a, err := h.svc.Get(r.Context(), id)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, toAppointmentResponse(a))
	return nil
}

func (h *AppointmentHandler) List(w http.ResponseWriter, r *http.Request) error {
	page, err := parsePage(r)
	if err != nil {
		return err
	}

	q := r.URL.Query()
	var issues []FieldIssue
	query := ListAppointmentsQuery{
		SpecialistID: q.Get("specialistId"),
		From:         parseTime(q.Get("from"), "from", &issues),
		To:           parseTime(q.Get("to"), "to", &issues),
	}
	if len(issues) > 0 {
		return &validationError{details: issues}
	}
	if err := validateStruct(query); err != nil {
		return err
	}

	list, err := h.svc.ListBySpecialist(r.Context(), query.SpecialistID, query.From, query.To, page.Limit, page.Offset)
	if err != nil {
		return err
	}
	resp := make([]AppointmentResponse, 0, len(list))
	for i := range list {
		resp = append(resp, toAppointmentResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, resp)
	return nil
}

func (h *AppointmentHandler) Cancel(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	a, err := h.svc.Cancel(r.Context(), id)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, toAppointmentResponse(a))
	return nil
}

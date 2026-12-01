package handler

import (
	"context"
	"net/http"

	"github.com/pqrad1se/medbooking/internal/domain"
)

type SpecialistService interface {
	Get(ctx context.Context, id string) (*domain.Specialist, error)
	List(ctx context.Context, limit, offset int) ([]domain.Specialist, error)
}

type SpecialistHandler struct {
	svc SpecialistService
}

func NewSpecialistHandler(svc SpecialistService) *SpecialistHandler {
	return &SpecialistHandler{svc: svc}
}

func (h *SpecialistHandler) Get(w http.ResponseWriter, r *http.Request) {
	s, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toSpecialistResponse(s))
}

func (h *SpecialistHandler) List(w http.ResponseWriter, r *http.Request) {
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

	list, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		writeError(w, r, err)
		return
	}
	resp := make([]SpecialistResponse, 0, len(list))
	for i := range list {
		resp = append(resp, toSpecialistResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, resp)
}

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

func (h *SpecialistHandler) Get(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	s, err := h.svc.Get(r.Context(), id)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, toSpecialistResponse(s))
	return nil
}

func (h *SpecialistHandler) List(w http.ResponseWriter, r *http.Request) error {
	page, err := parsePage(r)
	if err != nil {
		return err
	}
	list, err := h.svc.List(r.Context(), page.Limit, page.Offset)
	if err != nil {
		return err
	}
	resp := make([]SpecialistResponse, 0, len(list))
	for i := range list {
		resp = append(resp, toSpecialistResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, resp)
	return nil
}

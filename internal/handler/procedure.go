package handler

import (
	"context"
	"net/http"

	"github.com/shopspring/decimal"

	"github.com/pqrad1se/medbooking/internal/domain"
	"github.com/pqrad1se/medbooking/internal/service"
)

type ProcedureService interface {
	Create(ctx context.Context, in service.ProcedureInput) (*domain.Procedure, error)
	Get(ctx context.Context, id string) (*domain.Procedure, error)
	List(ctx context.Context, limit, offset int) ([]domain.Procedure, error)
	Update(ctx context.Context, id string, in service.ProcedureInput) (*domain.Procedure, error)
	Delete(ctx context.Context, id string) error
}

type ProcedureHandler struct {
	svc ProcedureService
}

func NewProcedureHandler(svc ProcedureService) *ProcedureHandler {
	return &ProcedureHandler{svc: svc}
}

func (h *ProcedureHandler) Create(w http.ResponseWriter, r *http.Request) error {
	in, err := readProcedure(w, r)
	if err != nil {
		return err
	}
	p, err := h.svc.Create(r.Context(), in)
	if err != nil {
		return err
	}
	w.Header().Set("Location", "/api/v1/procedures/"+p.ID)
	writeJSON(w, http.StatusCreated, toProcedureResponse(p))
	return nil
}

func (h *ProcedureHandler) Get(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	p, err := h.svc.Get(r.Context(), id)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, toProcedureResponse(p))
	return nil
}

func (h *ProcedureHandler) List(w http.ResponseWriter, r *http.Request) error {
	page, err := parsePage(r)
	if err != nil {
		return err
	}
	list, err := h.svc.List(r.Context(), page.Limit, page.Offset)
	if err != nil {
		return err
	}
	resp := make([]ProcedureResponse, 0, len(list))
	for i := range list {
		resp = append(resp, toProcedureResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, resp)
	return nil
}

func (h *ProcedureHandler) Update(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	in, err := readProcedure(w, r)
	if err != nil {
		return err
	}
	p, err := h.svc.Update(r.Context(), id, in)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, toProcedureResponse(p))
	return nil
}

func (h *ProcedureHandler) Delete(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func readProcedure(w http.ResponseWriter, r *http.Request) (service.ProcedureInput, error) {
	var req ProcedureRequest
	if err := readJSON(w, r, &req); err != nil {
		return service.ProcedureInput{}, err
	}
	if err := validateStruct(req); err != nil {
		return service.ProcedureInput{}, err
	}
	return service.ProcedureInput{
		Name:        *req.Name,
		Description: req.Description,
		DurationMin: *req.DurationMin,
		Price:       decimal.NewFromFloat(*req.Price).Round(2),
	}, nil
}

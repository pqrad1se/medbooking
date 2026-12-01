package handler

import (
	"context"
	"net/http"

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

func (h *ProcedureHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req ProcedureRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, r, err)
		return
	}

	p, err := h.svc.Create(r.Context(), toProcedureInput(req))
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/procedures/"+p.ID)
	writeJSON(w, http.StatusCreated, toProcedureResponse(p))
}

func (h *ProcedureHandler) Get(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toProcedureResponse(p))
}

func (h *ProcedureHandler) List(w http.ResponseWriter, r *http.Request) {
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
	resp := make([]ProcedureResponse, 0, len(list))
	for i := range list {
		resp = append(resp, toProcedureResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *ProcedureHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req ProcedureRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, r, err)
		return
	}

	p, err := h.svc.Update(r.Context(), r.PathValue("id"), toProcedureInput(req))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toProcedureResponse(p))
}

func (h *ProcedureHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toProcedureInput(req ProcedureRequest) service.ProcedureInput {
	return service.ProcedureInput{
		Name:        req.Name,
		Description: req.Description,
		DurationMin: req.DurationMin,
		Price:       req.Price,
	}
}

package service

import (
	"context"
	"errors"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/pqrad1se/medbooking/internal/domain"
	"github.com/pqrad1se/medbooking/internal/repository"
)

type ProcedureInput struct {
	Name        string
	Description string
	DurationMin int
	Price       decimal.Decimal
}

type ProcedureService struct {
	repo repository.ProcedureRepository
}

func NewProcedureService(repo repository.ProcedureRepository) *ProcedureService {
	return &ProcedureService{repo: repo}
}

func (s *ProcedureService) Create(ctx context.Context, in ProcedureInput) (*domain.Procedure, error) {
	p := &domain.Procedure{
		Name:        strings.TrimSpace(in.Name),
		Description: strings.TrimSpace(in.Description),
		DurationMin: in.DurationMin,
		Price:       in.Price,
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, s.wrap(err, p)
	}
	return p, nil
}

func (s *ProcedureService) Get(ctx context.Context, id string) (*domain.Procedure, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, s.wrap(err, &domain.Procedure{ID: id})
	}
	return p, nil
}

func (s *ProcedureService) List(ctx context.Context, limit, offset int) ([]domain.Procedure, error) {
	return s.repo.List(ctx, clamp(limit, 1, 100), max(offset, 0))
}

func (s *ProcedureService) Update(ctx context.Context, id string, in ProcedureInput) (*domain.Procedure, error) {
	p := &domain.Procedure{
		ID:          id,
		Name:        strings.TrimSpace(in.Name),
		Description: strings.TrimSpace(in.Description),
		DurationMin: in.DurationMin,
		Price:       in.Price,
	}
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, s.wrap(err, p)
	}
	return s.Get(ctx, id)
}

func (s *ProcedureService) Delete(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, domain.ErrConflict) {
		return domain.NewError(domain.ErrConflict, "procedure has appointments and cannot be deleted")
	}
	if err != nil {
		return s.wrap(err, &domain.Procedure{ID: id})
	}
	return nil
}

func (s *ProcedureService) wrap(err error, p *domain.Procedure) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return domain.NewError(domain.ErrNotFound, "procedure %s not found", p.ID)
	case errors.Is(err, domain.ErrAlreadyExists):
		return domain.NewError(domain.ErrAlreadyExists, "procedure %q already exists", p.Name)
	}
	return err
}

func clamp(v, lo, hi int) int {
	return min(max(v, lo), hi)
}

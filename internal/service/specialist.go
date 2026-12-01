package service

import (
	"context"
	"errors"

	"github.com/pqrad1se/medbooking/internal/domain"
	"github.com/pqrad1se/medbooking/internal/repository"
)

type SpecialistService struct {
	repo repository.SpecialistRepository
}

func NewSpecialistService(repo repository.SpecialistRepository) *SpecialistService {
	return &SpecialistService{repo: repo}
}

func (s *SpecialistService) Get(ctx context.Context, id string) (*domain.Specialist, error) {
	sp, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.NewError(domain.ErrNotFound, "specialist %s not found", id)
	}
	return sp, err
}

func (s *SpecialistService) List(ctx context.Context, limit, offset int) ([]domain.Specialist, error) {
	return s.repo.List(ctx, clamp(limit, 1, 100), max(offset, 0))
}

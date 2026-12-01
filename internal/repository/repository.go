package repository

import (
	"context"
	"time"

	"github.com/pqrad1se/medbooking/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	List(ctx context.Context, limit, offset int) ([]domain.User, error)
	Delete(ctx context.Context, id string) error
}

type ProcedureRepository interface {
	Create(ctx context.Context, p *domain.Procedure) error
	GetByID(ctx context.Context, id string) (*domain.Procedure, error)
	List(ctx context.Context, limit, offset int) ([]domain.Procedure, error)
	Update(ctx context.Context, p *domain.Procedure) error
	Delete(ctx context.Context, id string) error
}

type SpecialistRepository interface {
	Create(ctx context.Context, s *domain.Specialist) error
	GetByID(ctx context.Context, id string) (*domain.Specialist, error)
	List(ctx context.Context, limit, offset int) ([]domain.Specialist, error)
	Delete(ctx context.Context, id string) error
	AddProcedure(ctx context.Context, specialistID, procedureID string) error
	HasProcedure(ctx context.Context, specialistID, procedureID string) (bool, error)
}

type ScheduleRepository interface {
	Set(ctx context.Context, s *domain.WorkSchedule) error
	GetByWeekday(ctx context.Context, specialistID string, weekday int) (*domain.WorkSchedule, error)
}

type AppointmentRepository interface {
	// Create сохраняет запись, если у специалиста нет пересечения по времени, иначе ErrConflict.
	Create(ctx context.Context, a *domain.Appointment) error
	GetByID(ctx context.Context, id string) (*domain.Appointment, error)
	ListBySpecialist(ctx context.Context, specialistID string, from, to time.Time, limit, offset int) ([]domain.Appointment, error)
	HasOverlap(ctx context.Context, specialistID string, start, end time.Time) (bool, error)
	UpdateStatus(ctx context.Context, id string, status domain.AppointmentStatus) error
	Delete(ctx context.Context, id string) error
}

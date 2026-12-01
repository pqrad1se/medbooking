package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/pqrad1se/medbooking/internal/domain"
	"github.com/pqrad1se/medbooking/internal/repository"
)

// отменить запись можно не позже чем за 2 часа до начала
const minCancelNotice = 2 * time.Hour

type CreateAppointmentInput struct {
	ClientID     string
	SpecialistID string
	ProcedureID  string
	StartAt      time.Time
	Comment      string
}

type AppointmentService struct {
	appointments repository.AppointmentRepository
	procedures   repository.ProcedureRepository
	specialists  repository.SpecialistRepository
	schedules    repository.ScheduleRepository
	users        repository.UserRepository
	loc          *time.Location
	now          func() time.Time
}

func NewAppointmentService(
	appointments repository.AppointmentRepository,
	procedures repository.ProcedureRepository,
	specialists repository.SpecialistRepository,
	schedules repository.ScheduleRepository,
	users repository.UserRepository,
	loc *time.Location,
	now func() time.Time,
) *AppointmentService {
	return &AppointmentService{
		appointments: appointments,
		procedures:   procedures,
		specialists:  specialists,
		schedules:    schedules,
		users:        users,
		loc:          loc,
		now:          now,
	}
}

func (s *AppointmentService) Create(ctx context.Context, in CreateAppointmentInput) (*domain.Appointment, error) {
	if !in.StartAt.After(s.now()) {
		return nil, domain.NewError(domain.ErrInvalidInput, "appointment cannot start in the past")
	}

	if _, err := s.users.GetByID(ctx, in.ClientID); err != nil {
		return nil, notFound(err, "client", in.ClientID)
	}

	proc, err := s.procedures.GetByID(ctx, in.ProcedureID)
	if err != nil {
		return nil, notFound(err, "procedure", in.ProcedureID)
	}

	spec, err := s.specialists.GetByID(ctx, in.SpecialistID)
	if err != nil {
		return nil, notFound(err, "specialist", in.SpecialistID)
	}
	if !spec.IsActive {
		return nil, domain.NewError(domain.ErrConflict, "specialist is not accepting appointments")
	}

	provides, err := s.specialists.HasProcedure(ctx, spec.ID, proc.ID)
	if err != nil {
		return nil, err
	}
	if !provides {
		return nil, domain.NewError(domain.ErrInvalidInput, "specialist does not perform this procedure")
	}

	start := in.StartAt
	end := start.Add(time.Duration(proc.DurationMin) * time.Minute)
	if err := s.checkWorkingHours(ctx, spec.ID, start, end); err != nil {
		return nil, err
	}

	busy, err := s.appointments.HasOverlap(ctx, spec.ID, start, end)
	if err != nil {
		return nil, err
	}
	if busy {
		return nil, domain.NewError(domain.ErrConflict, "specialist is busy at this time")
	}

	a := &domain.Appointment{
		ClientID:     in.ClientID,
		SpecialistID: spec.ID,
		ProcedureID:  proc.ID,
		StartAt:      start,
		EndAt:        end,
		Comment:      strings.TrimSpace(in.Comment),
	}
	if err := s.appointments.Create(ctx, a); err != nil {
		// между проверкой и вставкой время мог занять другой запрос
		if errors.Is(err, domain.ErrConflict) {
			return nil, domain.NewError(domain.ErrConflict, "specialist is busy at this time")
		}
		return nil, err
	}
	return a, nil
}

func (s *AppointmentService) checkWorkingHours(ctx context.Context, specialistID string, start, end time.Time) error {
	local := start.In(s.loc)
	weekday := int(local.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	sched, err := s.schedules.GetByWeekday(ctx, specialistID, weekday)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.NewError(domain.ErrInvalidInput, "specialist does not work on %s", local.Weekday())
	}
	if err != nil {
		return err
	}

	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, s.loc)
	from := local.Sub(midnight)
	to := end.In(s.loc).Sub(midnight)
	if from < sched.Start || to > sched.End {
		return domain.NewError(domain.ErrInvalidInput, "appointment must be within working hours %s-%s", hhmm(sched.Start), hhmm(sched.End))
	}
	return nil
}

func (s *AppointmentService) Get(ctx context.Context, id string) (*domain.Appointment, error) {
	a, err := s.appointments.GetByID(ctx, id)
	if err != nil {
		return nil, notFound(err, "appointment", id)
	}
	return a, nil
}

func (s *AppointmentService) ListBySpecialist(ctx context.Context, specialistID string, from, to time.Time, limit, offset int) ([]domain.Appointment, error) {
	if !to.After(from) {
		return nil, domain.NewError(domain.ErrInvalidInput, "'to' must be later than 'from'")
	}
	return s.appointments.ListBySpecialist(ctx, specialistID, from, to, clamp(limit, 1, 100), max(offset, 0))
}

func (s *AppointmentService) Cancel(ctx context.Context, id string) (*domain.Appointment, error) {
	a, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	switch a.Status {
	case domain.StatusCancelled:
		return nil, domain.NewError(domain.ErrConflict, "appointment is already cancelled")
	case domain.StatusCompleted:
		return nil, domain.NewError(domain.ErrConflict, "completed appointment cannot be cancelled")
	}
	if a.StartAt.Sub(s.now()) < minCancelNotice {
		return nil, domain.NewError(domain.ErrConflict, "appointment can be cancelled no later than 2 hours before start")
	}

	if err := s.appointments.UpdateStatus(ctx, id, domain.StatusCancelled); err != nil {
		return nil, notFound(err, "appointment", id)
	}
	a.Status = domain.StatusCancelled
	a.UpdatedAt = s.now()
	return a, nil
}

func notFound(err error, what, id string) error {
	if errors.Is(err, domain.ErrNotFound) {
		return domain.NewError(domain.ErrNotFound, "%s %s not found", what, id)
	}
	return err
}

func hhmm(d time.Duration) string {
	return fmt.Sprintf("%02d:%02d", int(d.Hours()), int(d.Minutes())%60)
}

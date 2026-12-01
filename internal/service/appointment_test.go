package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/pqrad1se/medbooking/internal/domain"
)

type fakeUsers struct{ users map[string]*domain.User }

func (f *fakeUsers) Create(context.Context, *domain.User) error { return nil }
func (f *fakeUsers) GetByID(_ context.Context, id string) (*domain.User, error) {
	if u, ok := f.users[id]; ok {
		return u, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeUsers) GetByEmail(context.Context, string) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (f *fakeUsers) List(context.Context, int, int) ([]domain.User, error) { return nil, nil }
func (f *fakeUsers) Delete(context.Context, string) error                  { return nil }

type fakeProcedures struct{ items map[string]*domain.Procedure }

func (f *fakeProcedures) Create(context.Context, *domain.Procedure) error { return nil }
func (f *fakeProcedures) GetByID(_ context.Context, id string) (*domain.Procedure, error) {
	if p, ok := f.items[id]; ok {
		return p, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeProcedures) List(context.Context, int, int) ([]domain.Procedure, error) { return nil, nil }
func (f *fakeProcedures) Update(context.Context, *domain.Procedure) error            { return nil }
func (f *fakeProcedures) Delete(context.Context, string) error                       { return nil }

type fakeSpecialists struct {
	items    map[string]*domain.Specialist
	provides bool
}

func (f *fakeSpecialists) Create(context.Context, *domain.Specialist) error { return nil }
func (f *fakeSpecialists) GetByID(_ context.Context, id string) (*domain.Specialist, error) {
	if s, ok := f.items[id]; ok {
		return s, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeSpecialists) List(context.Context, int, int) ([]domain.Specialist, error) {
	return nil, nil
}
func (f *fakeSpecialists) Delete(context.Context, string) error               { return nil }
func (f *fakeSpecialists) AddProcedure(context.Context, string, string) error { return nil }
func (f *fakeSpecialists) HasProcedure(context.Context, string, string) (bool, error) {
	return f.provides, nil
}

type fakeSchedules struct{ byDay map[int]*domain.WorkSchedule }

func (f *fakeSchedules) Set(context.Context, *domain.WorkSchedule) error { return nil }
func (f *fakeSchedules) GetByWeekday(_ context.Context, _ string, weekday int) (*domain.WorkSchedule, error) {
	if s, ok := f.byDay[weekday]; ok {
		return s, nil
	}
	return nil, domain.ErrNotFound
}

type fakeAppointments struct {
	items   map[string]*domain.Appointment
	busy    bool
	created int
}

func (f *fakeAppointments) Create(_ context.Context, a *domain.Appointment) error {
	f.created++
	a.ID = "new-appointment"
	a.Status = domain.StatusScheduled
	return nil
}
func (f *fakeAppointments) GetByID(_ context.Context, id string) (*domain.Appointment, error) {
	if a, ok := f.items[id]; ok {
		cp := *a
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeAppointments) ListBySpecialist(context.Context, string, time.Time, time.Time, int, int) ([]domain.Appointment, error) {
	return nil, nil
}
func (f *fakeAppointments) HasOverlap(context.Context, string, time.Time, time.Time) (bool, error) {
	return f.busy, nil
}
func (f *fakeAppointments) UpdateStatus(_ context.Context, id string, status domain.AppointmentStatus) error {
	f.items[id].Status = status
	return nil
}
func (f *fakeAppointments) Delete(context.Context, string) error { return nil }

var msk = time.FixedZone("MSK", 3*60*60)

// понедельник, 10:00 по Москве
var now = time.Date(2027, 1, 11, 10, 0, 0, 0, msk)

type env struct {
	svc          *AppointmentService
	appointments *fakeAppointments
	specialists  *fakeSpecialists
}

func newEnv() env {
	appointments := &fakeAppointments{items: map[string]*domain.Appointment{}}
	specialists := &fakeSpecialists{
		items:    map[string]*domain.Specialist{"spec": {ID: "spec", IsActive: true}},
		provides: true,
	}
	workday := &domain.WorkSchedule{Start: 9 * time.Hour, End: 18 * time.Hour}
	svc := NewAppointmentService(
		appointments,
		&fakeProcedures{items: map[string]*domain.Procedure{
			"proc": {ID: "proc", DurationMin: 60, Price: decimal.NewFromInt(1500)},
		}},
		specialists,
		&fakeSchedules{byDay: map[int]*domain.WorkSchedule{1: workday, 2: workday, 3: workday, 4: workday, 5: workday}},
		&fakeUsers{users: map[string]*domain.User{"client": {ID: "client"}}},
		msk,
		func() time.Time { return now },
	)
	return env{svc: svc, appointments: appointments, specialists: specialists}
}

func input(start time.Time) CreateAppointmentInput {
	return CreateAppointmentInput{ClientID: "client", SpecialistID: "spec", ProcedureID: "proc", StartAt: start}
}

func TestCreate_Success(t *testing.T) {
	e := newEnv()
	start := time.Date(2027, 1, 12, 9, 0, 0, 0, msk)

	a, err := e.svc.Create(context.Background(), input(start))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !a.EndAt.Equal(start.Add(time.Hour)) {
		t.Fatalf("end time must be start + duration, got %v", a.EndAt)
	}
	if e.appointments.created != 1 {
		t.Fatal("appointment was not saved")
	}
}

func TestCreate_InThePast(t *testing.T) {
	e := newEnv()
	_, err := e.svc.Create(context.Background(), input(now.Add(-time.Hour)))
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("want ErrInvalidInput, got %v", err)
	}
	if e.appointments.created != 0 {
		t.Fatal("nothing must be saved")
	}
}

func TestCreate_OutsideWorkingHours(t *testing.T) {
	e := newEnv()
	// процедура 60 минут, начало в 17:30 — закончится после 18:00
	_, err := e.svc.Create(context.Background(), input(time.Date(2027, 1, 12, 17, 30, 0, 0, msk)))
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("want ErrInvalidInput, got %v", err)
	}

	// воскресенье — выходной
	_, err = e.svc.Create(context.Background(), input(time.Date(2027, 1, 17, 10, 0, 0, 0, msk)))
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("day off: want ErrInvalidInput, got %v", err)
	}
}

func TestCreate_SpecialistBusy(t *testing.T) {
	e := newEnv()
	e.appointments.busy = true

	_, err := e.svc.Create(context.Background(), input(time.Date(2027, 1, 12, 10, 0, 0, 0, msk)))
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
	if e.appointments.created != 0 {
		t.Fatal("nothing must be saved")
	}
}

func TestCreate_ProcedureNotProvided(t *testing.T) {
	e := newEnv()
	e.specialists.provides = false

	_, err := e.svc.Create(context.Background(), input(time.Date(2027, 1, 12, 10, 0, 0, 0, msk)))
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("want ErrInvalidInput, got %v", err)
	}
}

func TestCancel(t *testing.T) {
	e := newEnv()
	e.appointments.items["a1"] = &domain.Appointment{ID: "a1", StartAt: now.Add(24 * time.Hour), Status: domain.StatusScheduled}

	a, err := e.svc.Cancel(context.Background(), "a1")
	if err != nil {
		t.Fatalf("first cancel: %v", err)
	}
	if a.Status != domain.StatusCancelled {
		t.Fatalf("status: %s", a.Status)
	}

	if _, err := e.svc.Cancel(context.Background(), "a1"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("second cancel: want ErrConflict, got %v", err)
	}
}

func TestCancel_TooLate(t *testing.T) {
	e := newEnv()
	e.appointments.items["a2"] = &domain.Appointment{ID: "a2", StartAt: now.Add(time.Hour), Status: domain.StatusScheduled}

	if _, err := e.svc.Cancel(context.Background(), "a2"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}

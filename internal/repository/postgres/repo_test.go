//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/pqrad1se/medbooking/internal/domain"
	"github.com/pqrad1se/medbooking/internal/repository/postgres"
)

func newPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func uniq(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

func newProcedure(t *testing.T, repo *postgres.ProcedureRepo) *domain.Procedure {
	t.Helper()
	p := &domain.Procedure{
		Name:        uniq("Консультация"),
		DurationMin: 30,
		Price:       decimal.RequireFromString("1500.00"),
	}
	if err := repo.Create(context.Background(), p); err != nil {
		t.Fatalf("create procedure: %v", err)
	}
	return p
}

type fixture struct {
	client     *domain.User
	specialist *domain.Specialist
	procedure  *domain.Procedure
}

// newFixture создаёт клиента, специалиста и процедуру и удаляет их после теста.
func newFixture(t *testing.T, pool *pgxpool.Pool) fixture {
	t.Helper()
	ctx := context.Background()
	users := postgres.NewUserRepo(pool)
	specs := postgres.NewSpecialistRepo(pool)
	procs := postgres.NewProcedureRepo(pool)

	client := &domain.User{Email: uniq("client") + "@test.ru", PasswordHash: "hash", FullName: "Клиент Тестовый"}
	if err := users.Create(ctx, client); err != nil {
		t.Fatalf("create client: %v", err)
	}
	doctor := &domain.User{Email: uniq("doctor") + "@test.ru", PasswordHash: "hash", FullName: "Врач Тестовый", Role: domain.RoleSpecialist}
	if err := users.Create(ctx, doctor); err != nil {
		t.Fatalf("create doctor: %v", err)
	}
	spec := &domain.Specialist{UserID: doctor.ID, Specialization: "Терапевт", IsActive: true}
	if err := specs.Create(ctx, spec); err != nil {
		t.Fatalf("create specialist: %v", err)
	}
	proc := newProcedure(t, procs)

	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = pool.Exec(ctx, `DELETE FROM appointments WHERE specialist_id = $1`, spec.ID)
		_ = users.Delete(ctx, doctor.ID)
		_ = users.Delete(ctx, client.ID)
		_ = procs.Delete(ctx, proc.ID)
	})
	return fixture{client: client, specialist: spec, procedure: proc}
}

func TestProcedureRepo_CreateGetDelete(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewProcedureRepo(newPool(t))

	p := newProcedure(t, repo)
	if p.ID == "" || p.CreatedAt.IsZero() {
		t.Fatal("id and created_at must be filled by the database")
	}

	got, err := repo.GetByID(ctx, p.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != p.Name || !got.Price.Equal(p.Price) || got.DurationMin != 30 {
		t.Fatalf("got %+v, want %+v", got, p)
	}

	if err := repo.Delete(ctx, p.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.GetByID(ctx, p.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("after delete: want ErrNotFound, got %v", err)
	}
}

func TestProcedureRepo_NotFoundAndInvalidID(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewProcedureRepo(newPool(t))

	if _, err := repo.GetByID(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if _, err := repo.GetByID(ctx, "abc"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("want ErrInvalidInput, got %v", err)
	}
	if err := repo.Delete(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("delete missing: want ErrNotFound, got %v", err)
	}
}

func TestProcedureRepo_Update(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewProcedureRepo(newPool(t))
	p := newProcedure(t, repo)
	t.Cleanup(func() { _ = repo.Delete(context.Background(), p.ID) })

	p.DurationMin = 45
	p.Price = decimal.RequireFromString("2000.50")
	if err := repo.Update(ctx, p); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, _ := repo.GetByID(ctx, p.ID)
	if got.DurationMin != 45 || !got.Price.Equal(p.Price) {
		t.Fatalf("not updated: %+v", got)
	}

	p.DurationMin = 5
	if err := repo.Update(ctx, p); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("CHECK violation: want ErrInvalidInput, got %v", err)
	}
}

func TestProcedureRepo_ListLimit(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewProcedureRepo(newPool(t))
	for i := 0; i < 3; i++ {
		p := newProcedure(t, repo)
		t.Cleanup(func() { _ = repo.Delete(context.Background(), p.ID) })
	}

	list, err := repo.List(ctx, 2, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("want 2 items, got %d", len(list))
	}
}

func TestUserRepo_DuplicateEmail(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewUserRepo(newPool(t))
	email := uniq("dup") + "@test.ru"

	first := &domain.User{Email: email, PasswordHash: "hash", FullName: "Первый"}
	if err := repo.Create(ctx, first); err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { _ = repo.Delete(context.Background(), first.ID) })

	second := &domain.User{Email: email, PasswordHash: "hash", FullName: "Второй"}
	if err := repo.Create(ctx, second); !errors.Is(err, domain.ErrAlreadyExists) {
		t.Fatalf("want ErrAlreadyExists, got %v", err)
	}
}

func TestUserRepo_GetByEmail_SQLInjection(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewUserRepo(newPool(t))

	u := &domain.User{Email: uniq("user") + "@test.ru", PasswordHash: "hash", FullName: "Пользователь"}
	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { _ = repo.Delete(context.Background(), u.ID) })

	got, err := repo.GetByEmail(ctx, u.Email)
	if err != nil || got.ID != u.ID {
		t.Fatalf("GetByEmail: %v", err)
	}

	if _, err := repo.GetByEmail(ctx, "' OR '1'='1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestProcedureRepo_DeleteWithAppointments(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	f := newFixture(t, pool)

	start := time.Now().Add(48 * time.Hour).Truncate(time.Hour)
	a := &domain.Appointment{
		ClientID: f.client.ID, SpecialistID: f.specialist.ID, ProcedureID: f.procedure.ID,
		StartAt: start, EndAt: start.Add(30 * time.Minute),
	}
	if err := postgres.NewAppointmentRepo(pool).Create(ctx, a); err != nil {
		t.Fatalf("create appointment: %v", err)
	}

	err := postgres.NewProcedureRepo(pool).Delete(ctx, f.procedure.ID)
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("want ErrConflict (ON DELETE RESTRICT), got %v", err)
	}
}

func TestAppointmentRepo_OverlapRejected(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	f := newFixture(t, pool)
	repo := postgres.NewAppointmentRepo(pool)

	start := time.Now().Add(72 * time.Hour).Truncate(time.Hour)
	first := &domain.Appointment{
		ClientID: f.client.ID, SpecialistID: f.specialist.ID, ProcedureID: f.procedure.ID,
		StartAt: start, EndAt: start.Add(time.Hour),
	}
	if err := repo.Create(ctx, first); err != nil {
		t.Fatalf("first: %v", err)
	}
	if first.Status != domain.StatusScheduled {
		t.Fatalf("status: want scheduled, got %s", first.Status)
	}

	second := &domain.Appointment{
		ClientID: f.client.ID, SpecialistID: f.specialist.ID, ProcedureID: f.procedure.ID,
		StartAt: start.Add(30 * time.Minute), EndAt: start.Add(90 * time.Minute),
	}
	if err := repo.Create(ctx, second); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("overlap: want ErrConflict, got %v", err)
	}

	if err := repo.UpdateStatus(ctx, first.ID, domain.StatusCancelled); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if err := repo.Create(ctx, second); err != nil {
		t.Fatalf("after cancel the slot must be free: %v", err)
	}
}

func TestAppointmentRepo_ConcurrentBooking(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	f := newFixture(t, pool)
	repo := postgres.NewAppointmentRepo(pool)

	start := time.Now().Add(96 * time.Hour).Truncate(time.Hour)
	const workers = 10

	var (
		wg        sync.WaitGroup
		mu        sync.Mutex
		ok        int
		conflicts int
	)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a := &domain.Appointment{
				ClientID: f.client.ID, SpecialistID: f.specialist.ID, ProcedureID: f.procedure.ID,
				StartAt: start, EndAt: start.Add(30 * time.Minute),
			}
			err := repo.Create(ctx, a)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, domain.ErrConflict):
				conflicts++
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()

	if ok != 1 || conflicts != workers-1 {
		t.Fatalf("want 1 success and %d conflicts, got %d and %d", workers-1, ok, conflicts)
	}
}

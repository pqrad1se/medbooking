package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/pqrad1se/medbooking/internal/domain"
	"github.com/pqrad1se/medbooking/internal/service"
)

func TestMain(m *testing.M) {
	// ошибки 500 пишутся в журнал со стеком, в выводе тестов он не нужен
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

type stubProcedures struct {
	get     func(id string) (*domain.Procedure, error)
	created int
}

func (s *stubProcedures) Create(_ context.Context, in service.ProcedureInput) (*domain.Procedure, error) {
	s.created++
	return &domain.Procedure{ID: "3f1c1b0e-6a52-4a0f-9a35-0b1e4c2f7d11", Name: in.Name, DurationMin: in.DurationMin, Price: in.Price}, nil
}
func (s *stubProcedures) Get(_ context.Context, id string) (*domain.Procedure, error) {
	return s.get(id)
}
func (s *stubProcedures) List(context.Context, int, int) ([]domain.Procedure, error) { return nil, nil }
func (s *stubProcedures) Update(context.Context, string, service.ProcedureInput) (*domain.Procedure, error) {
	return nil, nil
}
func (s *stubProcedures) Delete(context.Context, string) error { return nil }

type stubAppointments struct{}

func (stubAppointments) Create(context.Context, service.CreateAppointmentInput) (*domain.Appointment, error) {
	return nil, domain.NewError(domain.ErrInvalidInput, "appointment cannot start in the past")
}
func (stubAppointments) Get(context.Context, string) (*domain.Appointment, error) { return nil, nil }
func (stubAppointments) ListBySpecialist(context.Context, string, time.Time, time.Time, int, int) ([]domain.Appointment, error) {
	return nil, nil
}
func (stubAppointments) Cancel(context.Context, string) (*domain.Appointment, error) { return nil, nil }

type stubSpecialists struct{}

func (stubSpecialists) Get(context.Context, string) (*domain.Specialist, error) {
	panic("unexpected nil pointer")
}
func (stubSpecialists) List(context.Context, int, int) ([]domain.Specialist, error) { return nil, nil }

func newTestRouter(procs *stubProcedures) http.Handler {
	return NewRouter(Handlers{
		Health:       nil,
		Procedures:   NewProcedureHandler(procs),
		Specialists:  NewSpecialistHandler(stubSpecialists{}),
		Appointments: NewAppointmentHandler(stubAppointments{}),
	})
}

func do(t *testing.T, h http.Handler, method, path, body string) (*httptest.ResponseRecorder, errorBody) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var resp errorResponse
	if rec.Code >= 400 {
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("error body is not JSON: %s", rec.Body.String())
		}
		if resp.Error.RequestID == "" || resp.Error.RequestID != rec.Header().Get("X-Request-ID") {
			t.Fatalf("requestId in body (%q) must match X-Request-ID header (%q)",
				resp.Error.RequestID, rec.Header().Get("X-Request-ID"))
		}
	}
	return rec, resp.Error
}

func hasField(details []FieldIssue, field string) bool {
	for _, d := range details {
		if d.Field == field {
			return true
		}
	}
	return false
}

func TestCreateProcedure_ValidationError(t *testing.T) {
	procs := &stubProcedures{}
	rec, body := do(t, newTestRouter(procs), "POST", "/api/v1/procedures",
		`{"name":"","durationMin":5,"price":-10}`)

	if rec.Code != http.StatusBadRequest || body.Code != "VALIDATION_ERROR" {
		t.Fatalf("want 400 VALIDATION_ERROR, got %d %s", rec.Code, body.Code)
	}
	for _, f := range []string{"name", "durationMin", "price"} {
		if !hasField(body.Details, f) {
			t.Errorf("details must contain field %q: %+v", f, body.Details)
		}
	}
	if procs.created != 0 {
		t.Fatal("service must not be called")
	}
}

func TestCreateProcedure_MissingFieldIsNotZero(t *testing.T) {
	rec, body := do(t, newTestRouter(&stubProcedures{}), "POST", "/api/v1/procedures",
		`{"name":"Массаж спины","durationMin":30}`)

	if rec.Code != http.StatusBadRequest || !hasField(body.Details, "price") {
		t.Fatalf("missing price must be reported, got %d %+v", rec.Code, body.Details)
	}
}

func TestCreateProcedure_UnknownField(t *testing.T) {
	rec, body := do(t, newTestRouter(&stubProcedures{}), "POST", "/api/v1/procedures",
		`{"name":"Массаж спины","durationMin":30,"price":2000,"role":"admin"}`)

	if rec.Code != http.StatusBadRequest || body.Code != "MALFORMED_JSON" || !hasField(body.Details, "role") {
		t.Fatalf("want 400 MALFORMED_JSON with field role, got %d %s %+v", rec.Code, body.Code, body.Details)
	}
}

func TestCreateProcedure_BrokenJSON(t *testing.T) {
	rec, body := do(t, newTestRouter(&stubProcedures{}), "POST", "/api/v1/procedures", `{"name":`)
	if rec.Code != http.StatusBadRequest || body.Code != "MALFORMED_JSON" {
		t.Fatalf("want 400 MALFORMED_JSON, got %d %s", rec.Code, body.Code)
	}
}

func TestCreateProcedure_OK(t *testing.T) {
	procs := &stubProcedures{}
	rec, _ := do(t, newTestRouter(procs), "POST", "/api/v1/procedures",
		`{"name":"Массаж спины","durationMin":30,"price":2000.50}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Location") == "" || rec.Header().Get("X-Request-ID") == "" {
		t.Fatal("Location and X-Request-ID headers are required")
	}
	var resp ProcedureResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if !resp.Price.Equal(decimal.RequireFromString("2000.5")) {
		t.Fatalf("price: %s", resp.Price)
	}
}

func TestGetProcedure_InvalidID(t *testing.T) {
	rec, body := do(t, newTestRouter(&stubProcedures{}), "GET", "/api/v1/procedures/abc", "")
	if rec.Code != http.StatusBadRequest || !hasField(body.Details, "id") {
		t.Fatalf("want 400 with field id, got %d %+v", rec.Code, body.Details)
	}
}

func TestGetProcedure_NotFound(t *testing.T) {
	procs := &stubProcedures{get: func(id string) (*domain.Procedure, error) {
		return nil, domain.NewError(domain.ErrNotFound, "procedure %s not found", id)
	}}
	rec, body := do(t, newTestRouter(procs), "GET", "/api/v1/procedures/3f1c1b0e-6a52-4a0f-9a35-0b1e4c2f7d11", "")

	if rec.Code != http.StatusNotFound || body.Code != "NOT_FOUND" {
		t.Fatalf("want 404 NOT_FOUND, got %d %s", rec.Code, body.Code)
	}
}

func TestInternalErrorIsHidden(t *testing.T) {
	procs := &stubProcedures{get: func(string) (*domain.Procedure, error) {
		return nil, errors.New(`ERROR: relation "procedures" does not exist (SQLSTATE 42P01)`)
	}}
	rec, body := do(t, newTestRouter(procs), "GET", "/api/v1/procedures/3f1c1b0e-6a52-4a0f-9a35-0b1e4c2f7d11", "")

	if rec.Code != http.StatusInternalServerError || body.Code != "INTERNAL_ERROR" {
		t.Fatalf("want 500 INTERNAL_ERROR, got %d %s", rec.Code, body.Code)
	}
	if body.Message != "internal server error" || strings.Contains(rec.Body.String(), "relation") {
		t.Fatalf("internal details leaked: %s", rec.Body.String())
	}
}

func TestPanicIsRecovered(t *testing.T) {
	rec, body := do(t, newTestRouter(&stubProcedures{}), "GET", "/api/v1/specialists/3f1c1b0e-6a52-4a0f-9a35-0b1e4c2f7d11", "")
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "nil pointer") {
		t.Fatalf("want hidden 500, got %d %s", rec.Code, body.Message)
	}
}

func TestListAppointments_PeriodAndLimit(t *testing.T) {
	h := newTestRouter(&stubProcedures{})
	spec := "aaaaaaaa-0000-0000-0000-000000000001"

	rec, body := do(t, h, "GET", "/api/v1/appointments?specialistId="+spec+
		"&from=2027-01-12T00:00:00Z&to=2027-01-11T00:00:00Z", "")
	if rec.Code != http.StatusBadRequest || !hasField(body.Details, "to") {
		t.Fatalf("to before from: want 400 with field to, got %d %+v", rec.Code, body.Details)
	}

	rec, body = do(t, h, "GET", "/api/v1/appointments?specialistId="+spec+
		"&from=2027-01-11T00:00:00Z&to=2027-01-12T00:00:00Z&limit=1000", "")
	if rec.Code != http.StatusBadRequest || !hasField(body.Details, "limit") {
		t.Fatalf("limit=1000: want 400 with field limit, got %d %+v", rec.Code, body.Details)
	}
}

func TestBusinessRuleIsInvalidInput(t *testing.T) {
	rec, body := do(t, newTestRouter(&stubProcedures{}), "POST", "/api/v1/appointments",
		`{"clientId":"11111111-1111-1111-1111-111111111111","specialistId":"aaaaaaaa-0000-0000-0000-000000000001",
		  "procedureId":"bbbbbbbb-0000-0000-0000-000000000001","startAt":"2020-01-10T10:00:00+03:00"}`)
	if rec.Code != http.StatusBadRequest || body.Code != "INVALID_INPUT" {
		t.Fatalf("want 400 INVALID_INPUT, got %d %s", rec.Code, body.Code)
	}
}

func TestUnknownRoute(t *testing.T) {
	rec, body := do(t, newTestRouter(&stubProcedures{}), "GET", "/api/v1/unknown", "")
	if rec.Code != http.StatusNotFound || body.Code != "NOT_FOUND" {
		t.Fatalf("want 404 NOT_FOUND, got %d %s", rec.Code, body.Code)
	}
}

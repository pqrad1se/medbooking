package handler

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/pqrad1se/medbooking/internal/domain"
)

func init() {
	// цена уходит в JSON числом, а не строкой
	decimal.MarshalJSONWithoutQuotes = true
}

// Числовые поля — указатели, чтобы отличить «поле не передано» от нуля.
type ProcedureRequest struct {
	Name        *string  `json:"name" validate:"required,notblank,min=3,max=150"`
	Description string   `json:"description" validate:"max=2000"`
	DurationMin *int     `json:"durationMin" validate:"required,min=15,max=480"`
	Price       *float64 `json:"price" validate:"required,gte=0,lte=99999999.99,money"`
}

type ProcedureResponse struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	DurationMin int             `json:"durationMin"`
	Price       decimal.Decimal `json:"price"`
	CreatedAt   time.Time       `json:"createdAt"`
}

func toProcedureResponse(p *domain.Procedure) ProcedureResponse {
	return ProcedureResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		DurationMin: p.DurationMin,
		Price:       p.Price,
		CreatedAt:   p.CreatedAt,
	}
}

type SpecialistResponse struct {
	ID             string `json:"id"`
	FullName       string `json:"fullName"`
	Specialization string `json:"specialization"`
	Bio            string `json:"bio,omitempty"`
	IsActive       bool   `json:"isActive"`
}

func toSpecialistResponse(s *domain.Specialist) SpecialistResponse {
	return SpecialistResponse{
		ID:             s.ID,
		FullName:       s.FullName,
		Specialization: s.Specialization,
		Bio:            s.Bio,
		IsActive:       s.IsActive,
	}
}

type CreateAppointmentRequest struct {
	ClientID     string     `json:"clientId" validate:"required,uuid"`
	SpecialistID string     `json:"specialistId" validate:"required,uuid"`
	ProcedureID  string     `json:"procedureId" validate:"required,uuid"`
	StartAt      *time.Time `json:"startAt" validate:"required"`
	Comment      string     `json:"comment" validate:"max=500"`
}

type ListAppointmentsQuery struct {
	SpecialistID string    `json:"specialistId" validate:"required,uuid"`
	From         time.Time `json:"from" validate:"required"`
	To           time.Time `json:"to" validate:"required,gtfield=From"`
}

type AppointmentResponse struct {
	ID           string    `json:"id"`
	ClientID     string    `json:"clientId"`
	SpecialistID string    `json:"specialistId"`
	ProcedureID  string    `json:"procedureId"`
	StartAt      time.Time `json:"startAt"`
	EndAt        time.Time `json:"endAt"`
	Status       string    `json:"status"`
	Comment      string    `json:"comment,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
}

func toAppointmentResponse(a *domain.Appointment) AppointmentResponse {
	return AppointmentResponse{
		ID:           a.ID,
		ClientID:     a.ClientID,
		SpecialistID: a.SpecialistID,
		ProcedureID:  a.ProcedureID,
		StartAt:      a.StartAt,
		EndAt:        a.EndAt,
		Status:       string(a.Status),
		Comment:      a.Comment,
		CreatedAt:    a.CreatedAt,
	}
}

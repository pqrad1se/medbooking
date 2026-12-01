package domain

import "time"

type AppointmentStatus string

const (
	StatusScheduled AppointmentStatus = "scheduled"
	StatusCompleted AppointmentStatus = "completed"
	StatusCancelled AppointmentStatus = "cancelled"
)

type Appointment struct {
	ID           string            `json:"id"`
	ClientID     string            `json:"clientId"`
	SpecialistID string            `json:"specialistId"`
	ProcedureID  string            `json:"procedureId"`
	StartAt      time.Time         `json:"startAt"`
	EndAt        time.Time         `json:"endAt"`
	Status       AppointmentStatus `json:"status"`
	Comment      string            `json:"comment,omitempty"`
	CreatedAt    time.Time         `json:"createdAt"`
	UpdatedAt    time.Time         `json:"updatedAt"`
}

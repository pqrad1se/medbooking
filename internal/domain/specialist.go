package domain

import "time"

type Specialist struct {
	ID             string    `json:"id"`
	UserID         string    `json:"userId"`
	FullName       string    `json:"fullName"`
	Specialization string    `json:"specialization"`
	Bio            string    `json:"bio,omitempty"`
	IsActive       bool      `json:"isActive"`
	CreatedAt      time.Time `json:"createdAt"`
}

// WorkSchedule — рабочие часы специалиста в один день недели (1 — понедельник, 7 — воскресенье).
// Start и End — смещение от полуночи.
type WorkSchedule struct {
	ID           string
	SpecialistID string
	Weekday      int
	Start        time.Duration
	End          time.Duration
}

package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type Procedure struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	DurationMin int             `json:"durationMin"`
	Price       decimal.Decimal `json:"price"`
	CreatedAt   time.Time       `json:"createdAt"`
}

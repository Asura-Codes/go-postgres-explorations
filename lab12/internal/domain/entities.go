package domain

import (
	"time"

	"github.com/google/uuid"
)

type Courier struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	Name        string    `json:"name"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	Status      string    `json:"status"`
	LastUpdated time.Time `json:"last_updated"`
	Distance    float64   `json:"distance_m"` // metres from the search point
}

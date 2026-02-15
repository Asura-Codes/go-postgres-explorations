package domain

import (
	"time"

	"github.com/google/uuid"
)

type Sensor struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Reading struct {
	Time     time.Time              `json:"time"`
	SensorID uuid.UUID              `json:"sensor_id"`
	TenantID uuid.UUID              `json:"tenant_id"`
	Value    float64                `json:"value"`
	Metadata map[string]interface{} `json:"metadata"`
}

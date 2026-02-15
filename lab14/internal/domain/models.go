package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Tenant represents a single tenant in the system.
type Tenant struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// SensorReading represents a single data point from an IoT sensor.
type SensorReading struct {
	ID          uuid.UUID       `json:"id"`
	TenantID    uuid.UUID       `json:"tenant_id"`
	SensorID    uuid.UUID       `json:"sensor_id"`
	Payload     json.RawMessage `json:"payload"`
	ReadingTime time.Time       `json:"reading_time"`
}

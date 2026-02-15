package service

import (
	"context"
	"lab10/internal/domain"
	"lab10/internal/repository"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type IoTService struct {
	repo *repository.PostgresRepository
}

func NewIoTService(repo *repository.PostgresRepository) *IoTService {
	return &IoTService{repo: repo}
}

func (s *IoTService) RegisterSensor(ctx context.Context, tenantID uuid.UUID, name, sensorType string) (*domain.Sensor, error) {
	sensor := &domain.Sensor{
		ID:       uuid.New(),
		TenantID: tenantID,
		Name:     name,
		Type:     sensorType,
		Status:   "active",
	}
	if err := s.repo.CreateSensor(ctx, sensor); err != nil {
		return nil, err
	}
	return sensor, nil
}

func (s *IoTService) IngestReadings(ctx context.Context, tenantID uuid.UUID, sensorID uuid.UUID, values []float64) (int64, error) {
	var readings []domain.Reading
	baseTime := time.Now()

	for i, v := range values {
		readings = append(readings, domain.Reading{
			Time:     baseTime.Add(time.Duration(i) * time.Second), // one reading per second
			SensorID: sensorID,
			TenantID: tenantID,
			Value:    v,
			Metadata: map[string]interface{}{"source": "simulation"},
		})
	}

	return s.repo.BulkInsertReadings(ctx, tenantID, readings)
}

func (s *IoTService) CountSensors(ctx context.Context, tenantID uuid.UUID) (int, error) {
	return s.repo.CountSensors(ctx, tenantID)
}

func (s *IoTService) OtherClient(ctx context.Context) (string, int, error) {
	return s.repo.OtherClient(ctx)
}

func (s *IoTService) PoolStats() *pgxpool.Stat {
	return s.repo.PoolStats()
}

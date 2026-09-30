package repository

import (
	"context"
	"time"

	"parking-mvp/internal/domain"
)

// ErrNotFound оставлен для обратной совместимости; это та же ошибка, что domain.ErrNotFound
var ErrNotFound = domain.ErrNotFound

// реализация ParkingRepository с использованием PostGIS
type ParkingRepo struct {
	db *DB
}

func NewParkingRepo(db *DB) *ParkingRepo {
	return &ParkingRepo{db: db}
}

func (r *ParkingRepo) Create(ctx context.Context, parking *domain.ParkingZone) error {
	query := `
		INSERT INTO parking_zones (name, address, latitude, longitude, total_spots, free_spots)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query,
		parking.Name, parking.Address,
		parking.Latitude, parking.Longitude,
		parking.TotalSpots, parking.FreeSpots,
	).Scan(&parking.ID, &parking.CreatedAt, &parking.UpdatedAt)
}

func (r *ParkingRepo) GetByID(ctx context.Context, id int64) (*domain.ParkingZone, error) {
	parking := &domain.ParkingZone{}
	query := `
		SELECT id, name, address, latitude, longitude, total_spots, free_spots, created_at, updated_at
		FROM parking_zones WHERE id = $1
	`
	err := r.db.QueryRow(ctx, query, id).Scan(
		&parking.ID, &parking.Name, &parking.Address,
		&parking.Latitude, &parking.Longitude,
		&parking.TotalSpots, &parking.FreeSpots,
		&parking.CreatedAt, &parking.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return parking, nil
}

// GetNearby находит парковки в радиусе radiusKM км от точки (lat, lon)
// Использует PostGIS функцию ST_DWithin с GEOGRAPHY типом
func (r *ParkingRepo) GetNearby(ctx context.Context, lat, lon, radiusKM float64, limit int) ([]*domain.ParkingZone, error) {
	// radius в метрах для PostGIS GEOGRAPHY
	radiusM := radiusKM * 1000

	query := `
		SELECT id, name, address, latitude, longitude, total_spots, free_spots, created_at, updated_at
		FROM parking_zones
		WHERE ST_DWithin(
			geography(ST_MakePoint(longitude, latitude)),
			geography(ST_MakePoint($2, $3)),
			$4
		)
		ORDER BY ST_Distance(
			geography(ST_MakePoint(longitude, latitude)),
			geography(ST_MakePoint($2, $3))
		) ASC
		LIMIT $1
	`

	rows, err := r.db.Query(ctx, query, limit, lon, lat, radiusM)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var parkings []*domain.ParkingZone
	for rows.Next() {
		p := &domain.ParkingZone{}
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Address,
			&p.Latitude, &p.Longitude,
			&p.TotalSpots, &p.FreeSpots,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		parkings = append(parkings, p)
	}
	return parkings, rows.Err()
}

// OccupySpot уменьшает free_spots одним запросом: проверка и запись атомарны,
// поэтому два параллельных заезда не займут одно и то же место
func (r *ParkingRepo) OccupySpot(ctx context.Context, id int64) error {
	query := `UPDATE parking_zones SET free_spots = free_spots - 1, updated_at = $1 WHERE id = $2 AND free_spots > 0`
	n, err := r.db.Exec(ctx, query, time.Now(), id)
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNoAvailableSpots
	}
	return nil
}

// ReleaseSpot увеличивает free_spots, не превышая total_spots
func (r *ParkingRepo) ReleaseSpot(ctx context.Context, id int64) error {
	query := `UPDATE parking_zones SET free_spots = LEAST(free_spots + 1, total_spots), updated_at = $1 WHERE id = $2`
	_, err := r.db.Exec(ctx, query, time.Now(), id)
	return err
}

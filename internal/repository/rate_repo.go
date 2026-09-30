package repository

import (
	"context"
	"time"

	"parking-mvp/internal/domain"
)

// реализация RateRepository
type RateRepo struct {
	db *DB
}

// создание репозитория тарифов
func NewRateRepo(db *DB) *RateRepo {
	return &RateRepo{db: db}
}

// все тарифы парковки
func (r *RateRepo) GetByParkingID(ctx context.Context, parkingID int64) ([]*domain.ParkingRate, error) {
	query := `
		SELECT id, parking_id, rate_type, rate_per_unit, unit, is_active, created_at, updated_at
		FROM parking_rates WHERE parking_id = $1 AND deleted_at IS NULL
	`
	rows, err := r.db.Query(ctx, query, parkingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rates []*domain.ParkingRate
	for rows.Next() {
		rate := &domain.ParkingRate{}
		if err := rows.Scan(&rate.ID, &rate.ParkingID, &rate.RateType, &rate.RatePerUnit, &rate.Unit, &rate.IsActive, &rate.CreatedAt, &rate.UpdatedAt); err != nil {
			return nil, err
		}
		rates = append(rates, rate)
	}
	return rates, rows.Err()
}

// активный тариф по типу
func (r *RateRepo) GetActiveRate(ctx context.Context, parkingID int64, rateType domain.RateType) (*domain.ParkingRate, error) {
	rate := &domain.ParkingRate{}
	query := `
		SELECT id, parking_id, rate_type, rate_per_unit, unit, is_active, created_at, updated_at
		FROM parking_rates WHERE parking_id = $1 AND rate_type = $2 AND is_active = true AND deleted_at IS NULL
		LIMIT 1
	`
	err := r.db.QueryRow(ctx, query, parkingID, rateType).Scan(
		&rate.ID, &rate.ParkingID, &rate.RateType, &rate.RatePerUnit,
		&rate.Unit, &rate.IsActive, &rate.CreatedAt, &rate.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return rate, nil
}

// создание нового тарифа
func (r *RateRepo) Create(ctx context.Context, rate *domain.ParkingRate) error {
	query := `
		INSERT INTO parking_rates (parking_id, rate_type, rate_per_unit, unit, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query,
		rate.ParkingID, rate.RateType, rate.RatePerUnit, rate.Unit, rate.IsActive,
	).Scan(&rate.ID, &rate.CreatedAt, &rate.UpdatedAt)
}

// обновление тарифа
func (r *RateRepo) Update(ctx context.Context, rate *domain.ParkingRate) error {
	query := `
		UPDATE parking_rates 
		SET rate_per_unit = $1, unit = $2, is_active = $3, updated_at = $4 
		WHERE id = $5
	`
	_, err := r.db.Exec(ctx, query, rate.RatePerUnit, rate.Unit, rate.IsActive, time.Now(), rate.ID)
	return err
}

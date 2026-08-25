package repository

import (
	"context"

	"parking-mvp/internal/domain"
)

// PhotoRepo реализует PhotoRepository
type PhotoRepo struct {
	db *DB
}

// NewPhotoRepo создаёт репозиторий фото
func NewPhotoRepo(db *DB) *PhotoRepo {
	return &PhotoRepo{db: db}
}

// Create создаёт запись о фото
func (r *PhotoRepo) Create(ctx context.Context, photo *domain.CameraPhoto) error {
	query := `
		INSERT INTO camera_photos (ticket_id, camera_id, photo_url, captured_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`
	return r.db.QueryRow(ctx, query,
		photo.TicketID, photo.CameraID, photo.PhotoURL, photo.CapturedAt,
	).Scan(&photo.ID, &photo.CreatedAt)
}

// GetByTicketID получает все фото для билета
func (r *PhotoRepo) GetByTicketID(ctx context.Context, ticketID int64) ([]*domain.CameraPhoto, error) {
	query := `
		SELECT id, ticket_id, camera_id, photo_url, captured_at, created_at
		FROM camera_photos WHERE ticket_id = $1 ORDER BY captured_at ASC
	`
	rows, err := r.db.Query(ctx, query, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var photos []*domain.CameraPhoto
	for rows.Next() {
		p := &domain.CameraPhoto{}
		if err := rows.Scan(&p.ID, &p.TicketID, &p.CameraID, &p.PhotoURL, &p.CapturedAt, &p.CreatedAt); err != nil {
			return nil, err
		}
		photos = append(photos, p)
	}
	return photos, rows.Err()
}

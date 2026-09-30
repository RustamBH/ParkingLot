package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"parking-mvp/internal/domain"
)

// EventRepo реализует EventRepository
type EventRepo struct {
	db *DB
}

// NewEventRepo создаёт репозиторий событий
func NewEventRepo(db *DB) *EventRepo {
	return &EventRepo{db: db}
}

// Create создаёт новое событие; Payload должен быть валидным JSON
func (r *EventRepo) Create(ctx context.Context, event *domain.Event) error {
	if !json.Valid(event.Payload) {
		return fmt.Errorf("event payload is not valid JSON")
	}
	query := `
		INSERT INTO events (type, payload)
		VALUES ($1, $2::jsonb)
		RETURNING id, created_at
	`
	return r.db.QueryRow(ctx, query, event.Type, string(event.Payload)).Scan(&event.ID, &event.CreatedAt)
}

// GetByType получает события по типу
func (r *EventRepo) GetByType(ctx context.Context, eventType domain.EventType, limit int) ([]*domain.Event, error) {
	query := `
		SELECT id, type, payload::text, created_at FROM events
		WHERE type = $1 ORDER BY created_at DESC LIMIT $2
	`
	rows, err := r.db.Query(ctx, query, eventType, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*domain.Event
	for rows.Next() {
		e := &domain.Event{}
		var payload string
		if err := rows.Scan(&e.ID, &e.Type, &payload, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.Payload = json.RawMessage(payload)
		events = append(events, e)
	}
	return events, rows.Err()
}

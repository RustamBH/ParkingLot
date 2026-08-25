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

// Create создаёт новое событие
func (r *EventRepo) Create(ctx context.Context, event *domain.Event) error {
	payload, _ := json.Marshal(event.Payload)
	query := `
		INSERT INTO events (type, payload)
		VALUES ($1, $2)
		RETURNING id, created_at
	`
	return r.db.QueryRow(ctx, query, event.Type, payload).Scan(&event.ID, &event.CreatedAt)
}

// GetByType получает события по типу
func (r *EventRepo) GetByType(ctx context.Context, eventType domain.EventType, limit int) ([]*domain.Event, error) {
	query := `
		SELECT id, type, payload, created_at FROM events 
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
		if err := rows.Scan(&e.ID, &e.Type, &e.Payload, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

// CreateEntryEvent создаёт событие заезда и записывает полезную нагрузку
func (r *EventRepo) CreateEntryEvent(ctx context.Context, payload domain.EventPayloadEntry) (*domain.Event, error) {
	event := &domain.Event{
		Type:    domain.EventEntry,
		Payload: fmt.Sprintf("%v", payload),
	}
	eventPayload, _ := json.Marshal(payload)
	query := `
		INSERT INTO events (type, payload)
		VALUES ($1, $2)
		RETURNING id, created_at
	`
	return event, r.db.QueryRow(ctx, query, event.Type, eventPayload).Scan(&event.ID, &event.CreatedAt)
}

// CreateExitEvent создаёт событие выезда
func (r *EventRepo) CreateExitEvent(ctx context.Context, payload domain.EventPayloadExit) (*domain.Event, error) {
	event := &domain.Event{
		Type: domain.EventExit,
	}
	eventPayload, _ := json.Marshal(payload)
	query := `
		INSERT INTO events (type, payload)
		VALUES ($1, $2)
		RETURNING id, created_at
	`
	return event, r.db.QueryRow(ctx, query, event.Type, eventPayload).Scan(&event.ID, &event.CreatedAt)
}

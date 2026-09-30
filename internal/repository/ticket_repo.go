package repository

import (
	"context"
	"time"

	"parking-mvp/internal/domain"
)

// реализация TicketRepository
type TicketRepo struct {
	db *DB
}

// создание репозитория билетов
func NewTicketRepo(db *DB) *TicketRepo {
	return &TicketRepo{db: db}
}

// создание нового билета
func (r *TicketRepo) Create(ctx context.Context, ticket *domain.Ticket) error {
	query := `
		INSERT INTO tickets (number, parking_id, plate_number, entry_time, rate_type, photo_url, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, total_cost, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		ticket.Number, ticket.ParkingID, ticket.PlateNumber,
		ticket.EntryTime, ticket.RateType, ticket.PhotoURL, ticket.IsActive,
	).Scan(&ticket.ID, &ticket.TotalCost, &ticket.CreatedAt, &ticket.UpdatedAt)
	// уникальный индекс гарантирует один активный билет на номер даже при параллельных заездах
	if isUniqueViolation(err, "uniq_tickets_active_plate") {
		return domain.ErrActiveTicketExists
	}
	return err
}

// получение билета по номеру
func (r *TicketRepo) GetByNumber(ctx context.Context, number string) (*domain.Ticket, error) {
	ticket := &domain.Ticket{}
	query := `
		SELECT id, number, parking_id, plate_number, entry_time, exit_time, rate_type, total_cost, is_active, photo_url, created_at, updated_at
		FROM tickets WHERE number = $1
	`
	err := r.db.QueryRow(ctx, query, number).Scan(
		&ticket.ID, &ticket.Number, &ticket.ParkingID, &ticket.PlateNumber,
		&ticket.EntryTime, &ticket.ExitTime, &ticket.RateType, &ticket.TotalCost,
		&ticket.IsActive, &ticket.PhotoURL, &ticket.CreatedAt, &ticket.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return ticket, nil
}

// получение активного билета по номеру авто
func (r *TicketRepo) GetActiveByPlate(ctx context.Context, plateNumber string) (*domain.Ticket, error) {
	ticket := &domain.Ticket{}
	query := `
		SELECT id, number, parking_id, plate_number, entry_time, exit_time, rate_type, total_cost, is_active, photo_url, created_at, updated_at
		FROM tickets WHERE plate_number = $1 AND is_active = true AND exit_time IS NULL
		ORDER BY entry_time DESC LIMIT 1
	`
	err := r.db.QueryRow(ctx, query, plateNumber).Scan(
		&ticket.ID, &ticket.Number, &ticket.ParkingID, &ticket.PlateNumber,
		&ticket.EntryTime, &ticket.ExitTime, &ticket.RateType, &ticket.TotalCost,
		&ticket.IsActive, &ticket.PhotoURL, &ticket.CreatedAt, &ticket.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return ticket, nil
}

// обновление билета  при выезде с парковки (установка времени выезда и общей стоимости)
func (r *TicketRepo) Exit(ctx context.Context, ticketID int64, exitTime time.Time, totalCost float64) error {
	query := `
		UPDATE tickets 
		SET exit_time = $1, total_cost = $2, is_active = false, updated_at = $3 
		WHERE id = $4 AND is_active = true
	`
	n, err := r.db.Exec(ctx, query, exitTime, totalCost, time.Now(), ticketID)
	if err != nil {
		return err
	}
	// билет уже закрыт параллельным запросом — место повторно не освобождаем
	if n == 0 {
		return domain.ErrTicketNotActive
	}
	return nil
}

// получение истории билетов по номеру авто
func (r *TicketRepo) GetHistory(ctx context.Context, plateNumber string, limit, offset int) ([]*domain.Ticket, error) {
	query := `
		SELECT id, number, parking_id, plate_number, entry_time, exit_time, rate_type, total_cost, is_active, photo_url, created_at, updated_at
		FROM tickets WHERE plate_number = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(ctx, query, plateNumber, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickets []*domain.Ticket
	for rows.Next() {
		t := &domain.Ticket{}
		if err := rows.Scan(&t.ID, &t.Number, &t.ParkingID, &t.PlateNumber, &t.EntryTime, &t.ExitTime, &t.RateType, &t.TotalCost, &t.IsActive, &t.PhotoURL, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	return tickets, rows.Err()
}

// обновление URL фото для билета
func (r *TicketRepo) UpdatePhoto(ctx context.Context, ticketID int64, photoURL string) error {
	query := `UPDATE tickets SET photo_url = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, query, photoURL, time.Now(), ticketID)
	return err
}

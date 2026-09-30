package domain

import (
	"context"
	"time"
)

// ParkingRepository определяет интерфейс для работы с парковками
type ParkingRepository interface {
	Create(ctx context.Context, parking *ParkingZone) error
	GetByID(ctx context.Context, id int64) (*ParkingZone, error)
	GetNearby(ctx context.Context, lat, lon, radiusKM float64, limit int) ([]*ParkingZone, error)
	// OccupySpot атомарно занимает одно место; ErrNoAvailableSpots, если мест нет
	OccupySpot(ctx context.Context, id int64) error
	// ReleaseSpot атомарно освобождает одно место (не больше total_spots)
	ReleaseSpot(ctx context.Context, id int64) error
}

// TicketRepository определяет интерфейс для работы с билетами
type TicketRepository interface {
	Create(ctx context.Context, ticket *Ticket) error
	GetByNumber(ctx context.Context, number string) (*Ticket, error)
	GetActiveByPlate(ctx context.Context, plateNumber string) (*Ticket, error)
	// Exit закрывает активный билет; ErrTicketNotActive, если он уже закрыт
	Exit(ctx context.Context, ticketID int64, exitTime time.Time, totalCost float64) error
	GetHistory(ctx context.Context, plateNumber string, limit, offset int) ([]*Ticket, error)
	UpdatePhoto(ctx context.Context, ticketID int64, photoURL string) error
}

// RateRepository определяет интерфейс для работы с тарифами
type RateRepository interface {
	GetByParkingID(ctx context.Context, parkingID int64) ([]*ParkingRate, error)
	GetActiveRate(ctx context.Context, parkingID int64, rateType RateType) (*ParkingRate, error)
	Create(ctx context.Context, rate *ParkingRate) error
	Update(ctx context.Context, rate *ParkingRate) error
}

// EventRepository определяет интерфейс для работы с событиями
type EventRepository interface {
	Create(ctx context.Context, event *Event) error
	GetByType(ctx context.Context, eventType EventType, limit int) ([]*Event, error)
}

// PhotoRepository определяет интерфейс для работы с фото
type PhotoRepository interface {
	Create(ctx context.Context, photo *CameraPhoto) error
	GetByTicketID(ctx context.Context, ticketID int64) ([]*CameraPhoto, error)
}

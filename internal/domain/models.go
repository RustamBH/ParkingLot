package domain

import (
	"encoding/json"
	"time"
)

// RateType определяет тип тарифа
type RateType string

const (
	RateTypeMinute  RateType = "minute"
	RateTypeHourly  RateType = "hourly"
	RateTypeDaily   RateType = "daily"
	RateTypeNightly RateType = "nightly"
)

// зона парковки
type ParkingZone struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Address    string    `json:"address"`
	Latitude   float64   `json:"latitude"`
	Longitude  float64   `json:"longitude"`
	TotalSpots int       `json:"total_spots"`
	FreeSpots  int       `json:"free_spots"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// тариф парковки
type ParkingRate struct {
	ID          int64      `json:"id"`
	ParkingID   int64      `json:"parking_id"`
	RateType    RateType   `json:"rate_type"`
	RatePerUnit float64    `json:"rate_per_unit"`
	Unit        string     `json:"unit"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"-"`
}

// билет на парковке
type Ticket struct {
	ID          int64      `json:"id"`
	Number      string     `json:"number"`
	ParkingID   int64      `json:"parking_id"`
	PlateNumber string     `json:"plate_number"`
	EntryTime   time.Time  `json:"entry_time"`
	ExitTime    *time.Time `json:"exit_time,omitempty"`
	RateType    RateType   `json:"rate_type"`
	TotalCost   float64    `json:"total_cost"`
	IsActive    bool       `json:"is_active"`
	PhotoURL    string     `json:"photo_url"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// фото автомобиля с камеры
type CameraPhoto struct {
	ID         int64     `json:"id"`
	TicketID   int64     `json:"ticket_id"`
	CameraID   string    `json:"camera_id"`
	PhotoURL   string    `json:"photo_url"`
	CapturedAt time.Time `json:"captured_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// событие в системе (для Kafka)
type Event struct {
	ID        int64           `json:"id"`
	Type      EventType       `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
}

// тип события
type EventType string

const (
	EventEntry   EventType = "entry"
	EventExit    EventType = "exit"
	EventPhoto   EventType = "photo"
	EventPayment EventType = "payment"
)

// Полезная нагрузка события заезда
type EventPayloadEntry struct {
	TicketNumber string  `json:"ticket_number"`
	ParkingID    int64   `json:"parking_id"`
	PlateNumber  string  `json:"plate_number"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	CameraID     string  `json:"camera_id"`
	PhotoURL     string  `json:"photo_url"`
}

// Полезная нагрузка события выезда
type EventPayloadExit struct {
	TicketNumber string    `json:"ticket_number"`
	ParkingID    int64     `json:"parking_id"`
	ExitTime     time.Time `json:"exit_time"`
	TotalCost    float64   `json:"total_cost"`
	Duration     int       `json:"duration_minutes"`
}

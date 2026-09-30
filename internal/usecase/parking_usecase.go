package usecase

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"time"

	"parking-mvp/internal/domain"
)

type ParkingUsecaseInterface interface {
	Entry(ctx context.Context, req EntryRequest) (*EntryResponse, error)
	Exit(ctx context.Context, req ExitRequest) (*ExitResponse, error)
	FindNearby(ctx context.Context, req NearbyRequest) (*NearbyResponse, error)
	GetHistory(ctx context.Context, req HistoryRequest) ([]*domain.Ticket, error)
}

// запрос на заезд
type EntryRequest struct {
	ParkingID   int64           `json:"parking_id"`
	PlateNumber string          `json:"plate_number"`
	RateType    domain.RateType `json:"rate_type"`
	CameraID    string          `json:"camera_id"`
	PhotoURL    string          `json:"photo_url"`
}

// ответ на заезд
type EntryResponse struct {
	TicketNumber string    `json:"ticket_number"`
	EntryTime    time.Time `json:"entry_time"`
	ParkingID    int64     `json:"parking_id"`
	PlateNumber  string    `json:"plate_number"`
	RateType     string    `json:"rate_type"`
	PhotoURL     string    `json:"photo_url"`
}

// запрос на выезд
type ExitRequest struct {
	TicketNumber string `json:"ticket_number"`
}

// ответ на выезд
type ExitResponse struct {
	TicketNumber string    `json:"ticket_number"`
	PlateNumber  string    `json:"plate_number"`
	EntryTime    time.Time `json:"entry_time"`
	ExitTime     time.Time `json:"exit_time"`
	DurationMin  int       `json:"duration_min"`
	TotalCost    float64   `json:"total_cost"`
	RateType     string    `json:"rate_type"`
}

// запрос поиска парковок в радиусе N km
type NearbyRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	RadiusKM  float64 `json:"radius_km"`
	Limit     int     `json:"limit"`
}

// ответ с парковками поблизости
type NearbyResponse struct {
	Parkings []*domain.ParkingZone `json:"parkings"`
}

// запрос истории парковок по номеру автомобиля
type HistoryRequest struct {
	PlateNumber string `json:"plate_number"`
	Limit       int    `json:"limit"`
	Offset      int    `json:"offset"`
}

type ParkingUsecase struct {
	parkingRepo domain.ParkingRepository
	ticketRepo  domain.TicketRepository
	rateRepo    domain.RateRepository
	eventRepo   domain.EventRepository
	photoRepo   domain.PhotoRepository
}

// создание нового usecase
func NewParkingUsecase(
	parkingRepo domain.ParkingRepository,
	ticketRepo domain.TicketRepository,
	rateRepo domain.RateRepository,
	eventRepo domain.EventRepository,
	photoRepo domain.PhotoRepository,
) *ParkingUsecase {
	return &ParkingUsecase{
		parkingRepo: parkingRepo,
		ticketRepo:  ticketRepo,
		rateRepo:    rateRepo,
		eventRepo:   eventRepo,
		photoRepo:   photoRepo,
	}
}

// обработка заезда на парковку
func (uc *ParkingUsecase) Entry(ctx context.Context, req EntryRequest) (*EntryResponse, error) {
	if req.RateType == "" {
		req.RateType = domain.RateTypeDaily
	}
	if !req.RateType.Valid() {
		return nil, domain.ErrInvalidRateType
	}

	parking, err := uc.parkingRepo.GetByID(ctx, req.ParkingID)
	if err != nil {
		return nil, fmt.Errorf("get parking %d: %w", req.ParkingID, err)
	}

	// быстрая проверка; окончательно место резервирует атомарный OccupySpot ниже
	if parking.FreeSpots <= 0 {
		return nil, domain.ErrNoAvailableSpots
	}

	existingTicket, err := uc.ticketRepo.GetActiveByPlate(ctx, req.PlateNumber)
	switch {
	case err == nil && existingTicket != nil:
		return nil, fmt.Errorf("%w: %s", domain.ErrActiveTicketExists, existingTicket.Number)
	case err != nil && !errors.Is(err, domain.ErrNotFound):
		return nil, fmt.Errorf("check active ticket: %w", err)
	}

	if err := uc.parkingRepo.OccupySpot(ctx, req.ParkingID); err != nil {
		return nil, fmt.Errorf("occupy spot: %w", err)
	}

	ticketNumber, err := generateTicketNumber()
	if err != nil {
		uc.releaseSpot(ctx, req.ParkingID)
		return nil, err
	}

	ticket := &domain.Ticket{
		Number:      ticketNumber,
		ParkingID:   req.ParkingID,
		PlateNumber: req.PlateNumber,
		EntryTime:   time.Now(),
		RateType:    req.RateType,
		IsActive:    true,
		PhotoURL:    req.PhotoURL,
	}

	if err := uc.ticketRepo.Create(ctx, ticket); err != nil {
		// билет не создан — возвращаем занятое место
		uc.releaseSpot(ctx, req.ParkingID)
		return nil, fmt.Errorf("create ticket: %w", err)
	}

	// не блокируем заезд из-за ошибки события
	uc.saveEvent(ctx, domain.EventEntry, domain.EventPayloadEntry{
		TicketNumber: ticket.Number,
		ParkingID:    req.ParkingID,
		PlateNumber:  req.PlateNumber,
		Latitude:     parking.Latitude,
		Longitude:    parking.Longitude,
		CameraID:     req.CameraID,
		PhotoURL:     req.PhotoURL,
	})

	if req.PhotoURL != "" && req.CameraID != "" {
		photo := &domain.CameraPhoto{
			TicketID:   ticket.ID,
			CameraID:   req.CameraID,
			PhotoURL:   req.PhotoURL,
			CapturedAt: time.Now(),
		}
		if err := uc.photoRepo.Create(ctx, photo); err != nil {
			log.Printf("save camera photo for ticket %s: %v", ticket.Number, err)
		}
	}

	return &EntryResponse{
		TicketNumber: ticket.Number,
		EntryTime:    ticket.EntryTime,
		ParkingID:    ticket.ParkingID,
		PlateNumber:  ticket.PlateNumber,
		RateType:     string(ticket.RateType),
		PhotoURL:     ticket.PhotoURL,
	}, nil
}

// обработка выезда с парковки
func (uc *ParkingUsecase) Exit(ctx context.Context, req ExitRequest) (*ExitResponse, error) {
	ticket, err := uc.ticketRepo.GetByNumber(ctx, req.TicketNumber)
	if err != nil {
		return nil, fmt.Errorf("get ticket %s: %w", req.TicketNumber, err)
	}

	if !ticket.IsActive {
		return nil, domain.ErrTicketNotActive
	}

	rate, err := uc.rateRepo.GetActiveRate(ctx, ticket.ParkingID, ticket.RateType)
	if err != nil {
		return nil, fmt.Errorf("get %s rate: %w", ticket.RateType, err)
	}

	exitTime := time.Now()
	duration := domain.DurationMinutes(ticket.EntryTime, exitTime)
	totalCost := rate.CalculateCost(duration)

	// Exit закрывает только активный билет, поэтому место освобождается ровно один раз
	if err := uc.ticketRepo.Exit(ctx, ticket.ID, exitTime, totalCost); err != nil {
		return nil, fmt.Errorf("exit ticket: %w", err)
	}

	uc.releaseSpot(ctx, ticket.ParkingID)

	// не блокируем выезд из-за ошибки события
	uc.saveEvent(ctx, domain.EventExit, domain.EventPayloadExit{
		TicketNumber: ticket.Number,
		ParkingID:    ticket.ParkingID,
		ExitTime:     exitTime,
		TotalCost:    totalCost,
		Duration:     duration,
	})

	return &ExitResponse{
		TicketNumber: ticket.Number,
		PlateNumber:  ticket.PlateNumber,
		EntryTime:    ticket.EntryTime,
		ExitTime:     exitTime,
		DurationMin:  duration,
		TotalCost:    totalCost,
		RateType:     string(ticket.RateType),
	}, nil
}

// поиск парковки в радиусе
func (uc *ParkingUsecase) FindNearby(ctx context.Context, req NearbyRequest) (*NearbyResponse, error) {
	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.RadiusKM <= 0 {
		req.RadiusKM = 5.0
	}

	parkings, err := uc.parkingRepo.GetNearby(ctx, req.Latitude, req.Longitude, req.RadiusKM, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("find nearby: %w", err)
	}

	return &NearbyResponse{Parkings: parkings}, nil
}

// получение истории билетов
func (uc *ParkingUsecase) GetHistory(ctx context.Context, req HistoryRequest) ([]*domain.Ticket, error) {
	if req.Limit <= 0 {
		req.Limit = 20
	}
	return uc.ticketRepo.GetHistory(ctx, req.PlateNumber, req.Limit, req.Offset)
}

// releaseSpot освобождает место; ошибка только логируется, чтобы не срывать основной сценарий
func (uc *ParkingUsecase) releaseSpot(ctx context.Context, parkingID int64) {
	if err := uc.parkingRepo.ReleaseSpot(ctx, parkingID); err != nil {
		log.Printf("release spot on parking %d: %v", parkingID, err)
	}
}

// saveEvent сохраняет событие с JSON-нагрузкой; ошибка только логируется
func (uc *ParkingUsecase) saveEvent(ctx context.Context, eventType domain.EventType, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("marshal %s event: %v", eventType, err)
		return
	}
	if err := uc.eventRepo.Create(ctx, &domain.Event{Type: eventType, Payload: data}); err != nil {
		log.Printf("save %s event: %v", eventType, err)
	}
}

// генерация уникального номера билета
func generateTicketNumber() (string, error) {
	suffix, err := randomString(6)
	if err != nil {
		return "", fmt.Errorf("generate ticket number: %w", err)
	}
	return fmt.Sprintf("TK-%d-%s", time.Now().UnixMilli(), suffix), nil
}

// randomString возвращает криптостойкую случайную строку из n символов
func randomString(n int) (string, error) {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			return "", err
		}
		b[i] = chars[idx.Int64()]
	}
	return string(b), nil
}

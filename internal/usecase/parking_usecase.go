package usecase

import (
	"context"
	"fmt"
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
	parking, err := uc.parkingRepo.GetByID(ctx, req.ParkingID)
	if err != nil {
		return nil, fmt.Errorf("parking not found: %w", err)
	}

	if parking.FreeSpots <= 0 {
		return nil, fmt.Errorf("no available spots")
	}

	existingTicket, err := uc.ticketRepo.GetActiveByPlate(ctx, req.PlateNumber)
	if err == nil && existingTicket != nil {
		return nil, fmt.Errorf("active ticket already exists: %s", existingTicket.Number)
	}

	ticket := &domain.Ticket{
		Number:      generateTicketNumber(),
		ParkingID:   req.ParkingID,
		PlateNumber: req.PlateNumber,
		EntryTime:   time.Now(),
		RateType:    req.RateType,
		IsActive:    true,
		PhotoURL:    req.PhotoURL,
	}

	if err := uc.ticketRepo.Create(ctx, ticket); err != nil {
		return nil, fmt.Errorf("create ticket: %w", err)
	}

	if err := uc.parkingRepo.UpdateFreeSpots(ctx, req.ParkingID, parking.FreeSpots-1); err != nil {
		return nil, fmt.Errorf("update free spots: %w", err)
	}

	eventPayload := domain.EventPayloadEntry{
		TicketNumber: ticket.Number,
		ParkingID:    req.ParkingID,
		PlateNumber:  req.PlateNumber,
		CameraID:     req.CameraID,
		PhotoURL:     req.PhotoURL,
	}

	if err := uc.eventRepo.Create(ctx, &domain.Event{
		Type:    domain.EventEntry,
		Payload: fmt.Sprintf("%v", eventPayload),
	}); err != nil {
		// не блокируем заезд из-за ошибки события
	}

	if req.PhotoURL != "" && req.CameraID != "" {
		photo := &domain.CameraPhoto{
			TicketID:   ticket.ID,
			CameraID:   req.CameraID,
			PhotoURL:   req.PhotoURL,
			CapturedAt: time.Now(),
		}
		_ = uc.photoRepo.Create(ctx, photo)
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
		return nil, fmt.Errorf("ticket not found: %w", err)
	}

	if !ticket.IsActive {
		return nil, fmt.Errorf("ticket is not active")
	}

	rate, err := uc.rateRepo.GetActiveRate(ctx, ticket.ParkingID, ticket.RateType)
	if err != nil {
		return nil, fmt.Errorf("rate not found: %w", err)
	}

	exitTime := time.Now()
	duration := int(exitTime.Sub(ticket.EntryTime).Minutes())
	totalCost := uc.calculateCost(duration, rate)

	if err := uc.ticketRepo.Exit(ctx, ticket.ID, exitTime, totalCost); err != nil {
		return nil, fmt.Errorf("exit ticket: %w", err)
	}

	parking, err := uc.parkingRepo.GetByID(ctx, ticket.ParkingID)
	if err == nil {
		_ = uc.parkingRepo.UpdateFreeSpots(ctx, ticket.ParkingID, parking.FreeSpots+1)
	}

	eventPayload := domain.EventPayloadExit{
		TicketNumber: ticket.Number,
		ParkingID:    ticket.ParkingID,
		ExitTime:     exitTime,
		TotalCost:    totalCost,
		Duration:     duration,
	}

	if err := uc.eventRepo.Create(ctx, &domain.Event{
		Type:    domain.EventExit,
		Payload: fmt.Sprintf("%v", eventPayload),
	}); err != nil {
		// не блокируем выезд из-за ошибки события
	}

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

// вычисление стоимости парковки
func (uc *ParkingUsecase) calculateCost(durationMin int, rate *domain.ParkingRate) float64 {
	switch rate.RateType {
	case domain.RateTypeMinute:
		return float64(durationMin) * rate.RatePerUnit
	case domain.RateTypeHourly:
		hours := (durationMin + 59) / 60
		return float64(hours) * rate.RatePerUnit
	case domain.RateTypeDaily:
		days := int(durationMin) / (24 * 60)
		if durationMin%(24*60) > 0 {
			days++
		}
		return float64(days) * rate.RatePerUnit
	case domain.RateTypeNightly:
		return rate.RatePerUnit
	default:
		return 0
	}
}

// генерация уникального номера билета
func generateTicketNumber() string {
	return fmt.Sprintf("TK-%d-%s", time.Now().UnixMilli(), randomString(6))
}

func randomString(n int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = chars[time.Now().UnixNano()%int64(len(chars))]
	}
	return string(b)
}

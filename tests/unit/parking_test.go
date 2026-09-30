package unit

import (
	"context"
	"testing"
	"time"

	"parking-mvp/internal/domain"
	"parking-mvp/internal/repository"
	"parking-mvp/internal/usecase"
)

// MockParkingRepo реализует ParkingRepository для тестов
type MockParkingRepo struct {
	parkings  []*domain.ParkingZone
	err       error
	occupyErr error
	occupied  int
	released  int
}

func (m *MockParkingRepo) Create(ctx context.Context, parking *domain.ParkingZone) error {
	return nil
}

func (m *MockParkingRepo) GetByID(ctx context.Context, id int64) (*domain.ParkingZone, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, p := range m.parkings {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *MockParkingRepo) GetNearby(ctx context.Context, lat, lon, radiusKM float64, limit int) ([]*domain.ParkingZone, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.parkings, nil
}

func (m *MockParkingRepo) OccupySpot(ctx context.Context, id int64) error {
	if m.occupyErr != nil {
		return m.occupyErr
	}
	m.occupied++
	return nil
}

func (m *MockParkingRepo) ReleaseSpot(ctx context.Context, id int64) error {
	m.released++
	return nil
}

// MockTicketRepo реализует TicketRepository для тестов
type MockTicketRepo struct {
	err       error
	createErr error
	exitErr   error
	ticket    *domain.Ticket // возвращается из GetByNumber
	active    *domain.Ticket // возвращается из GetActiveByPlate
	created   *domain.Ticket
	exitCost  float64
}

func (m *MockTicketRepo) Create(ctx context.Context, ticket *domain.Ticket) error {
	if m.createErr != nil {
		return m.createErr
	}
	ticket.ID = 1
	ticket.CreatedAt = time.Now()
	m.created = ticket
	return m.err
}

func (m *MockTicketRepo) GetByNumber(ctx context.Context, number string) (*domain.Ticket, error) {
	if m.ticket == nil {
		return nil, domain.ErrNotFound
	}
	return m.ticket, m.err
}

func (m *MockTicketRepo) GetActiveByPlate(ctx context.Context, plateNumber string) (*domain.Ticket, error) {
	if m.active != nil {
		return m.active, nil
	}
	if m.err != nil {
		return nil, m.err
	}
	return nil, domain.ErrNotFound
}

func (m *MockTicketRepo) Exit(ctx context.Context, ticketID int64, exitTime time.Time, totalCost float64) error {
	m.exitCost = totalCost
	if m.exitErr != nil {
		return m.exitErr
	}
	return m.err
}

func (m *MockTicketRepo) GetHistory(ctx context.Context, plateNumber string, limit, offset int) ([]*domain.Ticket, error) {
	return nil, m.err
}

func (m *MockTicketRepo) UpdatePhoto(ctx context.Context, ticketID int64, photoURL string) error {
	return nil
}

// MockRateRepo реализует RateRepository для тестов
type MockRateRepo struct {
	err error
}

func (m *MockRateRepo) GetByParkingID(ctx context.Context, parkingID int64) ([]*domain.ParkingRate, error) {
	return nil, m.err
}

func (m *MockRateRepo) GetActiveRate(ctx context.Context, parkingID int64, rateType domain.RateType) (*domain.ParkingRate, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &domain.ParkingRate{
		ID:          1,
		ParkingID:   parkingID,
		RateType:    rateType,
		RatePerUnit: 10.0,
		Unit:        "rub",
		IsActive:    true,
	}, nil
}

func (m *MockRateRepo) Create(ctx context.Context, rate *domain.ParkingRate) error {
	return m.err
}

func (m *MockRateRepo) Update(ctx context.Context, rate *domain.ParkingRate) error {
	return m.err
}

// MockEventRepo реализует EventRepository для тестов
type MockEventRepo struct {
	err    error
	events []*domain.Event
}

func (m *MockEventRepo) Create(ctx context.Context, event *domain.Event) error {
	event.ID = 1
	m.events = append(m.events, event)
	return m.err
}

func (m *MockEventRepo) GetByType(ctx context.Context, eventType domain.EventType, limit int) ([]*domain.Event, error) {
	return nil, m.err
}

// MockPhotoRepo реализует PhotoRepository для тестов
type MockPhotoRepo struct {
	err error
}

func (m *MockPhotoRepo) Create(ctx context.Context, photo *domain.CameraPhoto) error {
	photo.ID = 1
	return m.err
}

func (m *MockPhotoRepo) GetByTicketID(ctx context.Context, ticketID int64) ([]*domain.CameraPhoto, error) {
	return nil, m.err
}

// TestParkingUsecase_FindNearby проверяет поиск парковок в радиусе
func TestParkingUsecase_FindNearby(t *testing.T) {
	mockParkingRepo := &MockParkingRepo{
		parkings: []*domain.ParkingZone{
			{ID: 1, Name: "Test Parking", Latitude: 55.75, Longitude: 37.61, TotalSpots: 100, FreeSpots: 50},
		},
	}
	mockTicketRepo := &MockTicketRepo{}
	mockRateRepo := &MockRateRepo{}
	mockEventRepo := &MockEventRepo{}
	mockPhotoRepo := &MockPhotoRepo{}

	uc := usecase.NewParkingUsecase(mockParkingRepo, mockTicketRepo, mockRateRepo, mockEventRepo, mockPhotoRepo)

	result, err := uc.FindNearby(context.Background(), usecase.NearbyRequest{
		Latitude:  55.75,
		Longitude: 37.61,
		RadiusKM:  1.0,
		Limit:     10,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result.Parkings) != 1 {
		t.Errorf("expected 1 parking, got %d", len(result.Parkings))
	}

	if result.Parkings[0].Name != "Test Parking" {
		t.Errorf("expected 'Test Parking', got '%s'", result.Parkings[0].Name)
	}
}

// TestParkingUsecase_Entry проверяет заезд на парковку
func TestParkingUsecase_Entry(t *testing.T) {
	mockParkingRepo := &MockParkingRepo{
		parkings: []*domain.ParkingZone{
			{ID: 1, Name: "Test Parking", Latitude: 55.75, Longitude: 37.61, TotalSpots: 100, FreeSpots: 50},
		},
	}
	mockTicketRepo := &MockTicketRepo{}
	mockRateRepo := &MockRateRepo{}
	mockEventRepo := &MockEventRepo{}
	mockPhotoRepo := &MockPhotoRepo{}

	uc := usecase.NewParkingUsecase(mockParkingRepo, mockTicketRepo, mockRateRepo, mockEventRepo, mockPhotoRepo)

	resp, err := uc.Entry(context.Background(), usecase.EntryRequest{
		ParkingID:   1,
		PlateNumber: "А123БВ77",
		RateType:    "daily",
		CameraID:    "cam-001",
		PhotoURL:    "http://example.com/photo.jpg",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if resp.PlateNumber != "А123БВ77" {
		t.Errorf("expected plate 'А123БВ77', got '%s'", resp.PlateNumber)
	}

	if resp.TicketNumber == "" {
		t.Error("expected ticket number to be set")
	}

	if resp.RateType != "daily" {
		t.Errorf("expected rate 'daily', got '%s'", resp.RateType)
	}
}

// TestParkingUsecase_EntryNoSpots проверяет заезд когда нет мест
func TestParkingUsecase_EntryNoSpots(t *testing.T) {
	mockParkingRepo := &MockParkingRepo{
		parkings: []*domain.ParkingZone{
			{ID: 1, Name: "Test Parking", Latitude: 55.75, Longitude: 37.61, TotalSpots: 100, FreeSpots: 0},
		},
	}
	mockTicketRepo := &MockTicketRepo{}
	mockRateRepo := &MockRateRepo{}
	mockEventRepo := &MockEventRepo{}
	mockPhotoRepo := &MockPhotoRepo{}

	uc := usecase.NewParkingUsecase(mockParkingRepo, mockTicketRepo, mockRateRepo, mockEventRepo, mockPhotoRepo)

	_, err := uc.Entry(context.Background(), usecase.EntryRequest{
		ParkingID:   1,
		PlateNumber: "А123БВ77",
		RateType:    "daily",
	})

	if err == nil {
		t.Fatal("expected error for no spots, got nil")
	}

	if err.Error() != "no available spots" {
		t.Errorf("expected 'no available spots', got '%s'", err.Error())
	}
}

// TestParkingUsecase_EntryNotFound проверяет заезд когда парковка не найдена
func TestParkingUsecase_EntryNotFound(t *testing.T) {
	mockParkingRepo := &MockParkingRepo{
		err: repository.ErrNotFound,
	}
	mockTicketRepo := &MockTicketRepo{}
	mockRateRepo := &MockRateRepo{}
	mockEventRepo := &MockEventRepo{}
	mockPhotoRepo := &MockPhotoRepo{}

	uc := usecase.NewParkingUsecase(mockParkingRepo, mockTicketRepo, mockRateRepo, mockEventRepo, mockPhotoRepo)

	_, err := uc.Entry(context.Background(), usecase.EntryRequest{
		ParkingID:   999,
		PlateNumber: "А123БВ77",
		RateType:    "daily",
	})

	if err == nil {
		t.Fatal("expected error for parking not found, got nil")
	}
}

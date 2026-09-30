package unit

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"parking-mvp/internal/domain"
	"parking-mvp/internal/usecase"
)

func newTestParkingRepo(freeSpots int) *MockParkingRepo {
	return &MockParkingRepo{
		parkings: []*domain.ParkingZone{
			{ID: 1, Name: "Test Parking", Latitude: 55.75, Longitude: 37.61, TotalSpots: 100, FreeSpots: freeSpots},
		},
	}
}

func newTestUsecase(p *MockParkingRepo, t *MockTicketRepo, e *MockEventRepo) *usecase.ParkingUsecase {
	return usecase.NewParkingUsecase(p, t, &MockRateRepo{}, e, &MockPhotoRepo{})
}

// TestEntry_OccupiesSpotAndWritesJSONEvent проверяет, что заезд занимает место и пишет событие в JSON
func TestEntry_OccupiesSpotAndWritesJSONEvent(t *testing.T) {
	parkingRepo := newTestParkingRepo(10)
	eventRepo := &MockEventRepo{}
	uc := newTestUsecase(parkingRepo, &MockTicketRepo{}, eventRepo)

	resp, err := uc.Entry(context.Background(), usecase.EntryRequest{ParkingID: 1, PlateNumber: "А123БВ77"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if parkingRepo.occupied != 1 || parkingRepo.released != 0 {
		t.Errorf("expected 1 occupied / 0 released, got %d / %d", parkingRepo.occupied, parkingRepo.released)
	}
	if resp.RateType != string(domain.RateTypeDaily) {
		t.Errorf("expected default rate 'daily', got %q", resp.RateType)
	}

	if len(eventRepo.events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(eventRepo.events))
	}
	var payload domain.EventPayloadEntry
	if err := json.Unmarshal(eventRepo.events[0].Payload, &payload); err != nil {
		t.Fatalf("event payload is not valid JSON: %v (%s)", err, eventRepo.events[0].Payload)
	}
	if payload.TicketNumber != resp.TicketNumber || payload.Latitude != 55.75 {
		t.Errorf("unexpected payload: %+v", payload)
	}
}

// TestEntry_TicketNumbersAreRandom проверяет, что суффикс номера билета не состоит из одного символа
func TestEntry_TicketNumbersAreRandom(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		uc := newTestUsecase(newTestParkingRepo(10), &MockTicketRepo{}, &MockEventRepo{})
		resp, err := uc.Entry(context.Background(), usecase.EntryRequest{ParkingID: 1, PlateNumber: "А123БВ77"})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if seen[resp.TicketNumber] {
			t.Fatalf("duplicate ticket number %s", resp.TicketNumber)
		}
		seen[resp.TicketNumber] = true
	}
}

// TestEntry_SpotTakenConcurrently проверяет случай, когда место заняли между проверкой и резервированием
func TestEntry_SpotTakenConcurrently(t *testing.T) {
	parkingRepo := newTestParkingRepo(1)
	parkingRepo.occupyErr = domain.ErrNoAvailableSpots
	ticketRepo := &MockTicketRepo{}
	uc := newTestUsecase(parkingRepo, ticketRepo, &MockEventRepo{})

	_, err := uc.Entry(context.Background(), usecase.EntryRequest{ParkingID: 1, PlateNumber: "А123БВ77"})
	if !errors.Is(err, domain.ErrNoAvailableSpots) {
		t.Fatalf("expected ErrNoAvailableSpots, got %v", err)
	}
	if ticketRepo.created != nil {
		t.Error("ticket must not be created when no spot was occupied")
	}
}

// TestEntry_ReleasesSpotWhenTicketCreateFails проверяет компенсацию при ошибке создания билета
func TestEntry_ReleasesSpotWhenTicketCreateFails(t *testing.T) {
	parkingRepo := newTestParkingRepo(10)
	ticketRepo := &MockTicketRepo{createErr: domain.ErrActiveTicketExists}
	uc := newTestUsecase(parkingRepo, ticketRepo, &MockEventRepo{})

	_, err := uc.Entry(context.Background(), usecase.EntryRequest{ParkingID: 1, PlateNumber: "А123БВ77"})
	if !errors.Is(err, domain.ErrActiveTicketExists) {
		t.Fatalf("expected ErrActiveTicketExists, got %v", err)
	}
	if parkingRepo.occupied != 1 || parkingRepo.released != 1 {
		t.Errorf("expected occupied spot to be released, got %d / %d", parkingRepo.occupied, parkingRepo.released)
	}
}

// TestEntry_ActiveTicketExists проверяет запрет второго заезда той же машины
func TestEntry_ActiveTicketExists(t *testing.T) {
	parkingRepo := newTestParkingRepo(10)
	ticketRepo := &MockTicketRepo{active: &domain.Ticket{Number: "TK-1"}}
	uc := newTestUsecase(parkingRepo, ticketRepo, &MockEventRepo{})

	_, err := uc.Entry(context.Background(), usecase.EntryRequest{ParkingID: 1, PlateNumber: "А123БВ77"})
	if !errors.Is(err, domain.ErrActiveTicketExists) {
		t.Fatalf("expected ErrActiveTicketExists, got %v", err)
	}
	if parkingRepo.occupied != 0 {
		t.Error("spot must not be occupied")
	}
}

// TestEntry_DBErrorOnActiveCheck проверяет, что ошибка БД не игнорируется
func TestEntry_DBErrorOnActiveCheck(t *testing.T) {
	dbErr := errors.New("connection refused")
	uc := newTestUsecase(newTestParkingRepo(10), &MockTicketRepo{err: dbErr}, &MockEventRepo{})

	_, err := uc.Entry(context.Background(), usecase.EntryRequest{ParkingID: 1, PlateNumber: "А123БВ77"})
	if !errors.Is(err, dbErr) {
		t.Fatalf("expected db error, got %v", err)
	}
}

// TestEntry_InvalidRateType проверяет валидацию типа тарифа
func TestEntry_InvalidRateType(t *testing.T) {
	uc := newTestUsecase(newTestParkingRepo(10), &MockTicketRepo{}, &MockEventRepo{})

	_, err := uc.Entry(context.Background(), usecase.EntryRequest{ParkingID: 1, PlateNumber: "А123БВ77", RateType: "weekly"})
	if !errors.Is(err, domain.ErrInvalidRateType) {
		t.Fatalf("expected ErrInvalidRateType, got %v", err)
	}
}

// TestExit_CalculatesCostAndReleasesSpot проверяет выезд
func TestExit_CalculatesCostAndReleasesSpot(t *testing.T) {
	parkingRepo := newTestParkingRepo(10)
	ticketRepo := &MockTicketRepo{ticket: &domain.Ticket{
		ID: 1, Number: "TK-1", ParkingID: 1, PlateNumber: "А123БВ77",
		EntryTime: time.Now().Add(-90 * time.Minute), RateType: domain.RateTypeHourly, IsActive: true,
	}}
	eventRepo := &MockEventRepo{}
	uc := newTestUsecase(parkingRepo, ticketRepo, eventRepo)

	resp, err := uc.Exit(context.Background(), usecase.ExitRequest{TicketNumber: "TK-1"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// 90 минут по почасовому тарифу 10 = 2 часа = 20
	if resp.TotalCost != 20 || ticketRepo.exitCost != 20 {
		t.Errorf("expected cost 20, got %v (saved %v)", resp.TotalCost, ticketRepo.exitCost)
	}
	if parkingRepo.released != 1 {
		t.Errorf("expected 1 released spot, got %d", parkingRepo.released)
	}
	if len(eventRepo.events) != 1 || !json.Valid(eventRepo.events[0].Payload) {
		t.Error("expected one exit event with JSON payload")
	}
}

// TestExit_AlreadyClosedConcurrently проверяет, что при двойном выезде место не освобождается дважды
func TestExit_AlreadyClosedConcurrently(t *testing.T) {
	parkingRepo := newTestParkingRepo(10)
	ticketRepo := &MockTicketRepo{
		ticket:  &domain.Ticket{ID: 1, Number: "TK-1", ParkingID: 1, RateType: domain.RateTypeDaily, IsActive: true, EntryTime: time.Now()},
		exitErr: domain.ErrTicketNotActive,
	}
	uc := newTestUsecase(parkingRepo, ticketRepo, &MockEventRepo{})

	_, err := uc.Exit(context.Background(), usecase.ExitRequest{TicketNumber: "TK-1"})
	if !errors.Is(err, domain.ErrTicketNotActive) {
		t.Fatalf("expected ErrTicketNotActive, got %v", err)
	}
	if parkingRepo.released != 0 {
		t.Errorf("spot must not be released, got %d", parkingRepo.released)
	}
}

// TestExit_TicketNotFound проверяет выезд по несуществующему билету
func TestExit_TicketNotFound(t *testing.T) {
	uc := newTestUsecase(newTestParkingRepo(10), &MockTicketRepo{}, &MockEventRepo{})

	_, err := uc.Exit(context.Background(), usecase.ExitRequest{TicketNumber: "TK-404"})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

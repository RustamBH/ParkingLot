package unit

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	phttppkg "parking-mvp/internal/delivery/http"
	"parking-mvp/internal/domain"
	"parking-mvp/internal/usecase"
)

// mockUsecase реализует usecase.ParkingUsecaseInterface для тестов
type mockUsecase struct {
	EntryFn   func(ctx context.Context, req usecase.EntryRequest) (*usecase.EntryResponse, error)
	ExitFn    func(ctx context.Context, req usecase.ExitRequest) (*usecase.ExitResponse, error)
	NearbyFn  func(ctx context.Context, req usecase.NearbyRequest) (*usecase.NearbyResponse, error)
	HistoryFn func(ctx context.Context, req usecase.HistoryRequest) ([]*interface{}, error)
}

func (m *mockUsecase) Entry(ctx context.Context, req usecase.EntryRequest) (*usecase.EntryResponse, error) {
	if m.EntryFn != nil {
		return m.EntryFn(ctx, req)
	}
	return &usecase.EntryResponse{
		TicketNumber: "TK-TEST-001",
		EntryTime:    time.Now(),
		ParkingID:    req.ParkingID,
		PlateNumber:  req.PlateNumber,
		RateType:     string(req.RateType),
		PhotoURL:     req.PhotoURL,
	}, nil
}

func (m *mockUsecase) Exit(ctx context.Context, req usecase.ExitRequest) (*usecase.ExitResponse, error) {
	if m.ExitFn != nil {
		return m.ExitFn(ctx, req)
	}
	return &usecase.ExitResponse{
		TicketNumber: req.TicketNumber,
		PlateNumber:  "А123БВ77",
		EntryTime:    time.Now().Add(-2 * time.Hour),
		ExitTime:     time.Now(),
		DurationMin:  120,
		TotalCost:    1000.00,
		RateType:     "daily",
	}, nil
}

func (m *mockUsecase) FindNearby(ctx context.Context, req usecase.NearbyRequest) (*usecase.NearbyResponse, error) {
	if m.NearbyFn != nil {
		return m.NearbyFn(ctx, req)
	}
	return &usecase.NearbyResponse{}, nil
}

func (m *mockUsecase) GetHistory(ctx context.Context, req usecase.HistoryRequest) ([]*domain.Ticket, error) {
	if m.HistoryFn != nil {
		_, _ = m.HistoryFn(ctx, req)
	}
	return nil, nil
}

// TestHealthHandler проверяет health endpoint
func TestHealthHandler(t *testing.T) {
	muc := &mockUsecase{}
	handler := phttppkg.NewHandler(muc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()

	handler.Health(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp["status"] != "ok" {
		t.Errorf("expected status 'ok', got '%s'", resp["status"])
	}
}

// TestEntryHandler проверяет entry endpoint
func TestEntryHandler(t *testing.T) {
	muc := &mockUsecase{}
	handler := phttppkg.NewHandler(muc)

	reqBody := usecase.EntryRequest{
		ParkingID:   1,
		PlateNumber: "А123БВ77",
		RateType:    "daily",
		CameraID:    "cam-001",
		PhotoURL:    "http://example.com/photo.jpg",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/entry", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.Entry(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", w.Code)
	}

	var resp usecase.EntryResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.PlateNumber != "А123БВ77" {
		t.Errorf("expected plate 'А123БВ77', got '%s'", resp.PlateNumber)
	}

	if resp.TicketNumber == "" {
		t.Error("expected ticket number to be set")
	}
}

// TestEntryHandlerInvalidBody проверяет entry с невалидным телом
func TestEntryHandlerInvalidBody(t *testing.T) {
	muc := &mockUsecase{}
	handler := phttppkg.NewHandler(muc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/entry", bytes.NewBuffer([]byte("invalid json")))
	w := httptest.NewRecorder()

	handler.Entry(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

// TestEntryHandlerMissingPlate проверяет entry без номера авто
func TestEntryHandlerMissingPlate(t *testing.T) {
	muc := &mockUsecase{}
	handler := phttppkg.NewHandler(muc)

	reqBody := usecase.EntryRequest{
		ParkingID: 1,
		RateType:  "daily",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/entry", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.Entry(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

// TestExitHandler проверяет exit endpoint
func TestExitHandler(t *testing.T) {
	muc := &mockUsecase{}
	handler := phttppkg.NewHandler(muc)

	reqBody := usecase.ExitRequest{
		TicketNumber: "TK-TEST-001",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/exit", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.Exit(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp usecase.ExitResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.TicketNumber != "TK-TEST-001" {
		t.Errorf("expected ticket 'TK-TEST-001', got '%s'", resp.TicketNumber)
	}

	if resp.TotalCost <= 0 {
		t.Errorf("expected positive cost, got %f", resp.TotalCost)
	}
}

// TestExitHandlerMissingTicket проверяет exit без номера билета
func TestExitHandlerMissingTicket(t *testing.T) {
	muc := &mockUsecase{}
	handler := phttppkg.NewHandler(muc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/exit", bytes.NewBuffer([]byte(`{}`)))
	w := httptest.NewRecorder()

	handler.Exit(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

// TestRootHandler проверяет root endpoint
func TestRootHandler(t *testing.T) {
	muc := &mockUsecase{}
	handler := phttppkg.NewHandler(muc)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	handler.Root(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp["service"] != "parking-mvp" {
		t.Errorf("expected service 'parking-mvp', got '%s'", resp["service"])
	}
}

// TestEntryHandlerError проверяет entry с ошибкой usecase
func TestEntryHandlerError(t *testing.T) {
	muc := &mockUsecase{
		EntryFn: func(ctx context.Context, req usecase.EntryRequest) (*usecase.EntryResponse, error) {
			return nil, assert.AnError
		},
	}
	handler := phttppkg.NewHandler(muc)

	reqBody := usecase.EntryRequest{
		ParkingID:   1,
		PlateNumber: "А123БВ77",
		RateType:    "daily",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/entry", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.Entry(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

// TestExitHandlerError проверяет exit с ошибкой usecase
func TestExitHandlerError(t *testing.T) {
	muc := &mockUsecase{
		ExitFn: func(ctx context.Context, req usecase.ExitRequest) (*usecase.ExitResponse, error) {
			return nil, assert.AnError
		},
	}
	handler := phttppkg.NewHandler(muc)

	reqBody := usecase.ExitRequest{
		TicketNumber: "TK-TEST-001",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/exit", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.Exit(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

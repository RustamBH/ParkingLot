package unit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// TestEntryHandlerError проверяет, что неизвестная ошибка usecase даёт 500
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

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", w.Code)
	}
}

// TestExitHandlerError проверяет, что неизвестная ошибка usecase даёт 500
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

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", w.Code)
	}
}

// TestHandlerErrorMapping проверяет коды ответа для доменных ошибок и корректный JSON ошибки
func TestHandlerErrorMapping(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"not found", fmt.Errorf("get ticket: %w", domain.ErrNotFound), http.StatusNotFound},
		{"ticket not active", domain.ErrTicketNotActive, http.StatusConflict},
		{"no spots", domain.ErrNoAvailableSpots, http.StatusConflict},
		{"active ticket", fmt.Errorf("%w: TK-1", domain.ErrActiveTicketExists), http.StatusConflict},
		{"message with quotes", errors.New(`db said "boom"`), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			muc := &mockUsecase{
				ExitFn: func(ctx context.Context, req usecase.ExitRequest) (*usecase.ExitResponse, error) {
					return nil, tt.err
				},
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/exit", bytes.NewBufferString(`{"ticket_number":"TK-1"}`))
			w := httptest.NewRecorder()

			phttppkg.NewHandler(muc).Exit(w, req)

			assert.Equal(t, tt.want, w.Code)
			assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
			var resp map[string]string
			assert.NoError(t, json.NewDecoder(w.Body).Decode(&resp), "error body must be valid JSON")
			assert.NotEmpty(t, resp["error"])
		})
	}
}

// TestEntryHandlerInvalidRateType проверяет валидацию rate_type
func TestEntryHandlerInvalidRateType(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/entry",
		bytes.NewBufferString(`{"parking_id":1,"plate_number":"А123БВ77","rate_type":"weekly"}`))
	w := httptest.NewRecorder()

	phttppkg.NewHandler(&mockUsecase{}).Entry(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestRoutes проверяет маршрутизацию: неизвестный путь — 404, кривые query-параметры — 400
func TestRoutes(t *testing.T) {
	mux := http.NewServeMux()
	phttppkg.NewHandler(&mockUsecase{}).RegisterRoutes(mux)

	tests := []struct {
		path string
		want int
	}{
		{"/", http.StatusOK},
		{"/unknown", http.StatusNotFound},
		{"/api/v1/parkings/nearby?lat=55.75&lon=37.61", http.StatusOK},
		{"/api/v1/parkings/nearby?lat=55.75&lon=37.61&limit=abc", http.StatusBadRequest},
		{"/api/v1/parkings/nearby?lat=95&lon=37.61", http.StatusBadRequest},
		{"/api/v1/tickets/history?plate=A1&offset=-1", http.StatusBadRequest},
		{"/api/v1/tickets/history?plate=A1", http.StatusOK},
	}

	for _, tt := range tests {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))
		assert.Equal(t, tt.want, w.Code, tt.path)
	}
}

package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"parking-mvp/internal/usecase"
)

type Handler struct {
	usecase usecase.ParkingUsecaseInterface
}

func NewHandler(usecase usecase.ParkingUsecaseInterface) *Handler {
	return &Handler{usecase: usecase}
}

// регистрация ручек
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/parkings/nearby", h.getNearby)
	mux.HandleFunc("GET /api/v1/parkings/{id}", h.getParking)
	mux.HandleFunc("POST /api/v1/tickets/entry", h.Entry)
	mux.HandleFunc("POST /api/v1/tickets/exit", h.Exit)
	mux.HandleFunc("GET /api/v1/tickets/{number}", h.getTicket)
	mux.HandleFunc("GET /api/v1/tickets/history", h.getHistory)
	mux.HandleFunc("GET /api/v1/health", h.Health)
	mux.HandleFunc("GET /", h.Root)
}

// handler для Root
func (h *Handler) Root(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"service": "parking-mvp",
		"version": "1.0.0",
	})
}

// проверка здоровья
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}

// обработка заезда на парковку
func (h *Handler) Entry(w http.ResponseWriter, r *http.Request) {
	var req usecase.EntryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.PlateNumber == "" {
		http.Error(w, `{"error":"plate_number is required"}`, http.StatusBadRequest)
		return
	}

	if req.ParkingID == 0 {
		http.Error(w, `{"error":"parking_id is required"}`, http.StatusBadRequest)
		return
	}

	resp, err := h.usecase.Entry(r.Context(), req)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// обработка выезда с парковки
func (h *Handler) Exit(w http.ResponseWriter, r *http.Request) {
	var req usecase.ExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.TicketNumber == "" {
		http.Error(w, `{"error":"ticket_number is required"}`, http.StatusBadRequest)
		return
	}

	resp, err := h.usecase.Exit(r.Context(), req)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// получить парковки в радиусе
func (h *Handler) getNearby(w http.ResponseWriter, r *http.Request) {
	latStr := r.URL.Query().Get("lat")
	lonStr := r.URL.Query().Get("lon")
	radiusStr := r.URL.Query().Get("radius_km")
	limitStr := r.URL.Query().Get("limit")

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		http.Error(w, `{"error":"invalid lat parameter"}`, http.StatusBadRequest)
		return
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		http.Error(w, `{"error":"invalid lon parameter"}`, http.StatusBadRequest)
		return
	}

	radius := 2.0
	if radiusStr != "" {
		radius, _ = strconv.ParseFloat(radiusStr, 64)
	}

	limit := 10
	if limitStr != "" {
		limit, _ = strconv.Atoi(limitStr)
	}

	resp, err := h.usecase.FindNearby(r.Context(), usecase.NearbyRequest{
		Latitude:  lat,
		Longitude: lon,
		RadiusKM:  radius,
		Limit:     limit,
	})
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// получить парковку по ID
func (h *Handler) getParking(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "parking detail endpoint",
	})
}

// получить билет по номеру
func (h *Handler) getTicket(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "ticket detail endpoint",
	})
}

// получить историю билетов
func (h *Handler) getHistory(w http.ResponseWriter, r *http.Request) {
	plate := r.URL.Query().Get("plate")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	if plate == "" {
		http.Error(w, `{"error":"plate parameter is required"}`, http.StatusBadRequest)
		return
	}

	limit := 20
	if limitStr != "" {
		limit, _ = strconv.Atoi(limitStr)
	}

	offset := 0
	if offsetStr != "" {
		offset, _ = strconv.Atoi(offsetStr)
	}

	tickets, err := h.usecase.GetHistory(r.Context(), usecase.HistoryRequest{
		PlateNumber: plate,
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"tickets": tickets,
		"total":   len(tickets),
	})
}

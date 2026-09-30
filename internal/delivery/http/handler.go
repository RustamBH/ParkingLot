package http

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"parking-mvp/internal/domain"
	"parking-mvp/internal/usecase"
)

const (
	maxNearbyLimit  = 100
	maxHistoryLimit = 100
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
	// {$} — только корень, остальные неизвестные пути получают 404
	mux.HandleFunc("GET /{$}", h.Root)
}

// writeJSON пишет ответ в формате JSON с заданным статусом
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

// writeError пишет ошибку в формате {"error": "..."}
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeUsecaseError выбирает HTTP-статус по доменной ошибке;
// неизвестные ошибки логируются, а клиенту уходит 500 без внутренних деталей
func writeUsecaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrInvalidRateType):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrNoAvailableSpots),
		errors.Is(err, domain.ErrActiveTicketExists),
		errors.Is(err, domain.ErrTicketNotActive):
		writeError(w, http.StatusConflict, err.Error())
	default:
		log.Printf("internal error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

// handler для Root
func (h *Handler) Root(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"service": "parking-mvp",
		"version": "1.0.0",
	})
}

// проверка здоровья
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

// обработка заезда на парковку
func (h *Handler) Entry(w http.ResponseWriter, r *http.Request) {
	var req usecase.EntryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.PlateNumber == "" {
		writeError(w, http.StatusBadRequest, "plate_number is required")
		return
	}

	if req.ParkingID <= 0 {
		writeError(w, http.StatusBadRequest, "parking_id is required")
		return
	}

	if req.RateType != "" && !req.RateType.Valid() {
		writeError(w, http.StatusBadRequest, "rate_type must be one of: minute, hourly, daily, nightly")
		return
	}

	resp, err := h.usecase.Entry(r.Context(), req)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

// обработка выезда с парковки
func (h *Handler) Exit(w http.ResponseWriter, r *http.Request) {
	var req usecase.ExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.TicketNumber == "" {
		writeError(w, http.StatusBadRequest, "ticket_number is required")
		return
	}

	resp, err := h.usecase.Exit(r.Context(), req)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// получить парковки в радиусе
func (h *Handler) getNearby(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	lat, err := strconv.ParseFloat(q.Get("lat"), 64)
	if err != nil || lat < -90 || lat > 90 {
		writeError(w, http.StatusBadRequest, "invalid lat parameter")
		return
	}

	lon, err := strconv.ParseFloat(q.Get("lon"), 64)
	if err != nil || lon < -180 || lon > 180 {
		writeError(w, http.StatusBadRequest, "invalid lon parameter")
		return
	}

	radius := 2.0
	if s := q.Get("radius_km"); s != "" {
		radius, err = strconv.ParseFloat(s, 64)
		if err != nil || radius <= 0 {
			writeError(w, http.StatusBadRequest, "invalid radius_km parameter")
			return
		}
	}

	limit, ok := parseLimit(w, q.Get("limit"), 10, maxNearbyLimit)
	if !ok {
		return
	}

	resp, err := h.usecase.FindNearby(r.Context(), usecase.NearbyRequest{
		Latitude:  lat,
		Longitude: lon,
		RadiusKM:  radius,
		Limit:     limit,
	})
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// получить парковку по ID
func (h *Handler) getParking(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "parking detail endpoint is not implemented")
}

// получить билет по номеру
func (h *Handler) getTicket(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "ticket detail endpoint is not implemented")
}

// получить историю билетов
func (h *Handler) getHistory(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	plate := q.Get("plate")
	if plate == "" {
		writeError(w, http.StatusBadRequest, "plate parameter is required")
		return
	}

	limit, ok := parseLimit(w, q.Get("limit"), 20, maxHistoryLimit)
	if !ok {
		return
	}

	offset := 0
	if s := q.Get("offset"); s != "" {
		var err error
		offset, err = strconv.Atoi(s)
		if err != nil || offset < 0 {
			writeError(w, http.StatusBadRequest, "invalid offset parameter")
			return
		}
	}

	tickets, err := h.usecase.GetHistory(r.Context(), usecase.HistoryRequest{
		PlateNumber: plate,
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"tickets": tickets,
		"total":   len(tickets),
	})
}

// parseLimit разбирает limit: пустое значение — def, больше max — обрезается до max
func parseLimit(w http.ResponseWriter, s string, def, max int) (int, bool) {
	if s == "" {
		return def, true
	}
	limit, err := strconv.Atoi(s)
	if err != nil || limit <= 0 {
		writeError(w, http.StatusBadRequest, "invalid limit parameter")
		return 0, false
	}
	if limit > max {
		limit = max
	}
	return limit, true
}

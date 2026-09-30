package unit

import (
	"testing"
	"time"

	"parking-mvp/internal/domain"
)

// TestCalculateCost проверяет единый расчёт стоимости по всем типам тарифов
func TestCalculateCost(t *testing.T) {
	tests := []struct {
		name     string
		rateType domain.RateType
		rate     float64
		minutes  int
		want     float64
	}{
		{"minute 0", domain.RateTypeMinute, 0.5, 0, 0},
		{"minute 90", domain.RateTypeMinute, 0.5, 90, 45},
		{"hourly exact", domain.RateTypeHourly, 50, 60, 50},
		{"hourly rounds up", domain.RateTypeHourly, 50, 61, 100},
		{"daily 1 min", domain.RateTypeDaily, 500, 1, 500},
		{"daily exact day", domain.RateTypeDaily, 500, 24 * 60, 500},
		{"daily rounds up", domain.RateTypeDaily, 500, 24*60 + 1, 1000},
		{"nightly flat", domain.RateTypeNightly, 300, 600, 300},
		{"negative duration", domain.RateTypeMinute, 1, -5, 0},
		{"unknown type", domain.RateType("weekly"), 100, 60, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rate := &domain.ParkingRate{RateType: tt.rateType, RatePerUnit: tt.rate}
			if got := rate.CalculateCost(tt.minutes); got != tt.want {
				t.Errorf("CalculateCost(%d) = %v, want %v", tt.minutes, got, tt.want)
			}
		})
	}
}

// TestDurationMinutes проверяет вычисление длительности и защиту от отрицательных значений
func TestDurationMinutes(t *testing.T) {
	now := time.Now()
	if got := domain.DurationMinutes(now.Add(-150*time.Second), now); got != 2 {
		t.Errorf("expected 2 minutes, got %d", got)
	}
	if got := domain.DurationMinutes(now, now.Add(-time.Minute)); got != 0 {
		t.Errorf("expected 0 for exit before entry, got %d", got)
	}
}

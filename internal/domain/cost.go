package domain

import "time"

const minutesPerDay = 24 * 60

// Valid проверяет, что тип тарифа известен
func (t RateType) Valid() bool {
	switch t {
	case RateTypeMinute, RateTypeHourly, RateTypeDaily, RateTypeNightly:
		return true
	}
	return false
}

// DurationMinutes возвращает длительность стоянки в полных минутах
func DurationMinutes(entry, exit time.Time) int {
	d := int(exit.Sub(entry).Minutes())
	if d < 0 {
		return 0
	}
	return d
}

// CalculateCost вычисляет стоимость стоянки длительностью durationMin по тарифу.
// Единственное место расчёта стоимости в проекте.
func (r *ParkingRate) CalculateCost(durationMin int) float64 {
	if durationMin < 0 {
		durationMin = 0
	}
	switch r.RateType {
	case RateTypeMinute:
		return float64(durationMin) * r.RatePerUnit
	case RateTypeHourly:
		// неполный час округляется вверх
		hours := (durationMin + 59) / 60
		return float64(hours) * r.RatePerUnit
	case RateTypeDaily:
		// неполные сутки округляются вверх
		days := (durationMin + minutesPerDay - 1) / minutesPerDay
		return float64(days) * r.RatePerUnit
	case RateTypeNightly:
		// фиксированная стоимость за ночь
		return r.RatePerUnit
	default:
		return 0
	}
}

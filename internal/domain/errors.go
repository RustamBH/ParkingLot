package domain

import "errors"

// доменные ошибки, по которым HTTP-слой выбирает код ответа
var (
	ErrNotFound           = errors.New("record not found")
	ErrNoAvailableSpots   = errors.New("no available spots")
	ErrActiveTicketExists = errors.New("active ticket already exists")
	ErrTicketNotActive    = errors.New("ticket is not active")
	ErrInvalidRateType    = errors.New("invalid rate_type")
)

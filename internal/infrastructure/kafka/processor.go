package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"parking-mvp/internal/domain"
)

// EventProcessor обрабатывает события из Kafka
type EventProcessor struct {
	eventRepo   domain.EventRepository
	ticketRepo  domain.TicketRepository
	parkingRepo domain.ParkingRepository
}

// NewEventProcessor создаёт процессор событий
func NewEventProcessor(
	eventRepo domain.EventRepository,
	ticketRepo domain.TicketRepository,
	parkingRepo domain.ParkingRepository,
) *EventProcessor {
	return &EventProcessor{
		eventRepo:   eventRepo,
		ticketRepo:  ticketRepo,
		parkingRepo: parkingRepo,
	}
}

// Start запускает Kafka consumer
func (p *EventProcessor) Start(ctx context.Context, brokers []string, topic string) error {
	// TODO: реализовать полноценного Kafka consumer
	// Для MVP используем простую обёртку
	log.Printf("Starting Kafka consumer for topic: %s, brokers: %v", topic, brokers)
	return nil
}

// ProcessEntryEvent обрабатывает событие заезда
func (p *EventProcessor) ProcessEntryEvent(payload domain.EventPayloadEntry) error {
	log.Printf("Processing entry event for ticket: %s, parking: %d", payload.TicketNumber, payload.ParkingID)

	// Обновим фото если нужно
	if payload.PhotoURL != "" {
		// TODO: обновить фото в билете
	}

	return nil
}

// ProcessExitEvent обрабатывает событие выезда
func (p *EventProcessor) ProcessExitEvent(payload domain.EventPayloadExit) error {
	log.Printf("Processing exit event for ticket: %s, cost: %.2f", payload.TicketNumber, payload.TotalCost)
	return nil
}

// ProcessPhotoEvent обрабатывает событие фото
func (p *EventProcessor) ProcessPhotoEvent(photoURL, cameraID string, ticketNumber string) error {
	log.Printf("Processing photo event: %s", photoURL)
	return nil
}

// PublishEntryEvent публикует событие заезда в Kafka
func PublishEntryEvent(ctx context.Context, brokers []string, topic string, payload domain.EventPayloadEntry) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal entry payload: %w", err)
	}

	// TODO: реализовать публикацию в Kafka
	// Для MVP просто логируем
	log.Printf("Publishing entry event to %s: %s", topic, string(data))
	return nil
}

// PublishExitEvent публикует событие выезда в Kafka
func PublishExitEvent(ctx context.Context, brokers []string, topic string, payload domain.EventPayloadExit) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal exit payload: %w", err)
	}

	// TODO: реализовать публикацию в Kafka
	log.Printf("Publishing exit event to %s: %s", topic, string(data))
	return nil
}

// ProcessEventFromKafka обрабатывает сырое сообщение из Kafka
func ProcessEventFromKafka(msg []byte) error {
	var event struct {
		Type  domain.EventType          `json:"type"`
		Entry *domain.EventPayloadEntry `json:"entry,omitempty"`
		Exit  *domain.EventPayloadExit  `json:"exit,omitempty"`
	}

	if err := json.Unmarshal(msg, &event); err != nil {
		return fmt.Errorf("unmarshal event: %w", err)
	}

	switch event.Type {
	case domain.EventEntry:
		if event.Entry != nil {
			return PublishEntryEvent(context.Background(), []string{"localhost:9092"}, "parking-events", *event.Entry)
		}
	case domain.EventExit:
		if event.Exit != nil {
			return PublishExitEvent(context.Background(), []string{"localhost:9092"}, "parking-events", *event.Exit)
		}
	default:
		log.Printf("Unknown event type: %s", event.Type)
	}

	return nil
}

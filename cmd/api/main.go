package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	phttppkg "parking-mvp/internal/delivery/http"

	"parking-mvp/internal/infrastructure/kafka"
	"parking-mvp/internal/infrastructure/redis"
	"parking-mvp/internal/repository"
	"parking-mvp/internal/usecase"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// Загрузка конфигурации
	dbURL := getEnv("DATABASE_URL", "postgres://parking:secret@localhost:5432/parking?sslmode=disable")
	port := getEnv("PORT", "8080")
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	kafkaBrokers := getEnv("KAFKA_BROKERS", "localhost:9092")

	// Инициализация подключения к PostgreSQL
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Connected to PostgreSQL")

	// Инициализация Redis
	cache := redis.NewCache(redisAddr, "", 0)
	if err := cache.Ping(ctx); err != nil {
		log.Printf("Warning: Redis not available: %v", err)
	} else {
		log.Println("Connected to Redis")
	}

	// Инициализация репозиториев
	db := repository.NewDB(pool)
	parkingRepo := repository.NewParkingRepo(db)
	ticketRepo := repository.NewTicketRepo(db)
	rateRepo := repository.NewRateRepo(db)
	eventRepo := repository.NewEventRepo(db)
	photoRepo := repository.NewPhotoRepo(db)

	// Инициализация usecase
	parkingUsecase := usecase.NewParkingUsecase(parkingRepo, ticketRepo, rateRepo, eventRepo, photoRepo)

	// Инициализация Kafka процессора
	kafkaProcessor := kafka.NewEventProcessor(eventRepo, ticketRepo, parkingRepo)

	// Запуск Kafka consumer в горутине
	go func() {
		if err := kafkaProcessor.Start(ctx, []string{kafkaBrokers}, "parking-events"); err != nil {
			log.Printf("Kafka consumer error: %v", err)
		}
	}()

	// Инициализация HTTP handler
	handler := phttppkg.NewHandler(parkingUsecase)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// Создаём сервер
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Запуск сервера
	go func() {
		log.Printf("Starting HTTP server on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}

// Kafka health check endpoint
func kafkaHealthCheck(brokers []string) error {
	// TODO: реализовать проверку подключения к Kafka
	return nil
}

// getEnv получает переменную окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Example: показать примеры использования API
func printAPIExamples() {
	fmt.Println("\n=== Parking MVP API Examples ===")
	fmt.Println("\n1. Entry (заезд):")
	fmt.Println(`   POST /api/v1/tickets/entry`)
	fmt.Println(`   {`)
	fmt.Println(`     "parking_id": 1,`)
	fmt.Println(`     "plate_number": "А123БВ77",`)
	fmt.Println(`     "rate_type": "daily",`)
	fmt.Println(`     "camera_id": "cam-001",`)
	fmt.Println(`     "photo_url": "http://example.com/photo.jpg"`)
	fmt.Println(`   }`)

	fmt.Println("\n2. Exit (выезд):")
	fmt.Println(`   POST /api/v1/tickets/exit`)
	fmt.Println(`   {`)
	fmt.Println(`     "ticket_number": "TK-1234567890-abc123"`)
	fmt.Println(`   }`)

	fmt.Println("\n3. Nearby (парковки рядом):")
	fmt.Println(`   GET /api/v1/parkings/nearby?lat=55.75&lon=37.61&radius_km=2&limit=10`)

	fmt.Println("\n4. History (история по номеру авто):")
	fmt.Println(`   GET /api/v1/tickets/history?plate=А123БВ77&limit=20&offset=0`)

	fmt.Println("\n5. Health check:")
	fmt.Println(`   GET /api/v1/health`)
	fmt.Println()
}

func init() {
	// Печатаем примеры API при запуске
	printAPIExamples()
}

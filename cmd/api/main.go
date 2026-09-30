package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	phttppkg "parking-mvp/internal/delivery/http"
	"parking-mvp/internal/delivery/web"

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

	// Контекст приложения: отменяется при SIGINT/SIGTERM
	appCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Инициализация подключения к PostgreSQL
	ctx, cancel := context.WithTimeout(appCtx, 10*time.Second)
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
		if err := kafkaProcessor.Start(appCtx, []string{kafkaBrokers}, "parking-events"); err != nil {
			log.Printf("Kafka consumer error: %v", err)
		}
	}()

	// Инициализация HTTP handler
	handler := phttppkg.NewHandler(parkingUsecase)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	web.RegisterRoutes(mux)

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
	<-appCtx.Done()

	log.Println("Shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}

// getEnv получает переменную окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

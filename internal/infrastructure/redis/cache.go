package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// Cache представляет кэш Redis
type Cache struct {
	client *redis.Client
}

// NewCache создаёт новый кэш
func NewCache(addr string, password string, db int) *Cache {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &Cache{client: client}
}

// Client возвращает клиент Redis
func (c *Cache) Client() *redis.Client {
	return c.client
}

// Set устанавливает значение в кэш
func (c *Cache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal value: %w", err)
	}
	return c.client.Set(ctx, key, data, ttl).Err()
}

// Get получает значение из кэша
func (c *Cache) Get(ctx context.Context, key string, target interface{}) error {
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("key not found: %s", key)
		}
		return fmt.Errorf("get value: %w", err)
	}
	return json.Unmarshal(data, target)
}

// Delete удаляет значение из кэша
func (c *Cache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}

// ParkingKey генерирует ключ кэша для парковки
func ParkingKey(id int64) string {
	return fmt.Sprintf("parking:%d", id)
}

// NearbyKey генерирует ключ кэша для парковок рядом
func NearbyKey(lat, lon, radius float64) string {
	return fmt.Sprintf("nearby:%.4f:%.4f:%.1f", lat, lon, radius)
}

// TicketKey генерирует ключ кэша для билета
func TicketKey(number string) string {
	return fmt.Sprintf("ticket:%s", number)
}

// Ping проверяет подключение к Redis
func (c *Cache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

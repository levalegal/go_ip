package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/my-rentesy/geoip-service/pkg/models"
	"github.com/redis/go-redis/v9"
)

// Cache представляет клиент Redis для кеширования
type Cache struct {
	client *redis.Client
	ttl    time.Duration
}

// NewCache создает новый экземпляр кеша
func NewCache(addr, password string, db int, ttlHours int) (*Cache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &Cache{
		client: client,
		ttl:    time.Duration(ttlHours) * time.Hour,
	}, nil
}

// Get получает данные из кеша по IP
func (c *Cache) Get(ctx context.Context, ip string) (*models.GeoIPResponse, error) {
	key := "geoip:" + ip
	data, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil // Не найдено в кеше
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get from cache: %w", err)
	}

	var result models.GeoIPResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cache data: %w", err)
	}

	return &result, nil
}

// Set сохраняет данные в кеш
func (c *Cache) Set(ctx context.Context, ip string, value *models.GeoIPResponse) error {
	key := "geoip:" + ip
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal cache data: %w", err)
	}

	if err := c.client.Set(ctx, key, data, c.ttl).Err(); err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}

	return nil
}

// Delete удаляет данные из кеша
func (c *Cache) Delete(ctx context.Context, ip string) error {
	key := "geoip:" + ip
	return c.client.Del(ctx, key).Err()
}

// Close закрывает соединение с Redis
func (c *Cache) Close() error {
	return c.client.Close()
}

// Ping проверяет соединение с Redis
func (c *Cache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}


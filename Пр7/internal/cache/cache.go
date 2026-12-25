package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	rdb *redis.Client
}

func New(addr string) *Cache {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "", // если пароля нет
		DB:       0,  // индекс базы (по умолчанию 0)
	})
	return &Cache{rdb: rdb}
}

// Set сохраняет значение с TTL.
func (c *Cache) Set(key string, value string, ttl time.Duration) error {
	return c.rdb.Set(context.Background(), key, value, ttl).Err()
}

// Get возвращает значение ключа (redis.Nil, если ключа нет или TTL истёк).
func (c *Cache) Get(key string) (string, error) {
	return c.rdb.Get(context.Background(), key).Result()
}

// TTL возвращает оставшееся время жизни ключа.
func (c *Cache) TTL(key string) (time.Duration, error) {
	return c.rdb.TTL(context.Background(), key).Result()
}

// Del удаляет ключ.
func (c *Cache) Del(key string) error {
	return c.rdb.Del(context.Background(), key).Err()
}

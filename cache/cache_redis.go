package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	ctx    context.Context
	client *redis.Client
}

func NewCache(addr string) *Cache {
	return &Cache{
		ctx: context.Background(),
		client: redis.NewClient(&redis.Options{
			Addr: addr,
			DB:   0,
		}),
	}
}

func (c *Cache) Set(key string, value interface{}, expiration time.Duration) error {
	err := c.client.Set(c.ctx, key, value, expiration).Err()
	if err != nil {
		return err
	}
	return nil
}

func (c *Cache) Get(key string) (string, error) {
	val, err := c.client.Get(c.ctx, key).Result()
	if err != nil {
		return "", err
	}
	return val, nil
}

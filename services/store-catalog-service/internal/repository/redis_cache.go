package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/steax/store-catalog-service/internal/domain"
)

const publishedGamesKey = "steax:catalog:games"

// RedisGameCache кэширует список одобренных игр в Redis (TTL 60s),
// чтобы горячая витрина не ходила в PostgreSQL на каждый запрос.
type RedisGameCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisGameCache(client *redis.Client) *RedisGameCache {
	return &RedisGameCache{client: client, ttl: 60 * time.Second}
}

func (c *RedisGameCache) GetPublished(ctx context.Context) ([]*domain.Game, bool) {
	val, err := c.client.Get(ctx, publishedGamesKey).Result()
	if err != nil {
		return nil, false
	}
	var games []*domain.Game
	if err := json.Unmarshal([]byte(val), &games); err != nil {
		return nil, false
	}
	return games, true
}

func (c *RedisGameCache) SetPublished(ctx context.Context, games []*domain.Game) {
	if games == nil {
		games = []*domain.Game{}
	}
	data, err := json.Marshal(games)
	if err != nil {
		return
	}
	_ = c.client.Set(ctx, publishedGamesKey, data, c.ttl).Err()
}

func (c *RedisGameCache) Invalidate(ctx context.Context) {
	_ = c.client.Del(ctx, publishedGamesKey).Err()
}

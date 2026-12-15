package repository

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const presenceTTL = 60 * time.Second

func presenceKey(userID string) string {
	return "steax:presence:" + userID
}

// RedisPresence хранит онлайн-статус игрока: heartbeat ставит ключ с TTL 60s,
// истечение ключа означает, что игрок офлайн.
type RedisPresence struct {
	client *redis.Client
}

func NewRedisPresence(client *redis.Client) *RedisPresence {
	return &RedisPresence{client: client}
}

func (p *RedisPresence) Heartbeat(ctx context.Context, userID string) error {
	return p.client.Set(ctx, presenceKey(userID), "1", presenceTTL).Err()
}

func (p *RedisPresence) IsOnline(ctx context.Context, userID string) (bool, error) {
	n, err := p.client.Exists(ctx, presenceKey(userID)).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

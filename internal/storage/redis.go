package storage

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	client *redis.Client
}

func NewRedis(addr, password string, db int) *Redis {
	return &Redis{client: redis.NewClient(&redis.Options{
		Addr: addr, Password: password, DB: db,
	})}
}

func (r *Redis) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *Redis) Incr(ctx context.Context, key string, window time.Duration) (int64, error) {
	pipe := r.client.TxPipeline()
	incr := pipe.Incr(ctx, "count:"+key)
	pipe.ExpireNX(ctx, "count:"+key, window)
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, err
	}
	return incr.Val(), nil
}

func (r *Redis) IsBlocked(ctx context.Context, key string) (bool, error) {
	n, err := r.client.Exists(ctx, "block:"+key).Result()
	return n > 0, err
}

func (r *Redis) Block(ctx context.Context, key string, d time.Duration) error {
	return r.client.Set(ctx, "block:"+key, 1, d).Err()
}
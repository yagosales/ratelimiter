package limiter

import (
	"context"
	"time"

	"github.com/yagosales/ratelimiter/internal/storage"
)

type Config struct {
	IPLimit       int            // req/s por IP
	TokenLimit    int            // req/s padrão para tokens sem limite próprio
	TokenLimits   map[string]int // limites específicos por token
	BlockDuration time.Duration
}

type Limiter struct {
	store storage.Storage
	cfg   Config
}

func New(store storage.Storage, cfg Config) *Limiter {
	return &Limiter{store: store, cfg: cfg}
}

// Allow aplica a precedência: se houver token, o limite do token vale e o IP é ignorado.
func (l *Limiter) Allow(ctx context.Context, ip, token string) (bool, error) {
	key, limit := "ip:"+ip, l.cfg.IPLimit
	if token != "" {
		key = "token:" + token
		limit = l.cfg.TokenLimit
		if v, ok := l.cfg.TokenLimits[token]; ok {
			limit = v
		}
	}

	blocked, err := l.store.IsBlocked(ctx, key)
	if err != nil {
		return false, err
	}
	if blocked {
		return false, nil
	}

	count, err := l.store.Incr(ctx, key, time.Second)
	if err != nil {
		return false, err
	}
	if count > int64(limit) {
		if err := l.store.Block(ctx, key, l.cfg.BlockDuration); err != nil {
			return false, err
		}
		return false, nil
	}
	return true, nil
}

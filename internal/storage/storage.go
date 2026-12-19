package storage

import (
	"context"
	"time"
)

// Storage é a Strategy de persistência. Para trocar o Redis por outro
// mecanismo, basta implementar esta interface e injetá-la no main.
type Storage interface {
	// Incr incrementa o contador da chave. O TTL (window) é definido na criação.
	Incr(ctx context.Context, key string, window time.Duration) (int64, error)
	// IsBlocked informa se a chave está bloqueada.
	IsBlocked(ctx context.Context, key string) (bool, error)
	// Block bloqueia a chave pelo tempo informado.
	Block(ctx context.Context, key string, d time.Duration) error
}

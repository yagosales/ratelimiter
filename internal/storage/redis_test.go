package storage

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestRedisIncrAndBlock(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("REDIS_ADDR não definido")
	}
	r, ctx := NewRedis(addr, "", 0), context.Background()
	key := "test:" + time.Now().Format(time.RFC3339Nano)

	for i := int64(1); i <= 3; i++ {
		n, err := r.Incr(ctx, key, time.Second)
		if err != nil || n != i {
			t.Fatalf("incr: n=%d err=%v", n, err)
		}
	}
	if err := r.Block(ctx, key, 200*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if b, _ := r.IsBlocked(ctx, key); !b {
		t.Fatal("deveria estar bloqueado")
	}
	time.Sleep(300 * time.Millisecond)
	if b, _ := r.IsBlocked(ctx, key); b {
		t.Fatal("bloqueio deveria ter expirado")
	}
}
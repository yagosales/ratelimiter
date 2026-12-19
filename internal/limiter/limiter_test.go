package limiter

import (
	"context"
	"testing"
	"time"

	"github.com/yagosales/ratelimiter/internal/storage"
)

func newLimiter() *Limiter {
	return New(storage.NewMemory(), Config{
		IPLimit:       3,
		TokenLimit:    5,
		TokenLimits:   map[string]int{"vip": 10},
		BlockDuration: 300 * time.Millisecond,
	})
}

func TestIPLimitBlocks(t *testing.T) {
	l, ctx := newLimiter(), context.Background()
	for i := 1; i <= 3; i++ {
		if ok, _ := l.Allow(ctx, "1.1.1.1", ""); !ok {
			t.Fatalf("requisição %d deveria passar", i)
		}
	}
	if ok, _ := l.Allow(ctx, "1.1.1.1", ""); ok {
		t.Fatal("4ª requisição deveria ser bloqueada")
	}
}

func TestBlockDurationAndRelease(t *testing.T) {
	l, ctx := newLimiter(), context.Background()
	for i := 0; i < 4; i++ {
		l.Allow(ctx, "2.2.2.2", "")
	}
	time.Sleep(150 * time.Millisecond)
	if ok, _ := l.Allow(ctx, "2.2.2.2", ""); ok {
		t.Fatal("ainda deveria estar bloqueado")
	}
	time.Sleep(400 * time.Millisecond)
	if ok, _ := l.Allow(ctx, "2.2.2.2", ""); !ok {
		t.Fatal("bloqueio deveria ter expirado")
	}
}

func TestTokenOverridesIP(t *testing.T) {
	l, ctx := newLimiter(), context.Background()
	// IP limite = 3, token vip = 10: 10 requisições do mesmo IP com token passam
	for i := 1; i <= 10; i++ {
		if ok, _ := l.Allow(ctx, "3.3.3.3", "vip"); !ok {
			t.Fatalf("requisição %d com token vip deveria passar", i)
		}
	}
	if ok, _ := l.Allow(ctx, "3.3.3.3", "vip"); ok {
		t.Fatal("11ª requisição deveria ser bloqueada")
	}
}

func TestTokenDefaultLimit(t *testing.T) {
	l, ctx := newLimiter(), context.Background()
	for i := 0; i < 5; i++ {
		if ok, _ := l.Allow(ctx, "4.4.4.4", "outro"); !ok {
			t.Fatal("deveria passar até o limite padrão do token")
		}
	}
	if ok, _ := l.Allow(ctx, "4.4.4.4", "outro"); ok {
		t.Fatal("6ª deveria bloquear")
	}
}

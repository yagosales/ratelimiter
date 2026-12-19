package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yagosales/ratelimiter/internal/limiter"
	"github.com/yagosales/ratelimiter/internal/storage"
)

func handler() http.Handler {
	l := limiter.New(storage.NewMemory(), limiter.Config{
		IPLimit:       2,
		TokenLimit:    5,
		TokenLimits:   map[string]int{"vip": 4},
		BlockDuration: time.Minute,
	})
	return RateLimit(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
}

func do(h http.Handler, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "9.9.9.9:1234"
	if token != "" {
		req.Header.Set("API_KEY", token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestIPBlockedReturns429(t *testing.T) {
	h := handler()
	do(h, "")
	do(h, "")
	rec := do(h, "")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("esperado 429, veio %d", rec.Code)
	}
	want := "you have reached the maximum number of requests or actions allowed within a certain time frame"
	if !strings.Contains(rec.Body.String(), want) {
		t.Fatalf("mensagem incorreta: %q", rec.Body.String())
	}
}

func TestTokenPrecedenceOverIP(t *testing.T) {
	h := handler() // IP=2, vip=4
	for i := 1; i <= 4; i++ {
		if rec := do(h, "vip"); rec.Code != http.StatusOK {
			t.Fatalf("req %d com token deveria ser 200, veio %d", i, rec.Code)
		}
	}
	if rec := do(h, "vip"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("5ª deveria ser 429, veio %d", rec.Code)
	}
}

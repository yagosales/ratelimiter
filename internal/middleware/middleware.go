package middleware

import (
	"log"
	"net"
	"net/http"

	"github.com/yagosales/ratelimiter/internal/limiter"
)

const blockedMsg = "you have reached the maximum number of requests or actions allowed within a certain time frame"

func RateLimit(l *limiter.Limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		token := r.Header.Get("API_KEY")

		ok, err := l.Allow(r.Context(), ip, token)
		if err != nil {
			// fail-open: falha no storage não derruba o serviço
			log.Println("rate limiter storage error:", err)
			next.ServeHTTP(w, r)
			return
		}
		if !ok {
			http.Error(w, blockedMsg, http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

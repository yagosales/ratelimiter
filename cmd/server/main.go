package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/yagosales/ratelimiter/internal/config"
	"github.com/yagosales/ratelimiter/internal/limiter"
	"github.com/yagosales/ratelimiter/internal/middleware"
	"github.com/yagosales/ratelimiter/internal/storage"
)

func main() {
	cfg := config.Load()

	// Para trocar a persistência, instancie outra implementação de storage.Storage aqui.
	store := storage.NewRedis(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := store.Ping(ctx); err != nil {
		log.Fatal("redis indisponível: ", err)
	}

	lim := limiter.New(store, limiter.Config{
		IPLimit:       cfg.IPLimit,
		TokenLimit:    cfg.TokenLimit,
		TokenLimits:   cfg.TokenLimits,
		BlockDuration: cfg.BlockDuration,
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})

	log.Println("Servidor ouvindo em :" + cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, middleware.RateLimit(lim, mux)))
}
package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port          string
	IPLimit       int
	TokenLimit    int
	TokenLimits   map[string]int
	BlockDuration time.Duration
	RedisAddr     string
	RedisPassword string
	RedisDB       int
}

func Load() Config {
	return Config{
		Port:          getStr("PORT", "8080"),
		IPLimit:       getInt("IP_LIMIT", 10),
		TokenLimit:    getInt("TOKEN_LIMIT_DEFAULT", 100),
		TokenLimits:   parseTokens(os.Getenv("TOKEN_LIMITS")),
		BlockDuration: time.Duration(getInt("BLOCK_DURATION_SECONDS", 300)) * time.Second,
		RedisAddr:     getStr("REDIS_ADDR", "localhost:6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB:       getInt("REDIS_DB", 0),
	}
}

// TOKEN_LIMITS="abc123:100,xyz:50"
func parseTokens(s string) map[string]int {
	m := map[string]int{}
	for _, p := range strings.Split(s, ",") {
		kv := strings.SplitN(strings.TrimSpace(p), ":", 2)
		if len(kv) != 2 {
			continue
		}
		if n, err := strconv.Atoi(kv[1]); err == nil {
			m[kv[0]] = n
		}
	}
	return m
}

func getStr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DefaultIPLimitRPS   int
	DefaultTokLimitRPS  int
	DefaultIPBlockTTL   time.Duration
	DefaultTokBlockTTL  time.Duration
	HeaderTokenName     string
	RedisAddr           string
	RedisDB             int
	RedisPass           string
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" { return v }
	return def
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	ipRPS, _ := strconv.Atoi(getenv("DEFAULT_IP_LIMIT_RPS", "10"))
	tokRPS, _ := strconv.Atoi(getenv("DEFAULT_TOKEN_LIMIT_RPS", "100"))
	ipTTL, _ := time.ParseDuration(getenv("DEFAULT_IP_BLOCK_TTL", "5m"))
	tokTTL, _ := time.ParseDuration(getenv("DEFAULT_TOKEN_BLOCK_TTL", "1m"))
	redisDB, _ := strconv.Atoi(getenv("REDIS_DB", "0"))
	return &Config{
		DefaultIPLimitRPS:  ipRPS,
		DefaultTokLimitRPS: tokRPS,
		DefaultIPBlockTTL:  ipTTL,
		DefaultTokBlockTTL: tokTTL,
		HeaderTokenName:    getenv("HEADER_TOKEN_NAME", "API_KEY"),
		RedisAddr:          getenv("REDIS_ADDR", "localhost:6379"),
		RedisDB:            redisDB,
		RedisPass:          getenv("REDIS_PASS", ""),
	}, nil
}

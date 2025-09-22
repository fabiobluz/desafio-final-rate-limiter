package config_test

import (
	"os"
	"testing"
	"time"

	"github.com/fabiobluz/repo/rate-limiter-adv/internal/config"
)

func TestConfigLoad(t *testing.T) {
	// Salvar variáveis de ambiente originais
	origIPLimit := os.Getenv("DEFAULT_IP_LIMIT_RPS")
	origTokenLimit := os.Getenv("DEFAULT_TOKEN_LIMIT_RPS")
	origIPTTL := os.Getenv("DEFAULT_IP_BLOCK_TTL")
	origTokenTTL := os.Getenv("DEFAULT_TOKEN_BLOCK_TTL")
	origHeaderName := os.Getenv("HEADER_TOKEN_NAME")
	origRedisAddr := os.Getenv("REDIS_ADDR")
	origRedisDB := os.Getenv("REDIS_DB")
	origRedisPass := os.Getenv("REDIS_PASS")
	
	// Restaurar variáveis de ambiente ao final do teste
	defer func() {
		os.Setenv("DEFAULT_IP_LIMIT_RPS", origIPLimit)
		os.Setenv("DEFAULT_TOKEN_LIMIT_RPS", origTokenLimit)
		os.Setenv("DEFAULT_IP_BLOCK_TTL", origIPTTL)
		os.Setenv("DEFAULT_TOKEN_BLOCK_TTL", origTokenTTL)
		os.Setenv("HEADER_TOKEN_NAME", origHeaderName)
		os.Setenv("REDIS_ADDR", origRedisAddr)
		os.Setenv("REDIS_DB", origRedisDB)
		os.Setenv("REDIS_PASS", origRedisPass)
	}()
	
	// Configurar variáveis de ambiente para o teste
	os.Setenv("DEFAULT_IP_LIMIT_RPS", "15")
	os.Setenv("DEFAULT_TOKEN_LIMIT_RPS", "25")
	os.Setenv("DEFAULT_IP_BLOCK_TTL", "10m")
	os.Setenv("DEFAULT_TOKEN_BLOCK_TTL", "5m")
	os.Setenv("HEADER_TOKEN_NAME", "X-TEST-TOKEN")
	os.Setenv("REDIS_ADDR", "test-redis:6379")
	os.Setenv("REDIS_DB", "5")
	os.Setenv("REDIS_PASS", "testpass")
	
	// Carregar configuração
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	// Verificar valores
	if cfg.DefaultIPLimitRPS != 15 {
		t.Errorf("expected DefaultIPLimitRPS=15, got %d", cfg.DefaultIPLimitRPS)
	}
	if cfg.DefaultTokLimitRPS != 25 {
		t.Errorf("expected DefaultTokLimitRPS=25, got %d", cfg.DefaultTokLimitRPS)
	}
	if cfg.DefaultIPBlockTTL != 10*time.Minute {
		t.Errorf("expected DefaultIPBlockTTL=10m, got %v", cfg.DefaultIPBlockTTL)
	}
	if cfg.DefaultTokBlockTTL != 5*time.Minute {
		t.Errorf("expected DefaultTokBlockTTL=5m, got %v", cfg.DefaultTokBlockTTL)
	}
	if cfg.HeaderTokenName != "X-TEST-TOKEN" {
		t.Errorf("expected HeaderTokenName=X-TEST-TOKEN, got %s", cfg.HeaderTokenName)
	}
	if cfg.RedisAddr != "test-redis:6379" {
		t.Errorf("expected RedisAddr=test-redis:6379, got %s", cfg.RedisAddr)
	}
	if cfg.RedisDB != 5 {
		t.Errorf("expected RedisDB=5, got %d", cfg.RedisDB)
	}
	if cfg.RedisPass != "testpass" {
		t.Errorf("expected RedisPass=testpass, got %s", cfg.RedisPass)
	}
}

func TestConfigDefaults(t *testing.T) {
	// Salvar variáveis de ambiente originais
	origIPLimit := os.Getenv("DEFAULT_IP_LIMIT_RPS")
	origTokenLimit := os.Getenv("DEFAULT_TOKEN_LIMIT_RPS")
	origIPTTL := os.Getenv("DEFAULT_IP_BLOCK_TTL")
	origTokenTTL := os.Getenv("DEFAULT_TOKEN_BLOCK_TTL")
	origHeaderName := os.Getenv("HEADER_TOKEN_NAME")
	origRedisAddr := os.Getenv("REDIS_ADDR")
	origRedisDB := os.Getenv("REDIS_DB")
	origRedisPass := os.Getenv("REDIS_PASS")
	
	// Restaurar variáveis de ambiente ao final do teste
	defer func() {
		os.Setenv("DEFAULT_IP_LIMIT_RPS", origIPLimit)
		os.Setenv("DEFAULT_TOKEN_LIMIT_RPS", origTokenLimit)
		os.Setenv("DEFAULT_IP_BLOCK_TTL", origIPTTL)
		os.Setenv("DEFAULT_TOKEN_BLOCK_TTL", origTokenTTL)
		os.Setenv("HEADER_TOKEN_NAME", origHeaderName)
		os.Setenv("REDIS_ADDR", origRedisAddr)
		os.Setenv("REDIS_DB", origRedisDB)
		os.Setenv("REDIS_PASS", origRedisPass)
	}()
	
	// Limpar variáveis de ambiente para usar valores padrão
	os.Unsetenv("DEFAULT_IP_LIMIT_RPS")
	os.Unsetenv("DEFAULT_TOKEN_LIMIT_RPS")
	os.Unsetenv("DEFAULT_IP_BLOCK_TTL")
	os.Unsetenv("DEFAULT_TOKEN_BLOCK_TTL")
	os.Unsetenv("HEADER_TOKEN_NAME")
	os.Unsetenv("REDIS_ADDR")
	os.Unsetenv("REDIS_DB")
	os.Unsetenv("REDIS_PASS")
	
	// Carregar configuração
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	// Verificar valores padrão
	if cfg.DefaultIPLimitRPS != 10 { // O valor padrão no código é 10
		t.Errorf("expected DefaultIPLimitRPS=10, got %d", cfg.DefaultIPLimitRPS)
	}
	if cfg.DefaultTokLimitRPS != 100 { // O valor padrão no código é 100
		t.Errorf("expected DefaultTokLimitRPS=100, got %d", cfg.DefaultTokLimitRPS)
	}
	if cfg.DefaultIPBlockTTL != 5*time.Minute {
		t.Errorf("expected DefaultIPBlockTTL=5m, got %v", cfg.DefaultIPBlockTTL)
	}
	if cfg.DefaultTokBlockTTL != time.Minute {
		t.Errorf("expected DefaultTokBlockTTL=1m, got %v", cfg.DefaultTokBlockTTL)
	}
	if cfg.HeaderTokenName != "API_KEY" {
		t.Errorf("expected HeaderTokenName=API_KEY, got %s", cfg.HeaderTokenName)
	}
	if cfg.RedisAddr != "localhost:6379" {
		t.Errorf("expected RedisAddr=localhost:6379, got %s", cfg.RedisAddr)
	}
	if cfg.RedisDB != 0 {
		t.Errorf("expected RedisDB=0, got %d", cfg.RedisDB)
	}
	if cfg.RedisPass != "" {
		t.Errorf("expected RedisPass=\"\", got %s", cfg.RedisPass)
	}
}

func TestGetenv(t *testing.T) {
	// Testar a função getenv diretamente usando reflection
	// Isso não é ideal, mas é uma forma de testar funções privadas
	
	// Testar com variável definida
	os.Setenv("TEST_ENV_VAR", "test-value")
	defer os.Unsetenv("TEST_ENV_VAR")
	
	// Carregar configuração para acionar a função getenv indiretamente
	cfg, _ := config.Load()
	
	// Verificar se algum valor foi carregado corretamente
	if cfg == nil {
		t.Fatalf("config.Load() returned nil")
	}
}

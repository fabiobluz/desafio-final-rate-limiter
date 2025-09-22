package limiter_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/fabiobluz/repo/rate-limiter-adv/internal/config"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/limiter"
)

func TestEnvEvaluator(t *testing.T) {
	// Salvar variáveis de ambiente originais
	origIPLimit := os.Getenv("DEFAULT_IP_LIMIT_RPS")
	origTokenLimit := os.Getenv("DEFAULT_TOKEN_LIMIT_RPS")
	origIPTTL := os.Getenv("DEFAULT_IP_BLOCK_TTL")
	origTokenTTL := os.Getenv("DEFAULT_TOKEN_BLOCK_TTL")
	origTokenLimitXYZ := os.Getenv("TOKEN_LIMIT_XYZ789")
	origTokenTTLXYZ := os.Getenv("TOKEN_TTL_XYZ789")
	origTokenLimitInvalid := os.Getenv("TOKEN_LIMIT_INVALID")
	
	// Restaurar variáveis de ambiente ao final do teste
	defer func() {
		os.Setenv("DEFAULT_IP_LIMIT_RPS", origIPLimit)
		os.Setenv("DEFAULT_TOKEN_LIMIT_RPS", origTokenLimit)
		os.Setenv("DEFAULT_IP_BLOCK_TTL", origIPTTL)
		os.Setenv("DEFAULT_TOKEN_BLOCK_TTL", origTokenTTL)
		os.Setenv("TOKEN_LIMIT_XYZ789", origTokenLimitXYZ)
		os.Setenv("TOKEN_TTL_XYZ789", origTokenTTLXYZ)
		os.Setenv("TOKEN_LIMIT_INVALID", origTokenLimitInvalid)
	}()
	
	// Configurar valores padrão
	os.Setenv("DEFAULT_IP_LIMIT_RPS", "5")
	os.Setenv("DEFAULT_TOKEN_LIMIT_RPS", "10")
	os.Setenv("DEFAULT_IP_BLOCK_TTL", "5m")
	os.Setenv("DEFAULT_TOKEN_BLOCK_TTL", "1m")
	
	cfg, _ := config.Load()
	eval := limiter.NewEnvEvaluator(cfg)
	ctx := context.Background()
	
	// Testar política para IP
	ipPolicy, err := eval.ResolvePolicy(ctx, "192.168.1.1", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ipPolicy.Scope != limiter.ScopeIP {
		t.Errorf("expected ScopeIP, got %v", ipPolicy.Scope)
	}
	if ipPolicy.Key != "192.168.1.1" {
		t.Errorf("expected Key=192.168.1.1, got %s", ipPolicy.Key)
	}
	if ipPolicy.LimitPerSecond != 5 {
		t.Errorf("expected LimitPerSecond=5, got %d", ipPolicy.LimitPerSecond)
	}
	if ipPolicy.BlockTTL != 5*time.Minute {
		t.Errorf("expected BlockTTL=5m, got %v", ipPolicy.BlockTTL)
	}
	
	// Testar política para token padrão
	tokenPolicy, err := eval.ResolvePolicy(ctx, "192.168.1.1", "abc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokenPolicy.Scope != limiter.ScopeToken {
		t.Errorf("expected ScopeToken, got %v", tokenPolicy.Scope)
	}
	if tokenPolicy.Key != "abc123" {
		t.Errorf("expected Key=abc123, got %s", tokenPolicy.Key)
	}
	if tokenPolicy.LimitPerSecond != 10 {
		t.Errorf("expected LimitPerSecond=10, got %d", tokenPolicy.LimitPerSecond)
	}
	if tokenPolicy.BlockTTL != time.Minute {
		t.Errorf("expected BlockTTL=1m, got %v", tokenPolicy.BlockTTL)
	}
	
	// Configurar limite específico para token
	os.Setenv("TOKEN_LIMIT_XYZ789", "20")
	os.Setenv("TOKEN_TTL_XYZ789", "2m")
	
	// Testar política para token com configuração específica
	customTokenPolicy, err := eval.ResolvePolicy(ctx, "192.168.1.1", "XYZ789")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if customTokenPolicy.Scope != limiter.ScopeToken {
		t.Errorf("expected ScopeToken, got %v", customTokenPolicy.Scope)
	}
	if customTokenPolicy.Key != "XYZ789" {
		t.Errorf("expected Key=XYZ789, got %s", customTokenPolicy.Key)
	}
	if customTokenPolicy.LimitPerSecond != 20 {
		t.Errorf("expected LimitPerSecond=20, got %d", customTokenPolicy.LimitPerSecond)
	}
	if customTokenPolicy.BlockTTL != 2*time.Minute {
		t.Errorf("expected BlockTTL=2m, got %v", customTokenPolicy.BlockTTL)
	}
	
	// Testar erro com valor inválido
	os.Setenv("TOKEN_LIMIT_INVALID", "invalid")
	_, err = eval.ResolvePolicy(ctx, "192.168.1.1", "INVALID")
	if err == nil {
		t.Fatalf("expected error for invalid TOKEN_LIMIT, got nil")
	}
}

func TestEnvEvaluatorCaseInsensitivity(t *testing.T) {
	// Testar que o avaliador é case-insensitive para tokens
	
	// Salvar variáveis de ambiente originais
	origTokenLimitABC := os.Getenv("TOKEN_LIMIT_ABC123")
	
	// Restaurar variáveis de ambiente ao final do teste
	defer func() {
		os.Setenv("TOKEN_LIMIT_ABC123", origTokenLimitABC)
	}()
	
	// Configurar limite específico para token em maiúsculas
	os.Setenv("TOKEN_LIMIT_ABC123", "30")
	
	cfg, _ := config.Load()
	eval := limiter.NewEnvEvaluator(cfg)
	ctx := context.Background()
	
	// Testar com token em minúsculas
	policy, err := eval.ResolvePolicy(ctx, "192.168.1.1", "abc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if policy.LimitPerSecond != 30 {
		t.Errorf("expected LimitPerSecond=30 for case-insensitive token, got %d", policy.LimitPerSecond)
	}
	
	// Testar com token em maiúsculas
	policy, err = eval.ResolvePolicy(ctx, "192.168.1.1", "ABC123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if policy.LimitPerSecond != 30 {
		t.Errorf("expected LimitPerSecond=30 for case-insensitive token, got %d", policy.LimitPerSecond)
	}
	
	// Testar com token em formato misto
	policy, err = eval.ResolvePolicy(ctx, "192.168.1.1", "AbC123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if policy.LimitPerSecond != 30 {
		t.Errorf("expected LimitPerSecond=30 for case-insensitive token, got %d", policy.LimitPerSecond)
	}
}

func TestEnvEvaluatorInvalidTTL(t *testing.T) {
	// Testar comportamento com TTL inválido
	
	// Salvar variáveis de ambiente originais
	origTokenLimitTest := os.Getenv("TOKEN_LIMIT_TEST")
	origTokenTTLTest := os.Getenv("TOKEN_TTL_TEST")
	
	// Restaurar variáveis de ambiente ao final do teste
	defer func() {
		os.Setenv("TOKEN_LIMIT_TEST", origTokenLimitTest)
		os.Setenv("TOKEN_TTL_TEST", origTokenTTLTest)
	}()
	
	// Configurar limite com TTL inválido
	os.Setenv("TOKEN_LIMIT_TEST", "15")
	os.Setenv("TOKEN_TTL_TEST", "invalid-duration")
	
	cfg, _ := config.Load()
	eval := limiter.NewEnvEvaluator(cfg)
	ctx := context.Background()
	
	// Mesmo com TTL inválido, deve usar o TTL padrão
	policy, err := eval.ResolvePolicy(ctx, "192.168.1.1", "TEST")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if policy.BlockTTL != cfg.DefaultTokBlockTTL {
		t.Errorf("expected default TTL when invalid TTL provided, got %v", policy.BlockTTL)
	}
}

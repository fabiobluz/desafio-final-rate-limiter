package limiter_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fabiobluz/repo/rate-limiter-adv/internal/limiter"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/store"
)

type fakeClock struct{ t time.Time }
func (f *fakeClock) Now() time.Time { return f.t }

func TestTokenBeatsIP(t *testing.T) {
	st := store.NewMemStore()
	clk := &fakeClock{t: time.Now()}
	lim := limiter.NewSlidingWindowLimiter(st, clk)

	eval := &testEval{ip: 1, tok: 2}
	pTok, _ := eval.ResolvePolicy(context.Background(), "1.1.1.1", "abc")
	pIP, _ := eval.ResolvePolicy(context.Background(), "1.1.1.1", "")

	if pTok.LimitPerSecond <= pIP.LimitPerSecond { t.Fatalf("expected token limit > ip limit") }
	allowed, _, _ := lim.Allow(context.Background(), pTok, clk.t)
	if !allowed { t.Fatalf("expected allowed for token") }
}

// Teste para verificar o bloqueio após exceder o limite
func TestLimiterBlockAfterExceedingLimit(t *testing.T) {
	st := store.NewMemStore()
	clk := &fakeClock{t: time.Now()}
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	
	policy := &limiter.Policy{
		Scope: limiter.ScopeIP,
		Key: "192.168.1.1",
		LimitPerSecond: 5,
		BlockTTL: time.Minute,
	}
	
	ctx := context.Background()
	
	// Primeiras 5 requisições devem ser permitidas
	for i := 0; i < 5; i++ {
		allowed, _, err := lim.Allow(ctx, policy, clk.t)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !allowed {
			t.Fatalf("expected request %d to be allowed", i+1)
		}
	}
	
	// A sexta requisição deve ser bloqueada
	allowed, retryAfter, err := lim.Allow(ctx, policy, clk.t)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatalf("expected request to be blocked")
	}
	if retryAfter != time.Minute {
		t.Fatalf("expected retry-after to be 1 minute, got %v", retryAfter)
	}
}

// Teste para verificar a expiração do bloqueio
func TestLimiterBlockExpiration(t *testing.T) {
	memStore := store.NewMemStore()
	now := time.Now()
	memStore.SetNow(now)
	
	clk := &fakeClock{t: now}
	lim := limiter.NewSlidingWindowLimiter(memStore, clk)
	
	policy := &limiter.Policy{
		Scope: limiter.ScopeIP,
		Key: "192.168.1.1",
		LimitPerSecond: 5,
		BlockTTL: time.Minute,
	}
	
	ctx := context.Background()
	
	// Simular um ban diretamente
	err := memStore.SetBan(ctx, "ban:ip:192.168.1.1", time.Minute)
	if err != nil {
		t.Fatalf("failed to set ban: %v", err)
	}
	
	// Verificar que está bloqueado
	allowed, retryAfter, err := lim.Allow(ctx, policy, clk.t)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatalf("expected request to be blocked")
	}
	if retryAfter <= 0 {
		t.Fatalf("expected positive retry-after, got %v", retryAfter)
	}
	
	// Avançar o tempo além do TTL de bloqueio
	futureTime := now.Add(time.Minute + time.Second)
	memStore.SetNow(futureTime)
	clk.t = futureTime
	
	// Agora deve permitir novamente
	allowed, _, err = lim.Allow(ctx, policy, clk.t)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !allowed {
		t.Fatalf("expected request to be allowed after block expiration")
	}
}

// Teste para verificar o comportamento com política nula
func TestLimiterNilPolicy(t *testing.T) {
	st := store.NewMemStore()
	clk := &fakeClock{t: time.Now()}
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	
	ctx := context.Background()
	
	allowed, _, err := lim.Allow(ctx, nil, clk.t)
	if err == nil {
		t.Fatalf("expected error for nil policy, got nil")
	}
	if allowed {
		t.Fatalf("expected request to be blocked for nil policy")
	}
}

// Teste para verificar diferentes escopos (IP vs Token)
func TestLimiterDifferentScopes(t *testing.T) {
	st := store.NewMemStore()
	clk := &fakeClock{t: time.Now()}
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	
	ipPolicy := &limiter.Policy{
		Scope: limiter.ScopeIP,
		Key: "192.168.1.1",
		LimitPerSecond: 5,
		BlockTTL: time.Minute,
	}
	
	tokenPolicy := &limiter.Policy{
		Scope: limiter.ScopeToken,
		Key: "abc123",
		LimitPerSecond: 10,
		BlockTTL: time.Minute,
	}
	
	ctx := context.Background()
	
	// Exceder o limite para IP
	for i := 0; i < 6; i++ {
		lim.Allow(ctx, ipPolicy, clk.t)
	}
	
	// IP deve estar bloqueado, mas token não
	ipAllowed, _, _ := lim.Allow(ctx, ipPolicy, clk.t)
	tokenAllowed, _, _ := lim.Allow(ctx, tokenPolicy, clk.t)
	
	if ipAllowed {
		t.Fatalf("expected IP to be blocked")
	}
	if !tokenAllowed {
		t.Fatalf("expected token to be allowed (different scope)")
	}
}

// Mock de Store que retorna erros
type mockErrorStore struct{}

func (m *mockErrorStore) IncrAndGetWindow(_ context.Context, _ string, _ time.Time, _ time.Duration) (int64, error) {
	return 0, errors.New("mock error")
}

func (m *mockErrorStore) GetBanTTL(_ context.Context, _ string) (time.Duration, error) {
	return 0, errors.New("mock error")
}

func (m *mockErrorStore) SetBan(_ context.Context, _ string, _ time.Duration) error {
	return errors.New("mock error")
}

func (m *mockErrorStore) Close() error {
	return nil
}

// Teste para verificar o tratamento de erros
func TestLimiterErrorHandling(t *testing.T) {
	mockStore := &mockErrorStore{}
	clk := &fakeClock{t: time.Now()}
	lim := limiter.NewSlidingWindowLimiter(mockStore, clk)
	
	policy := &limiter.Policy{
		Scope: limiter.ScopeIP,
		Key: "192.168.1.1",
		LimitPerSecond: 5,
		BlockTTL: time.Minute,
	}
	
	ctx := context.Background()
	
	_, _, err := lim.Allow(ctx, policy, clk.t)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

// Teste para verificar a janela deslizante
func TestLimiterSlidingWindow(t *testing.T) {
	st := store.NewMemStore()
	clk := &fakeClock{t: time.Now()}
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	
	policy := &limiter.Policy{
		Scope: limiter.ScopeIP,
		Key: "192.168.1.1",
		LimitPerSecond: 5,
		BlockTTL: time.Minute,
	}
	
	ctx := context.Background()
	
	// Fazer 5 requisições no tempo atual
	for i := 0; i < 5; i++ {
		allowed, _, _ := lim.Allow(ctx, policy, clk.t)
		if !allowed {
			t.Fatalf("expected request %d to be allowed", i+1)
		}
	}
	
	// Avançar o tempo em 1 segundo
	clk.t = clk.t.Add(time.Second)
	
	// Deve permitir mais requisições no novo segundo
	allowed, _, _ := lim.Allow(ctx, policy, clk.t)
	if !allowed {
		t.Fatalf("expected request to be allowed in new time window")
	}
}

type testEval struct{ ip, tok int }
func (e *testEval) ResolvePolicy(_ context.Context, ip, token string) (*limiter.Policy, error) {
	if token != "" { return &limiter.Policy{Scope: limiter.ScopeToken, Key: token, LimitPerSecond: e.tok, BlockTTL: time.Second}, nil }
	return &limiter.Policy{Scope: limiter.ScopeIP, Key: ip, LimitPerSecond: e.ip, BlockTTL: time.Second}, nil
}
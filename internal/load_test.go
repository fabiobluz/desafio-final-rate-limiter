package internal_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/fabiobluz/repo/rate-limiter-adv/internal/clock"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/config"
	mw "github.com/fabiobluz/repo/rate-limiter-adv/internal/http/middleware"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/limiter"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/store"
)

func TestConcurrentRequests(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}
	
	// Configurar o sistema com limites maiores para o teste de carga
	cfg := &config.Config{
		DefaultIPLimitRPS:  100,
		DefaultTokLimitRPS: 200,
		DefaultIPBlockTTL:  time.Minute,
		DefaultTokBlockTTL: time.Minute,
		HeaderTokenName:    "API_KEY",
	}
	
	st := store.NewMemStore()
	clk := clock.System()
	eval := limiter.NewEnvEvaluator(cfg)
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	
	middleware := mw.New(mw.Options{
		HeaderName: cfg.HeaderTokenName,
		Evaluator:  eval,
		Limiter:    lim,
	})
	
	// Handler que sempre retorna 200 OK
	handler := middleware.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	
	// Executar requisições concorrentes
	const numGoroutines = 50
	const requestsPerGoroutine = 10
	
	var wg sync.WaitGroup
	results := make(chan int, numGoroutines*requestsPerGoroutine)
	
	startTime := time.Now()
	
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			
			for j := 0; j < requestsPerGoroutine; j++ {
				req := httptest.NewRequest("GET", "/", nil)
				req.Header.Set(cfg.HeaderTokenName, "token-"+string(rune('A'+id%26)))
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, req)
				
				results <- w.Code
			}
		}(i)
	}
	
	wg.Wait()
	close(results)
	
	// Analisar resultados
	var ok, tooMany, other int
	for code := range results {
		switch code {
		case http.StatusOK:
			ok++
		case http.StatusTooManyRequests:
			tooMany++
		default:
			other++
		}
	}
	
	duration := time.Since(startTime)
	
	t.Logf("Load test completed in %v", duration)
	t.Logf("Requests: %d OK, %d Too Many Requests, %d Other", ok, tooMany, other)
	
	// Verificar que alguns requests foram bem-sucedidos e alguns foram limitados
	if ok == 0 {
		t.Errorf("expected some successful requests, got none")
	}
	if other > 0 {
		t.Errorf("unexpected response codes: %d", other)
	}
}

func TestHighConcurrencyWithSingleIP(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}
	
	// Configurar o sistema
	cfg := &config.Config{
		DefaultIPLimitRPS:  20,
		DefaultTokLimitRPS: 50,
		DefaultIPBlockTTL:  time.Minute,
		DefaultTokBlockTTL: time.Minute,
		HeaderTokenName:    "API_KEY",
	}
	
	st := store.NewMemStore()
	clk := clock.System()
	eval := limiter.NewEnvEvaluator(cfg)
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	
	middleware := mw.New(mw.Options{
		HeaderName: cfg.HeaderTokenName,
		Evaluator:  eval,
		Limiter:    lim,
	})
	
	// Handler que sempre retorna 200 OK
	handler := middleware.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	
	// Executar muitas requisições concorrentes com o mesmo IP
	const numGoroutines = 100
	const requestsPerGoroutine = 5
	
	var wg sync.WaitGroup
	results := make(chan int, numGoroutines*requestsPerGoroutine)
	
	startTime := time.Now()
	
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			
			for j := 0; j < requestsPerGoroutine; j++ {
				req := httptest.NewRequest("GET", "/", nil)
				req.RemoteAddr = "192.168.1.1:12345" // Mesmo IP para todas as requisições
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, req)
				
				results <- w.Code
			}
		}()
	}
	
	wg.Wait()
	close(results)
	
	// Analisar resultados
	var ok, tooMany, other int
	for code := range results {
		switch code {
		case http.StatusOK:
			ok++
		case http.StatusTooManyRequests:
			tooMany++
		default:
			other++
		}
	}
	
	duration := time.Since(startTime)
	
	t.Logf("High concurrency test completed in %v", duration)
	t.Logf("Requests: %d OK, %d Too Many Requests, %d Other", ok, tooMany, other)
	
	// Verificar que o número de requisições bem-sucedidas é aproximadamente o limite
	if ok < cfg.DefaultIPLimitRPS-5 || ok > cfg.DefaultIPLimitRPS+5 {
		t.Errorf("expected around %d successful requests, got %d", cfg.DefaultIPLimitRPS, ok)
	}
	
	// Verificar que houve requisições bloqueadas
	if tooMany == 0 {
		t.Errorf("expected some rate-limited requests, got none")
	}
	
	// Verificar que não houve outros códigos de resposta
	if other > 0 {
		t.Errorf("unexpected response codes: %d", other)
	}
}

func BenchmarkRateLimiter(b *testing.B) {
	// Configurar o sistema
	cfg := &config.Config{
		DefaultIPLimitRPS:  1000, // Limite alto para o benchmark
		DefaultTokLimitRPS: 1000,
		DefaultIPBlockTTL:  time.Minute,
		DefaultTokBlockTTL: time.Minute,
		HeaderTokenName:    "API_KEY",
	}
	
	st := store.NewMemStore()
	clk := clock.System()
	eval := limiter.NewEnvEvaluator(cfg)
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	
	middleware := mw.New(mw.Options{
		HeaderName: cfg.HeaderTokenName,
		Evaluator:  eval,
		Limiter:    lim,
	})
	
	// Handler que sempre retorna 200 OK
	handler := middleware.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	
	// Preparar request para benchmark
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set(cfg.HeaderTokenName, "benchmark-token")
	
	// Executar benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
	}
}

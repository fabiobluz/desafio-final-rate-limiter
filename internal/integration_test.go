package internal_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/fabiobluz/repo/rate-limiter-adv/internal/clock"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/config"
	mw "github.com/fabiobluz/repo/rate-limiter-adv/internal/http/middleware"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/limiter"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/store"
)

func TestCompleteIntegration(t *testing.T) {
	// Configurar o sistema completo
	cfg := &config.Config{
		DefaultIPLimitRPS:  5,
		DefaultTokLimitRPS: 10,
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
	
	// Testar limite por IP
	for i := 0; i < cfg.DefaultIPLimitRPS; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK for request %d, got %d", i+1, w.Code)
		}
	}
	
	// A próxima requisição deve ser bloqueada
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 Too Many Requests, got %d", w.Code)
	}
	
	// Testar limite por token
	token := "test-token"
	for i := 0; i < cfg.DefaultTokLimitRPS; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set(cfg.HeaderTokenName, token)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK for token request %d, got %d", i+1, w.Code)
		}
	}
	
	// A próxima requisição com o mesmo token deve ser bloqueada
	req = httptest.NewRequest("GET", "/", nil)
	req.Header.Set(cfg.HeaderTokenName, token)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 Too Many Requests for token, got %d", w.Code)
	}
}

func TestIntegrationWithRedisStore(t *testing.T) {
	// Pular o teste se não estiver em modo de integração
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	
	// Configurar o sistema com Redis
	cfg := &config.Config{
		DefaultIPLimitRPS:  5,
		DefaultTokLimitRPS: 10,
		DefaultIPBlockTTL:  time.Minute,
		DefaultTokBlockTTL: time.Minute,
		HeaderTokenName:    "API_KEY",
		RedisAddr:          "localhost:6379",
		RedisDB:            0,
	}
	
	// Tentar conectar ao Redis
	st := store.NewRedisStore(cfg.RedisAddr, cfg.RedisDB, cfg.RedisPass)
	defer st.Close()
	
	clk := clock.System()
	eval := limiter.NewEnvEvaluator(cfg)
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	
	middleware := mw.New(mw.Options{
		HeaderName: cfg.HeaderTokenName,
		Evaluator:  eval,
		Limiter:    lim,
		Logger:     nil,
	})
	
	// Handler que sempre retorna 200 OK
	handler := middleware.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	
	// Testar limite por IP com Redis
	for i := 0; i < cfg.DefaultIPLimitRPS; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK for request %d with Redis, got %d", i+1, w.Code)
		}
	}
	
	// A próxima requisição deve ser bloqueada
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 Too Many Requests with Redis, got %d", w.Code)
	}
}

func TestIntegrationWithDifferentTokens(t *testing.T) {
	// Configurar o sistema
	cfg := &config.Config{
		DefaultIPLimitRPS:  5,
		DefaultTokLimitRPS: 10,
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
	
	// Testar com diferentes tokens
	tokens := []string{"token1", "token2", "token3"}
	
	for _, token := range tokens {
		// Cada token deve permitir até o limite
		for i := 0; i < cfg.DefaultTokLimitRPS; i++ {
			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set(cfg.HeaderTokenName, token)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			
			if w.Code != http.StatusOK {
				t.Fatalf("expected 200 OK for token %s request %d, got %d", token, i+1, w.Code)
			}
		}
		
		// A próxima requisição para este token deve ser bloqueada
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set(cfg.HeaderTokenName, token)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		
		if w.Code != http.StatusTooManyRequests {
			t.Fatalf("expected 429 Too Many Requests for token %s, got %d", token, w.Code)
		}
	}
}

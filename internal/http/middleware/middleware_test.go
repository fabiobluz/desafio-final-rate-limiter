package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/fabiobluz/repo/rate-limiter-adv/internal/limiter"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/store"
)

type fixedClock struct{}
func (fixedClock) Now() time.Time { return time.Unix(1,0) }

type eval struct{}
func (eval) ResolvePolicy(_ context.Context, ip, token string) (*limiter.Policy, error) {
	if token != "" { return &limiter.Policy{Scope: limiter.ScopeToken, Key: token, LimitPerSecond: 1, BlockTTL: time.Second}, nil }
	return &limiter.Policy{Scope: limiter.ScopeIP, Key: ip, LimitPerSecond: 1, BlockTTL: time.Second}, nil
}

func TestMiddleware429(t *testing.T) {
	st := store.NewMemStore()
	clk := fixedClock{}
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	mw := New(Options{HeaderName: "API_KEY", Evaluator: eval{}, Limiter: lim})

	h := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){ w.WriteHeader(200) }))

	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 { t.Fatalf("first should pass") }

	w2 := httptest.NewRecorder() // same second -> exceed
	h.ServeHTTP(w2, r)
	if w2.Code != 429 { t.Fatalf("expected 429, got %d", w2.Code) }
	if body := w2.Body.String(); body != "you have reached the maximum number of requests or actions allowed within a certain time frame" {
		t.Fatalf("unexpected body: %q", body)
	}
}

// Teste para verificar a extração correta do IP a partir do cabeçalho X-Forwarded-For
func TestMiddlewareIPExtractionXFF(t *testing.T) {
	st := store.NewMemStore()
	clk := fixedClock{}
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	mw := New(Options{HeaderName: "API_KEY", Evaluator: eval{}, Limiter: lim})

	h := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){ w.WriteHeader(200) }))

	// Primeira requisição com X-Forwarded-For
	r1 := httptest.NewRequest("GET", "/", nil)
	r1.Header.Set("X-Forwarded-For", "192.168.1.1, 10.0.0.1")
	w1 := httptest.NewRecorder()
	h.ServeHTTP(w1, r1)
	if w1.Code != 200 { t.Fatalf("first request should pass") }

	// Segunda requisição com o mesmo IP no X-Forwarded-For deve ser bloqueada
	r2 := httptest.NewRequest("GET", "/", nil)
	r2.Header.Set("X-Forwarded-For", "192.168.1.1, 10.0.0.2")
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, r2)
	if w2.Code != 429 { t.Fatalf("expected 429 for same IP, got %d", w2.Code) }

	// Requisição com IP diferente deve passar
	r3 := httptest.NewRequest("GET", "/", nil)
	r3.Header.Set("X-Forwarded-For", "192.168.1.2, 10.0.0.1")
	w3 := httptest.NewRecorder()
	h.ServeHTTP(w3, r3)
	if w3.Code != 200 { t.Fatalf("request with different IP should pass, got %d", w3.Code) }
}

// Teste para verificar a extração correta do IP a partir do RemoteAddr
func TestMiddlewareIPExtractionRemoteAddr(t *testing.T) {
	st := store.NewMemStore()
	clk := fixedClock{}
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	mw := New(Options{HeaderName: "API_KEY", Evaluator: eval{}, Limiter: lim})

	h := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){ w.WriteHeader(200) }))

	// Primeira requisição com RemoteAddr
	r1 := httptest.NewRequest("GET", "/", nil)
	r1.RemoteAddr = "192.168.1.1:12345"
	w1 := httptest.NewRecorder()
	h.ServeHTTP(w1, r1)
	if w1.Code != 200 { t.Fatalf("first request should pass") }

	// Segunda requisição com o mesmo IP no RemoteAddr deve ser bloqueada
	r2 := httptest.NewRequest("GET", "/", nil)
	r2.RemoteAddr = "192.168.1.1:54321"
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, r2)
	if w2.Code != 429 { t.Fatalf("expected 429 for same IP, got %d", w2.Code) }

	// Requisição com IP diferente deve passar
	r3 := httptest.NewRequest("GET", "/", nil)
	r3.RemoteAddr = "192.168.1.2:12345"
	w3 := httptest.NewRecorder()
	h.ServeHTTP(w3, r3)
	if w3.Code != 200 { t.Fatalf("request with different IP should pass, got %d", w3.Code) }
}

// Teste para verificar o comportamento com diferentes tokens
func TestMiddlewareTokens(t *testing.T) {
	st := store.NewMemStore()
	clk := fixedClock{}
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	mw := New(Options{HeaderName: "API_KEY", Evaluator: eval{}, Limiter: lim})

	h := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){ w.WriteHeader(200) }))

	// Primeira requisição com token1
	r1 := httptest.NewRequest("GET", "/", nil)
	r1.Header.Set("API_KEY", "token1")
	w1 := httptest.NewRecorder()
	h.ServeHTTP(w1, r1)
	if w1.Code != 200 { t.Fatalf("first request should pass") }

	// Segunda requisição com o mesmo token deve ser bloqueada
	r2 := httptest.NewRequest("GET", "/", nil)
	r2.Header.Set("API_KEY", "token1")
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, r2)
	if w2.Code != 429 { t.Fatalf("expected 429 for same token, got %d", w2.Code) }

	// Requisição com token diferente deve passar
	r3 := httptest.NewRequest("GET", "/", nil)
	r3.Header.Set("API_KEY", "token2")
	w3 := httptest.NewRecorder()
	h.ServeHTTP(w3, r3)
	if w3.Code != 200 { t.Fatalf("request with different token should pass, got %d", w3.Code) }
}

// Mock de Evaluator que retorna erro
type errorEvaluator struct{}
func (errorEvaluator) ResolvePolicy(_ context.Context, _, _ string) (*limiter.Policy, error) {
	return nil, errors.New("mock evaluator error")
}

// Teste para verificar o tratamento de erros do avaliador
func TestMiddlewareEvaluatorError(t *testing.T) {
	st := store.NewMemStore()
	clk := fixedClock{}
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	mw := New(Options{HeaderName: "API_KEY", Evaluator: errorEvaluator{}, Limiter: lim})

	h := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){ w.WriteHeader(200) }))

	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	
	if w.Code != 500 { t.Fatalf("expected 500 for evaluator error, got %d", w.Code) }
}

// Mock de Limiter que retorna erro
type errorLimiter struct{}
func (errorLimiter) Allow(_ context.Context, _ *limiter.Policy, _ time.Time) (bool, time.Duration, error) {
	return false, 0, errors.New("mock limiter error")
}

// Teste para verificar o tratamento de erros do limiter
func TestMiddlewareLimiterError(t *testing.T) {
	mw := New(Options{HeaderName: "API_KEY", Evaluator: eval{}, Limiter: errorLimiter{}})

	h := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){ w.WriteHeader(200) }))

	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	
	if w.Code != 500 { t.Fatalf("expected 500 for limiter error, got %d", w.Code) }
}

// Teste para verificar o cabeçalho Retry-After
func TestMiddlewareRetryAfterHeader(t *testing.T) {
	st := store.NewMemStore()
	clk := fixedClock{}
	lim := limiter.NewSlidingWindowLimiter(st, clk)
	mw := New(Options{HeaderName: "API_KEY", Evaluator: eval{}, Limiter: lim})

	h := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){ w.WriteHeader(200) }))

	// Primeira requisição deve passar
	r1 := httptest.NewRequest("GET", "/", nil)
	w1 := httptest.NewRecorder()
	h.ServeHTTP(w1, r1)
	if w1.Code != 200 { t.Fatalf("first request should pass") }

	// Segunda requisição deve ser bloqueada e incluir cabeçalho Retry-After
	r2 := httptest.NewRequest("GET", "/", nil)
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, r2)
	
	if w2.Code != 429 { t.Fatalf("expected 429, got %d", w2.Code) }
	
	retryAfter := w2.Header().Get("Retry-After")
	if retryAfter == "" {
		t.Fatalf("expected Retry-After header to be set")
	}
	if retryAfter != "1" {
		t.Fatalf("expected Retry-After to be 1, got %s", retryAfter)
	}
}
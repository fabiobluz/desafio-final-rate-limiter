package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/fabiobluz/repo/rate-limiter-adv/internal/clock"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/config"
	mw "github.com/fabiobluz/repo/rate-limiter-adv/internal/http/middleware"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/limiter"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil { log.Fatalf("config error: %v", err) }

	// escolha de store: Redis se disponível, senão memória
	var st store.Store
	if cfg.RedisAddr != "" {
		st = store.NewRedisStore(cfg.RedisAddr, cfg.RedisDB, cfg.RedisPass)
	} else {
		st = store.NewMemStore()
	}
	defer st.Close()

	clk := clock.System()
	eval := limiter.NewEnvEvaluator(cfg)
	lim := limiter.NewSlidingWindowLimiter(st, clk)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){ w.WriteHeader(200); _,_ = w.Write([]byte("ok")) })
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){ _,_ = w.Write([]byte("ok")) })

	h := mw.New(mw.Options{HeaderName: cfg.HeaderTokenName, Evaluator: eval, Limiter: lim, Logger: log.Default()}).Wrap(mux)
	srv := &http.Server{ Addr: ":8080", Handler: h, ReadHeaderTimeout: 5 * time.Second }

	go func(){ <-context.Background().Done(); _ = srv.Shutdown(context.Background()) }()

	log.Printf("listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintln(os.Stderr, err); os.Exit(1)
	}
}

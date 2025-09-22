package middleware

import (
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/fabiobluz/repo/rate-limiter-adv/internal/limiter"
)

type Options struct {
	HeaderName string
	Evaluator  limiter.Evaluator
	Limiter    limiter.Limiter
	Logger     *log.Logger
}

type Middleware struct{ opt Options }

func New(opt Options) *Middleware { return &Middleware{opt: opt} }

func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		tok := strings.TrimSpace(r.Header.Get(m.opt.HeaderName))
		pol, err := m.opt.Evaluator.ResolvePolicy(r.Context(), ip, tok)
		if err != nil {
			if m.opt.Logger != nil {
				m.opt.Logger.Printf("policy error: %v", err)
			}
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		allowed, retryAfter, err := m.opt.Limiter.Allow(r.Context(), pol, time.Now())
		if err != nil {
			if m.opt.Logger != nil {
				m.opt.Logger.Printf("allow error: %v", err)
			}
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if !allowed {
			if retryAfter > 0 {
				w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
			}
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte("you have reached the maximum number of requests or actions allowed within a certain time frame"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

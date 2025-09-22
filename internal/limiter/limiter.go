package limiter

import (
	"context"
	"errors"
	"time"

	"github.com/fabiobluz/repo/rate-limiter-adv/internal/clock"
	"github.com/fabiobluz/repo/rate-limiter-adv/internal/store"
)

type Evaluator interface {
	ResolvePolicy(ctx context.Context, ip, token string) (*Policy, error)
}

type Limiter interface {
	Allow(ctx context.Context, p *Policy, now time.Time) (allowed bool, retryAfter time.Duration, err error)
}

type slidingWindowLimiter struct {
	st  store.Store
	clk clock.Clock
}

func NewSlidingWindowLimiter(st store.Store, clk clock.Clock) Limiter {
	return &slidingWindowLimiter{st: st, clk: clk}
}

func (l *slidingWindowLimiter) banKey(p *Policy) string {
	if p.Scope == ScopeToken { return "ban:tok:" + p.Key }
	return "ban:ip:" + p.Key
}

func (l *slidingWindowLimiter) rateKey(p *Policy) string {
	if p.Scope == ScopeToken { return "rate:tok:" + p.Key }
	return "rate:ip:" + p.Key
}

func (l *slidingWindowLimiter) Allow(ctx context.Context, p *Policy, now time.Time) (bool, time.Duration, error) {
	if p == nil { return false, 0, errors.New("nil policy") }
	if ttl, err := l.st.GetBanTTL(ctx, l.banKey(p)); err == nil && ttl > 0 {
		return false, ttl, nil
	}
	count, err := l.st.IncrAndGetWindow(ctx, l.rateKey(p), now, time.Second)
	if err != nil { return false, 0, err }
	if int(count) > p.LimitPerSecond {
		_ = l.st.SetBan(ctx, l.banKey(p), p.BlockTTL)
		return false, p.BlockTTL, nil
	}
	return true, 0, nil
}

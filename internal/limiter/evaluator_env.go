package limiter

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/fabiobluz/repo/rate-limiter-adv/internal/config"
)

// NewEnvEvaluator lê limites padrão do config e overrides por token via env:
// TOKEN_LIMIT_<TOKEN>=<rps>, TOKEN_TTL_<TOKEN>=<dur>
func NewEnvEvaluator(cfg *config.Config) Evaluator {
	return &envEvaluator{cfg: cfg}
}

type envEvaluator struct{ cfg *config.Config }

func (e *envEvaluator) ResolvePolicy(_ context.Context, ip, token string) (*Policy, error) {
	if token != "" {
		up := strings.ToUpper(token)
		limitEnv := os.Getenv("TOKEN_LIMIT_" + up)
		if limitEnv != "" {
			lim, err := strconv.Atoi(limitEnv)
			if err != nil { return nil, fmt.Errorf("invalid TOKEN_LIMIT for %s: %w", token, err) }
			ttl := e.cfg.DefaultTokBlockTTL
			if v := os.Getenv("TOKEN_TTL_" + up); v != "" {
				d, err := time.ParseDuration(v); if err == nil { ttl = d }
			}
			return &Policy{Scope: ScopeToken, Key: token, LimitPerSecond: lim, BlockTTL: ttl}, nil
		}
		// usa padrão de token
		return &Policy{Scope: ScopeToken, Key: token, LimitPerSecond: e.cfg.DefaultTokLimitRPS, BlockTTL: e.cfg.DefaultTokBlockTTL}, nil
	}
	return &Policy{Scope: ScopeIP, Key: ip, LimitPerSecond: e.cfg.DefaultIPLimitRPS, BlockTTL: e.cfg.DefaultIPBlockTTL}, nil
}

package limiter

import "time"

type Scope int

const (
	ScopeIP Scope = iota
	ScopeToken
)

type Policy struct {
	Scope          Scope
	Key            string
	LimitPerSecond int
	BlockTTL       time.Duration
}

package store

import (
	"context"
	"time"
)

type Store interface {
	IncrAndGetWindow(ctx context.Context, key string, now time.Time, window time.Duration) (int64, error)
	GetBanTTL(ctx context.Context, banKey string) (time.Duration, error)
	SetBan(ctx context.Context, banKey string, ttl time.Duration) error
	Close() error
}

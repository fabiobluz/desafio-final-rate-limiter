package store

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestRedisStoreWindow(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" { addr = "localhost:6379" }
	rs := NewRedisStore(addr, 0, "")
	defer rs.Close()
	ctx := context.Background()
	key := "test:win"
	now := time.Now()
	for i:=0; i<5; i++ {
		if _, err := rs.IncrAndGetWindow(ctx, key, now, time.Second); err != nil { t.Fatalf("err: %v", err) }
	}
	c, err := rs.IncrAndGetWindow(ctx, key, now, time.Second)
	if err != nil { t.Fatalf("err: %v", err) }
	if c < 5 { t.Fatalf("expected >=5, got %d", c) }
}

func TestBanTTL(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" { addr = "localhost:6379" }
	rs := NewRedisStore(addr, 0, "")
	defer rs.Close()
	ctx := context.Background()
	banKey := "ban:test"
	if err := rs.SetBan(ctx, banKey, 2*time.Second); err != nil { t.Fatalf("ban set: %v", err) }
	ttl, err := rs.GetBanTTL(ctx, banKey)
	if err != nil { t.Fatalf("ttl: %v", err) }
	if ttl <= 0 { t.Fatalf("expected ttl > 0, got %v", ttl) }
}

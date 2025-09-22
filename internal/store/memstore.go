package store

import (
	"context"
	"sync"
	"time"
)

type MemStore struct {
	mu      sync.Mutex
	buckets map[string][]bucket
	bans    map[string]time.Time
	now     time.Time // Para testes
}

type bucket struct{ ts time.Time; count int64 }

func NewMemStore() *MemStore {
	return &MemStore{buckets: make(map[string][]bucket), bans: make(map[string]time.Time)}
}

func (m *MemStore) IncrAndGetWindow(_ context.Context, key string, now time.Time, window time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	bs := m.buckets[key]
	cut := now.Add(-window)
	i := 0
	for _, b := range bs {
		if b.ts.After(cut) { bs[i] = b; i++ }
	}
	bs = bs[:i]
	currSec := now.Truncate(time.Second)
	if len(bs) == 0 || !bs[len(bs)-1].ts.Equal(currSec) {
		bs = append(bs, bucket{ts: currSec, count: 1})
	} else { bs[len(bs)-1].count++ }
	m.buckets[key] = bs
	var total int64
	for _, b := range bs { total += b.count }
	return total, nil
}

func (m *MemStore) GetBanTTL(_ context.Context, banKey string) (time.Duration, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	until, ok := m.bans[banKey]
	if !ok { return 0, nil }
	
	now := time.Now()
	if m.now != (time.Time{}) {
		now = m.now
	}
	
	if until.Before(now) { delete(m.bans, banKey); return 0, nil }
	return until.Sub(now), nil
}

func (m *MemStore) SetBan(_ context.Context, banKey string, ttl time.Duration) error {
	m.mu.Lock(); defer m.mu.Unlock()
	
	now := time.Now()
	if m.now != (time.Time{}) {
		now = m.now
	}
	
	m.bans[banKey] = now.Add(ttl)
	return nil
}

// SetNow define um tempo fixo para testes
func (m *MemStore) SetNow(t time.Time) {
	m.mu.Lock(); defer m.mu.Unlock()
	m.now = t
}

func (m *MemStore) Close() error { return nil }
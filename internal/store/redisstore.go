package store

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	rdb *redis.Client
}

func NewRedisStore(addr string, db int, pass string) *RedisStore {
	return &RedisStore{rdb: redis.NewClient(&redis.Options{Addr: addr, DB: db, Password: pass})}
}

func (s *RedisStore) Close() error { return s.rdb.Close() }

var luaSliding = redis.NewScript(`
local key = KEYS[1]
local nowSec = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local curr = key .. ':' .. nowSec
local prev = key .. ':' .. (nowSec - 1)

-- increment current bucket
local c = redis.call('INCR', curr)
redis.call('EXPIRE', curr, window*2)

-- read prev bucket
local p = tonumber(redis.call('GET', prev) or '0')

return c + p
`)

func (s *RedisStore) IncrAndGetWindow(ctx context.Context, key string, now time.Time, window time.Duration) (int64, error) {
	sec := now.Unix()
	res, err := luaSliding.Run(ctx, s.rdb, []string{key}, sec, int64(window.Seconds())).Int64()
	return res, err
}

func (s *RedisStore) GetBanTTL(ctx context.Context, banKey string) (time.Duration, error) {
	ttl, err := s.rdb.TTL(ctx, banKey).Result()
	if err != nil { return 0, err }
	if ttl < 0 { return 0, nil }
	return ttl, nil
}

func (s *RedisStore) SetBan(ctx context.Context, banKey string, d time.Duration) error {
	return s.rdb.SetEx(ctx, banKey, "1", d).Err()
}

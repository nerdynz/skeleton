package access

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/nerdynz/datastore"
	"github.com/nerdynz/rcache"
)

// NewCache connects to redis when REDIS_URL is set, otherwise falls back to
// an in-process cache. The fallback is fine for local dev, but sessions and
// login codes are lost whenever air restarts the server.
func NewCache(redisURL string) datastore.Cache {
	if redisURL != "" {
		// rcache.New returns a nil *Cache when it can't connect, which would
		// be a non-nil interface holding nil, so check before returning it
		if c := rcache.New(redisURL); c != nil {
			return c
		}
		slog.Error("access: couldn't connect to redis, falling back to memory cache")
	} else {
		slog.Warn("access: REDIS_URL not set, sessions are kept in memory and lost on restart")
	}
	return &memoryCache{items: map[string]memoryItem{}}
}

var errNotFound = errors.New("cache: not found")

type memoryItem struct {
	value   []byte
	expires time.Time
}

type memoryCache struct {
	mu    sync.Mutex
	items map[string]memoryItem
}

func (c *memoryCache) Set(ctx context.Context, key string, value string, duration time.Duration) error {
	return c.SetBytes(ctx, key, []byte(value), duration)
}

func (c *memoryCache) Get(ctx context.Context, key string) (string, error) {
	b, err := c.GetBytes(ctx, key)
	return string(b), err
}

func (c *memoryCache) SetBytes(ctx context.Context, key string, value []byte, duration time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = memoryItem{value: value, expires: time.Now().Add(duration)}
	return nil
}

func (c *memoryCache) GetBytes(ctx context.Context, key string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	item, ok := c.items[key]
	if !ok {
		return nil, errNotFound
	}
	if time.Now().After(item.expires) {
		delete(c.items, key)
		return nil, errNotFound
	}
	return item.value, nil
}

func (c *memoryCache) Expire(ctx context.Context, key string) error {
	return c.Del(ctx, key)
}

func (c *memoryCache) Del(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
	return nil
}

func (c *memoryCache) FlushDB(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = map[string]memoryItem{}
	return nil
}

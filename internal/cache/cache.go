package cache

import (
	"sync"
	"time"
)

type Cache struct {
	mu      sync.RWMutex
	Data    map[string]CacheEntity
	MaxAge  time.Duration
	freeMem time.Duration
}

func NewCache(maxAge, freeMem time.Duration) *Cache {
	if maxAge == 0 {
		maxAge = time.Hour * 24
	}

	data := make(map[string]CacheEntity, 100)

	cache := &Cache{
		Data:    data,
		MaxAge:  maxAge,
		freeMem: freeMem,
	}

	go cache.readLoop()

	return cache

}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Data[key] = CacheEntity{
		Data:      val,
		CreatedAt: time.Now(),
	}
}

func (c *Cache) Get(key string) (CacheEntity, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	val, ok := c.Data[key]

	isOld := time.Now().After(val.CreatedAt.Add(c.MaxAge))
	if isOld {
		delete(c.Data, key)
	}

	if !ok || isOld {
		return CacheEntity{}, false
	}
	return c.Data[key], true
}

func (c *Cache) readLoop() {
	t := time.NewTicker(c.freeMem)

	for _ = range t.C {
		for k, v := range c.Data {
			c.mu.Lock()
			defer c.mu.Unlock()

			isOld := time.Now().After(v.CreatedAt.Add(c.MaxAge))
			if isOld {
				delete(c.Data, k)
			}
		}
	}
}

type CacheEntity struct {
	Data      []byte
	CreatedAt time.Time
}

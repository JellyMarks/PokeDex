package pokecache

import (
	"time"
	"sync"
//	"fmt"
)

type Cache struct {
	data map[string]cacheEntry
	mu sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val []byte
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		data: make(map[string]cacheEntry),
	}
	go c.reapLoop(interval)
	return c
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.reap(interval)
	}
}

func (c *Cache) reap(interval time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, value := range c.data {
		if time.Since(value.createdAt) > interval {
			delete(c.data, key)
		}	
	}
	return
}

func (c *Cache) Add(key string, val []byte) { 
	// d is Cache.data"map[string]cacheEntry"
	// where [string] is key
	// and cacheEntry is {createdAt: time.Time, val: []byte}
	// aka cacheEntry == [time.Time, []byte]
	// create mutex, lock when add/get/reap
	c.mu.Lock()
	defer c.mu.Unlock()
	d := c.data
	// we need current time.Time, aka need createdAt not []byte
	//recorded NOT returned
	d[key] = cacheEntry{createdAt: time.Now(), val: val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	// create mutex, lock when add/get/reap
	c.mu.Lock()
	defer c.mu.Unlock() 
	d := c.data
	k, ok := d[key]
	if !ok {
		return nil, false
	}
//	fmt.Println(d, k)
	return k.val, true
}

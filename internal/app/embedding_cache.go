package app

import (
	"container/list"
	"strings"
	"sync"
)

const defaultEmbeddingCacheCapacity = 256

type embeddingCacheEntry struct {
	key string
	vec []float32
}

// embeddingCache is a bounded concurrency-safe LRU cache mapping normalized
// query strings to 768-dim embedding vectors to avoid redundant API calls.
type embeddingCache struct {
	mu       sync.Mutex
	capacity int
	items    map[string]*list.Element
	order    *list.List
}

func newEmbeddingCache(capacity int) *embeddingCache {
	if capacity <= 0 {
		capacity = defaultEmbeddingCacheCapacity
	}
	return &embeddingCache{
		capacity: capacity,
		items:    make(map[string]*list.Element, capacity),
		order:    list.New(),
	}
}

func normalizeEmbeddingQuery(query string) string {
	return strings.ToLower(strings.Join(strings.Fields(query), " "))
}

func (c *embeddingCache) Get(query string) ([]float32, bool) {
	key := normalizeEmbeddingQuery(query)
	if key == "" {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		return nil, false
	}
	c.order.MoveToFront(el)
	src := el.Value.(*embeddingCacheEntry).vec
	cp := make([]float32, len(src))
	copy(cp, src)
	return cp, true
}

func (c *embeddingCache) Put(query string, vec []float32) {
	key := normalizeEmbeddingQuery(query)
	if key == "" || len(vec) == 0 {
		return
	}
	cp := make([]float32, len(vec))
	copy(cp, vec)

	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		el.Value.(*embeddingCacheEntry).vec = cp
		c.order.MoveToFront(el)
		return
	}
	if c.order.Len() >= c.capacity {
		oldest := c.order.Back()
		if oldest != nil {
			c.order.Remove(oldest)
			delete(c.items, oldest.Value.(*embeddingCacheEntry).key)
		}
	}
	el := c.order.PushFront(&embeddingCacheEntry{key: key, vec: cp})
	c.items[key] = el
}

func (c *embeddingCache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.order.Len()
}

package cache

import (
	"log/slog"
	"sync"

	"github.com/plarionov/gostudylinkservice/internal/apperrors"
	"github.com/plarionov/gostudylinkservice/internal/model"
)

type Cache[T any] interface {
	Get(key string) (T, error)
	Set(key string, value T) error
	Delete(key string) error
	Clear() error
}

type CacheItem[T any] struct {
	value T
	key   string
	prev  *CacheItem[T]
	next  *CacheItem[T]
}

type LinkCache struct {
	mu       sync.Mutex
	cache    map[string]*CacheItem[*model.Link]
	capacity int
	head     *CacheItem[*model.Link]
	tail     *CacheItem[*model.Link]
}

func NewLinkCache(capacity int) *LinkCache {
	if capacity < 1 {
		capacity = 100
	}
	return &LinkCache{cache: make(map[string]*CacheItem[*model.Link]), capacity: capacity}
}

func (c *LinkCache) removeOldestLocked() {
	if c.head == nil {
		return
	}

	removeKey := c.head.key
	if c.head != nil && c.head == c.tail {
		c.head = nil
		c.tail = nil
	} else if c.head != nil {
		c.head = c.head.next
		c.head.prev = nil
	}
	c.deleteLocked(removeKey)
}

func (c *LinkCache) moveToTailLocked(item *CacheItem[*model.Link]) {
	if item == c.tail {
		return
	}
	if c.head == nil {
		c.head = item
		c.tail = item
		return
	} else if item == c.head {
		c.head = item.next
		item.next.prev = nil
	} else if item.prev != nil {
		item.prev.next = item.next
		item.next.prev = item.prev
	}
	c.tail.next = item
	item.prev = c.tail
	item.next = nil
	c.tail = item
}

func (c *LinkCache) Get(key string) (*model.Link, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	item, ok := c.cache[key]
	if !ok {
		return nil, apperrors.ErrNotFound
	}

	c.moveToTailLocked(item)
	slog.Debug("LinkCache Get", "key", key, "link", item.value)
	return item.value, nil
}

func (c *LinkCache) Set(key string, link *model.Link) error {
	if key == "" || link == nil {
		return apperrors.ErrInvalidInput
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if existing, ok := c.cache[key]; ok {
		existing.value = link
		c.moveToTailLocked(existing)
		return nil
	}

	if len(c.cache) >= c.capacity {
		c.removeOldestLocked()
	}

	item := &CacheItem[*model.Link]{value: link, key: key}
	c.cache[key] = item
	c.moveToTailLocked(item)

	slog.Debug("LinkCache Set", "key", key, "link", link)
	return nil
}

func (c *LinkCache) Delete(key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	item, ok := c.cache[key]
	if ok {
		if c.head == c.tail {
			c.head = nil
			c.tail = nil
		} else if item == c.head {
			c.head = item.next
			item.next.prev = nil
		} else if item == c.tail {
			c.tail = item.prev
			item.prev.next = nil
		} else {
			item.prev.next = item.next
			item.next.prev = item.prev
		}
		item.prev = nil
		item.next = nil
		c.deleteLocked(key)
	}
	slog.Debug("LinkCache Delete", "key", key)
	return nil
}

func (c *LinkCache) deleteLocked(key string) {
	delete(c.cache, key)
}

func (c *LinkCache) Clear() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache = make(map[string]*CacheItem[*model.Link])
	c.head = nil
	c.tail = nil
	slog.Debug("LinkCache Clear")
	return nil
}

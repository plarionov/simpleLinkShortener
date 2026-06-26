package cache

import (
	"errors"
	"testing"

	"github.com/plarionov/gostudylinkservice/internal/apperrors"
	"github.com/plarionov/gostudylinkservice/internal/model"
)

func (c *LinkCache) Length() int {
	return len(c.cache)
}

func TestLinkCache_notFound(t *testing.T) {
	cache := NewLinkCache(5)
	_, err := cache.Get("not_found")
	if !errors.Is(err, apperrors.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestLinkCache_setEmptyKey(t *testing.T) {
	cache := NewLinkCache(5)
	link := &model.Link{ShortCode: "test", OriginalURL: "https://example.com"}
	err := cache.Set("", link)
	if !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestLinkCache_setAndGet(t *testing.T) {
	cache := NewLinkCache(5)
	key := "test"
	link := &model.Link{ShortCode: key, OriginalURL: "https://example.com"}
	cache.Set(key, link)
	got, _ := cache.Get(key)
	if got != link {
		t.Errorf("expected %v, got %v", link, got)
	}
}

func TestLinkCache_setUpdate(t *testing.T) {
	cache := NewLinkCache(5)
	key := "test"
	link := &model.Link{ShortCode: key, OriginalURL: "https://example.com"}
	cache.Set(key, link)
	link2 := &model.Link{ShortCode: key, OriginalURL: "https://example.com/2"}
	cache.Set(key, link2)
	got, _ := cache.Get(key)
	if got != link2 {
		t.Errorf("expected %v, got %v", link2, got)
	}
	if cache.Length() != 1 {
		t.Errorf("expected length 1, got %d", cache.Length())
	}
}

func TestLinkCache_eviction(t *testing.T) {
	cache := NewLinkCache(2)
	link1 := &model.Link{ShortCode: "test1", OriginalURL: "https://example.com/1"}
	link2 := &model.Link{ShortCode: "test2", OriginalURL: "https://example.com/2"}
	link3 := &model.Link{ShortCode: "test3", OriginalURL: "https://example.com/3"}
	cache.Set("test1", link1)
	cache.Set("test2", link2)
	cache.Set("test3", link3)
	if cache.Length() != 2 {
		t.Errorf("expected length 2, got %d", cache.Length())
	}
}

func TestLinkCache_itemPromotion(t *testing.T) {
	cache := NewLinkCache(2)
	link1 := &model.Link{ShortCode: "test1", OriginalURL: "https://example.com/1"}
	link2 := &model.Link{ShortCode: "test2", OriginalURL: "https://example.com/2"}
	link3 := &model.Link{ShortCode: "test3", OriginalURL: "https://example.com/3"}
	cache.Set("test1", link1)
	cache.Set("test2", link2)
	cache.Get("test1")
	cache.Set("test3", link3)
	if cache.Length() != 2 {
		t.Errorf("expected length 2, got %d", cache.Length())
	}
	_, err := cache.Get("test1")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	_, err = cache.Get("test2")
	if !errors.Is(err, apperrors.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestLinkCache_delete(t *testing.T) {
	cache := NewLinkCache(2)
	link1 := &model.Link{ShortCode: "test1", OriginalURL: "https://example.com/1"}
	link2 := &model.Link{ShortCode: "test2", OriginalURL: "https://example.com/2"}
	cache.Set("test1", link1)
	cache.Set("test2", link2)
	cache.Delete("test1")
	if cache.Length() != 1 {
		t.Errorf("expected length 1, got %d", cache.Length())
	}
}

func TestLinkCache_clear(t *testing.T) {
	cache := NewLinkCache(2)
	link1 := &model.Link{ShortCode: "test1", OriginalURL: "https://example.com/1"}
	link2 := &model.Link{ShortCode: "test2", OriginalURL: "https://example.com/2"}
	cache.Set("test1", link1)
	cache.Set("test2", link2)
	cache.Clear()
	if cache.Length() != 0 {
		t.Errorf("expected length 0, got %d", cache.Length())
	}
}

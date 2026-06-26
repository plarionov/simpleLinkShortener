package service

import (
	"context"
	"errors"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"github.com/plarionov/gostudylinkservice/internal/apperrors"
	"github.com/plarionov/gostudylinkservice/internal/database"
	"github.com/plarionov/gostudylinkservice/internal/repository"
)

func prepareLinkService(t *testing.T) *LinkService {
	db, err := sqlx.Connect("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.ApplySchema(db); err != nil {
		t.Fatal(err)
	}
	return NewLinkService(repository.NewRepository(db))
}

func TestLinkService_testFlow(t *testing.T) {
	ctx := context.Background()
	linkService := prepareLinkService(t)

	// Создание
	link, err := linkService.CreateLink(ctx, "https://example.com")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	getLink, err := linkService.GetLink(ctx, link.ShortCode)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if getLink.ShortCode != link.ShortCode {
		t.Fatalf("want short code %s, got %s", link.ShortCode, getLink.ShortCode)
	}
	if getLink.OriginalURL != link.OriginalURL {
		t.Fatalf("want original URL %s, got %s", link.OriginalURL, getLink.OriginalURL)
	}
	if getLink.Visits != 1 {
		t.Fatalf("want visits %d, got %d", 1, getLink.Visits)
	}

	// Увеличение счетчика посещений и обновление кэша
	_, _ = linkService.GetLink(ctx, link.ShortCode)
	cacheLink, err := linkService.cache.Get(link.ShortCode)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if cacheLink.ShortCode != link.ShortCode {
		t.Fatalf("want short code %s, got %s", link.ShortCode, cacheLink.ShortCode)
	}
	if cacheLink.OriginalURL != link.OriginalURL {
		t.Fatalf("want original URL %s, got %s", link.OriginalURL, cacheLink.OriginalURL)
	}
	if cacheLink.Visits != 2 {
		t.Fatalf("want visits %d, got %d", 2, cacheLink.Visits)
	}

	linkStats, err := linkService.GetLinkStats(ctx, link.ShortCode)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if linkStats.ShortCode != link.ShortCode {
		t.Fatalf("want short code %s, got %s", link.ShortCode, linkStats.ShortCode)
	}
	if linkStats.OriginalURL != link.OriginalURL {
		t.Fatalf("want original URL %s, got %s", link.OriginalURL, linkStats.OriginalURL)
	}
	if linkStats.Visits != 2 {
		t.Fatalf("want visits %d, got %d", 2, linkStats.Visits)
	}

	// Получение списка ссылок
	links, err := linkService.ListLinks(ctx, 0, 0)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if len(links) != 1 {
		t.Fatalf("want 1 link, got %d", len(links))
	}
	if links[0].ShortCode != link.ShortCode {
		t.Fatalf("want short code %s, got %s", link.ShortCode, links[0].ShortCode)
	}

	// Удаление ссылки
	err = linkService.DeleteLink(ctx, link.ShortCode)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	_, err = linkService.GetLink(ctx, link.ShortCode)
	if !errors.Is(err, apperrors.ErrNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
	_, err = linkService.cache.Get(link.ShortCode)
	if !errors.Is(err, apperrors.ErrNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
	_, err = linkService.GetLinkStats(ctx, link.ShortCode)
	if !errors.Is(err, apperrors.ErrNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
	links, _ = linkService.ListLinks(ctx, 0, 0)
	if len(links) != 0 {
		t.Fatalf("want no links, got %d", len(links))
	}
}

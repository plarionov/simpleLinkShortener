package repository

import (
	"context"
	"testing"

	"strconv"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"

	"github.com/plarionov/gostudylinkservice/internal/apperrors"
	"github.com/plarionov/gostudylinkservice/internal/database"
)

const (
	originalURL = "https://example.com/a"
	shortCode   = "x"
)

func prepareRepository(t *testing.T) (*Repository, context.Context) {
	ctx := context.Background()
	db, err := sqlx.Connect("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.ApplySchema(db); err != nil {
		t.Fatal(err)
	}
	return NewRepository(db), ctx
}

func TestRepository_createLinkSuccess(t *testing.T) {
	r, ctx := prepareRepository(t)

	link, err := r.CreateLink(ctx, originalURL, shortCode)
	if err != nil {
		t.Fatal(err)
	}
	if link.OriginalURL != originalURL {
		t.Fatalf("original URL is not correct: got %s, want %s", link.OriginalURL, originalURL)
	}
	if link.ShortCode != shortCode {
		t.Fatalf("short code is not correct: got %s, want %s", link.ShortCode, shortCode)
	}
	if link.Visits != 0 {
		t.Fatalf("visits is not correct: got %d, want %d", link.Visits, 0)
	}
}

func TestRepository_createLinkConflict(t *testing.T) {
	r, ctx := prepareRepository(t)

	_, err := r.CreateLink(ctx, originalURL, shortCode)
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.CreateLink(ctx, originalURL, shortCode)
	if err != apperrors.ErrAlreadyExists {
		t.Fatalf("want conflict, got %v", err)
	}
}

func TestRepository_getLink(t *testing.T) {
	r, ctx := prepareRepository(t)

	_, err := r.CreateLink(ctx, originalURL, shortCode)
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.GetLink(ctx, shortCode)
	if err != nil {
		t.Fatal(err)
	}
	if got.OriginalURL != originalURL {
		t.Fatalf("original URL is not correct: got %s, want %s", got.OriginalURL, originalURL)
	}
	if got.ShortCode != shortCode {
		t.Fatalf("short code is not correct: got %s, want %s", got.ShortCode, shortCode)
	}
	if got.Visits != 1 {
		t.Fatalf("visits is not correct: got %d, want %d", got.Visits, 1)
	}
	second, _ := r.GetLink(ctx, shortCode)
	if second.Visits != 2 {
		t.Fatalf("visits is not correct: got %d, want %d", second.Visits, 2)
	}
}

func TestRepository_getLinkNotFound(t *testing.T) {
	r, ctx := prepareRepository(t)

	_, err := r.GetLink(ctx, shortCode)
	if err != apperrors.ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestRepository_getLinkStats(t *testing.T) {
	r, ctx := prepareRepository(t)

	_, err := r.CreateLink(ctx, originalURL, shortCode)
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		link, err := r.GetLinkStats(ctx, shortCode)
		if err != nil {
			t.Fatal(err)
		}
		if link.Visits != 0 {
			t.Fatalf("visits is not correct: got %d, want %d", link.Visits, 0)
		}
	}
}

func TestRepository_getLinkStatsNotFound(t *testing.T) {
	r, ctx := prepareRepository(t)

	_, err := r.GetLinkStats(ctx, shortCode)
	if err != apperrors.ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestRepository_deleteLink(t *testing.T) {
	r, ctx := prepareRepository(t)

	_, err := r.CreateLink(ctx, originalURL, shortCode)
	if err != nil {
		t.Fatal(err)
	}
	err = r.DeleteLink(ctx, shortCode)
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.GetLink(ctx, shortCode)
	if err != apperrors.ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestRepository_listLinks(t *testing.T) {
	r, ctx := prepareRepository(t)

	for i := range 10 {
		_, err := r.CreateLink(ctx, originalURL, shortCode+strconv.Itoa(i))
		if err != nil {
			t.Fatal(err)
		}
	}

	testCases := []struct {
		name      string
		offset    int
		limit     int
		wantLinks int
	}{
		{name: "all links", offset: 0, limit: 0, wantLinks: 10},
		{name: "5 links", offset: 5, limit: 0, wantLinks: 5},
		{name: "2 links", offset: 3, limit: 8, wantLinks: 2},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			links, err := r.ListLinks(ctx, testCase.offset, testCase.limit)
			if err != nil {
				t.Fatal(err)
			}
			if len(links) != testCase.wantLinks {
				t.Fatalf("want %d links, got %d", testCase.wantLinks, len(links))
			}
		})
	}
}

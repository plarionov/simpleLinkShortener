package repository

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/mattn/go-sqlite3"
	"github.com/plarionov/gostudylinkservice/internal/apperrors"
	"github.com/plarionov/gostudylinkservice/internal/model"
)

func isUniqueConstraint(err error) bool {
	if sqliteErr, ok := errors.AsType[sqlite3.Error](err); ok {
		return sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique
	}
	return false
}

func (r *Repository) CreateLink(ctx context.Context, originalURL string, shortCode string) (*model.Link, error) {
	query := `INSERT INTO links (original_url, short_code) VALUES (?, ?) RETURNING *`

	link := &model.Link{}

	err := r.DB.QueryRowxContext(ctx, query, originalURL, shortCode).StructScan(link)
	if err != nil {
		return nil, r.handleError(err, "failed to create link")
	}
	return link, nil
}

func (r *Repository) GetLink(ctx context.Context, shortCode string) (*model.Link, error) {
	query := `
	UPDATE
		links
	SET
		visits = visits + 1
	WHERE
		short_code = ?
	RETURNING
		*`

	link := &model.Link{}
	err := r.DB.QueryRowxContext(ctx, query, shortCode).StructScan(link)
	if err != nil {
		return nil, r.handleError(err, "failed to get link")
	}
	return link, nil
}

func (r *Repository) GetLinkStats(ctx context.Context, shortCode string) (*model.Link, error) {
	query := "SELECT * FROM links WHERE short_code = ?"

	link := &model.Link{}
	err := r.DB.QueryRowxContext(ctx, query, shortCode).StructScan(link)
	if err != nil {
		return nil, r.handleError(err, "failed to get link stats")
	}

	return link, nil
}

func (r *Repository) DeleteLink(ctx context.Context, shortCode string) error {
	query := "DELETE FROM links WHERE short_code = ?"

	// Так и задумано, что нет проверки на количество удалённых строк
	_, err := r.DB.ExecContext(ctx, query, shortCode)
	if err != nil {
		return r.handleError(err, "failed to delete link")
	}
	return nil
}

func (r *Repository) ListLinks(ctx context.Context, limit int, offset int) ([]model.Link, error) {
	query := "SELECT * FROM links ORDER BY id LIMIT ? OFFSET ?"

	if limit == 0 {
		limit = -1
	}

	links := []model.Link{}
	err := r.DB.SelectContext(ctx, &links, query, limit, offset)
	if err != nil {
		return nil, r.handleError(err, "failed to get links list")
	}

	return links, nil
}

func (r *Repository) handleError(err error, logMsg string) error {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return apperrors.ErrNotFound
	case isUniqueConstraint(err):
		return apperrors.ErrAlreadyExists
	case errors.Is(err, context.Canceled):
		return apperrors.ErrRequestCanceled
	case errors.Is(err, context.DeadlineExceeded):
		return apperrors.ErrRequestTimeout
	default:
		slog.Error(logMsg, "error", err)
		return apperrors.ErrInternal
	}
}

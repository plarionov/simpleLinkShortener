package service

import (
	"context"
	"errors"

	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/plarionov/gostudylinkservice/internal/apperrors"
	"github.com/plarionov/gostudylinkservice/internal/cache"
	"github.com/plarionov/gostudylinkservice/internal/model"
	"github.com/plarionov/gostudylinkservice/internal/repository"
)

type LinkService struct {
	repository *repository.Repository
	cache      cache.Cache[*model.Link]
}

func (s *LinkService) CreateLink(ctx context.Context, originalURL string) (*model.Link, error) {
	const max_retries = 5
	var link *model.Link

	for range max_retries {
		shortCode, err := gonanoid.New(10)
		if err != nil {
			return nil, apperrors.ErrInternal
		}
		link, err = s.repository.CreateLink(ctx, originalURL, shortCode)
		if err != nil {
			if errors.Is(err, apperrors.ErrAlreadyExists) {
				continue
			}
			return nil, err
		}
		s.cache.Set(shortCode, link)
		return link, nil
	}
	return nil, apperrors.ErrCreationFailed
}

func (s *LinkService) GetLink(ctx context.Context, shortCode string) (*model.Link, error) {
	link, err := s.repository.GetLink(ctx, shortCode)
	if err != nil {
		return nil, err
	}
	s.cache.Set(shortCode, link)
	return link, nil
}

func (s *LinkService) GetLinkStats(ctx context.Context, shortCode string) (*model.Link, error) {
	link, err := s.cache.Get(shortCode)
	if err != nil {
		link, err = s.repository.GetLinkStats(ctx, shortCode)
		if err != nil {
			return nil, err
		}
		s.cache.Set(shortCode, link)
	}
	return link, nil
}

func (s *LinkService) DeleteLink(ctx context.Context, shortCode string) error {
	err := s.repository.DeleteLink(ctx, shortCode)
	if err != nil {
		return err
	}
	s.cache.Delete(shortCode)
	return nil
}

func (s *LinkService) ListLinks(ctx context.Context, limit int, offset int) ([]model.Link, error) {
	return s.repository.ListLinks(ctx, limit, offset)
}

func NewLinkService(repository *repository.Repository) *LinkService {
	return &LinkService{repository: repository, cache: cache.NewLinkCache(100)}
}

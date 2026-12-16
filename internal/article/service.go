package article

import (
	"context"
	"errors"
	"sync/atomic"

	"goquickactu/models"
)

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

type Service struct {
	repo        Repository
	aggregating atomic.Bool
}

func (s *Service) StartAggregation() bool {
	if !s.aggregating.CompareAndSwap(false, true) {
		return false
	}

	go func() {
		defer s.aggregating.Store(false)
		s.runAggregation()
	}()

	return true
}

func (s *Service) GetByID(ctx context.Context, id int64) (*models.Article, error) {
	if id <= 0 {
		return nil, errors.New("invalid article ID")
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) GetAllArticles(ctx context.Context) ([]models.Article, error) {
	return s.repo.GetAllArticles(ctx)
}

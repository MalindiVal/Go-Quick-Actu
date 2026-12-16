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
	// afterAggregation, if set, runs once each aggregation is over.
	afterAggregation func()
}

// AfterAggregation sets what to run, in the background, once an
// aggregation is over. To call before the service is used.
func (s *Service) AfterAggregation(f func()) { s.afterAggregation = f }

func (s *Service) StartAggregation() bool {
	if !s.aggregating.CompareAndSwap(false, true) {
		return false
	}

	go func() {
		func() {
			defer s.aggregating.Store(false)
			s.runAggregation()
		}()
		if s.afterAggregation != nil {
			s.afterAggregation()
		}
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

package article

import (
	"context"
	"goquickactu/models"
)

type Repository interface {
	GetByID(ctx context.Context, id int64) (*models.Article, error)
	GetAllArticles(ctx context.Context) ([]models.Article, error)

	GetAnalyzedLinks(ctx context.Context) (map[string]bool, error)
	GetImagelessLinks(ctx context.Context) (map[string]bool, error)

	SetArticleImage(ctx context.Context, link, image string) error
	SaveArticle(ctx context.Context, article models.Article, analyzed bool) error
}

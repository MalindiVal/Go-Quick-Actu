package article

import (
	"context"

	"goquickactu/articledao"
	"goquickactu/models"
)

type daoRepository struct{}

var _ Repository = (*daoRepository)(nil)

func NewDAORepository() Repository {
	return &daoRepository{}
}

func (r *daoRepository) GetByID(ctx context.Context, id int64) (*models.Article, error) {
	return articledao.GetByID(ctx, id)
}

func (r *daoRepository) GetAllArticles(ctx context.Context) ([]models.Article, error) {
	return articledao.GetAllArticles()
}

func (r *daoRepository) GetAnalyzedLinks(ctx context.Context) (map[string]bool, error) {
	return articledao.GetAnalyzedLinks()
}

func (r *daoRepository) GetImagelessLinks(ctx context.Context) (map[string]bool, error) {
	return articledao.GetImagelessLinks()
}

func (r *daoRepository) SetArticleImage(ctx context.Context, link, image string) error {
	return articledao.SetArticleImage(link, image)
}

func (r *daoRepository) SaveArticle(ctx context.Context, article models.Article, analyzed bool) error {
	return articledao.SaveArticle(article, analyzed)
}

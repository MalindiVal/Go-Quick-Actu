package synthesis

import (
	"goquickactu/articledao"
	"goquickactu/ia"
	"goquickactu/parlement"
)

const maxSynthesisLaws = 3

type Result struct {
	Articles     any
	Synthesis    any
	Laws         any
	SourcesCount int
}

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Generate(keyword string, limit int) (*Result, error) {
	articles, err := articledao.GetArticlesByKeyword(keyword, limit)
	if err != nil {
		return nil, err
	}

	if len(articles) == 0 {
		return nil, nil
	}

	laws := parlement.Search(keyword, maxSynthesisLaws)

	result, err := ia.SynthesizeArticles(
		articles,
		parlement.Facts(laws),
	)
	if err != nil {
		return nil, err
	}

	distinct := make(map[string]bool)
	for _, a := range articles {
		distinct[a.Source] = true
	}

	return &Result{
		Articles:     articles,
		Synthesis:    result,
		Laws:         laws,
		SourcesCount: len(distinct),
	}, nil
}

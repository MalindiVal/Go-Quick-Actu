package sources

type Service struct {
	sources []Source
}

func NewService() *Service {
	return &Service{
		sources: FeedSources,
	}
}

func (s *Service) GetAll() []Source {
	return s.sources
}

func (s *Service) GetSiteByName(name string) (string, bool) {
	for _, source := range s.sources {
		if source.Name == name {
			return source.Site, true
		}
	}

	return "", false
}

func (s *Service) GetVideoSources() []string {
	return namesFrom(s.sources, func(source Source) bool {
		return source.Video
	})
}

func (s *Service) GetFactCheckSources() []string {
	return namesFrom(s.sources, func(source Source) bool {
		return source.FactCheck
	})
}

func namesFrom(sources []Source, keep func(Source) bool) []string {
	var result []string

	for _, source := range sources {
		if keep(source) {
			result = append(result, source.Name)
		}
	}

	return result
}

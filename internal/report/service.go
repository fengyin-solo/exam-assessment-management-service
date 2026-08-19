package report

type Service struct {
	parser   Parser
	cache    *Cache
	exporter *Exporter
}

func NewService(cache *Cache, exporter *Exporter) *Service {
	return &Service{cache: cache, exporter: exporter}
}

func (s *Service) Save(key string, answers []string) {
	parsed := s.parser.Parse(answers)
	s.cache.Put(key, parsed)
	s.exporter.Queue(parsed)
}

func (s *Service) Cached(key string) []string {
	return s.cache.Get(key)
}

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
	s.cache.Put(key, answers)
	s.exporter.Queue(answers)
}
func (s *Service) Cached(key string) []string { return s.cache.Get(key) }

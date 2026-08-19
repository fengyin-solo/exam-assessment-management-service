package store

import (
	"exam/internal/model"
)

func (s *MemoryStore) CreatePaper(e *model.Paper) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.paper[e.ID] = e
	return nil
}
func (s *MemoryStore) GetPaper(id string) (*model.Paper, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.paper[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListPapers() []*model.Paper {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Paper, 0, len(s.paper))
	for _, e := range s.paper {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdatePaper(e *model.Paper) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.paper[e.ID]; !ok {
		return ErrNotFound
	}
	s.paper[e.ID] = e
	return nil
}
func (s *MemoryStore) DeletePaper(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.paper[id]; !ok {
		return ErrNotFound
	}
	delete(s.paper, id)
	return nil
}

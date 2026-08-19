package store

import (
	"exam/internal/model"
)

func (s *MemoryStore) CreateExam(e *model.Exam) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.exam[e.ID] = e
	return nil
}
func (s *MemoryStore) GetExam(id string) (*model.Exam, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.exam[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListExams() []*model.Exam {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Exam, 0, len(s.exam))
	for _, e := range s.exam {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateExam(e *model.Exam) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.exam[e.ID]; !ok {
		return ErrNotFound
	}
	s.exam[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteExam(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.exam[id]; !ok {
		return ErrNotFound
	}
	delete(s.exam, id)
	return nil
}

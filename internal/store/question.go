package store

import (
	"exam/internal/model"
)

func (s *MemoryStore) CreateQuestion(e *model.Question) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.question[e.ID] = e
	return nil
}
func (s *MemoryStore) GetQuestion(id string) (*model.Question, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.question[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListQuestions() []*model.Question {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Question, 0, len(s.question))
	for _, e := range s.question {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateQuestion(e *model.Question) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.question[e.ID]; !ok {
		return ErrNotFound
	}
	s.question[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteQuestion(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.question[id]; !ok {
		return ErrNotFound
	}
	delete(s.question, id)
	return nil
}

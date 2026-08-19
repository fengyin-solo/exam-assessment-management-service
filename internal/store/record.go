package store

import (
	"exam/internal/model"
)

func (s *MemoryStore) CreateRecord(e *model.Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.record[e.ID] = e
	return nil
}
func (s *MemoryStore) GetRecord(id string) (*model.Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.record[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListRecords() []*model.Record {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Record, 0, len(s.record))
	for _, e := range s.record {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateRecord(e *model.Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.record[e.ID]; !ok {
		return ErrNotFound
	}
	s.record[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.record[id]; !ok {
		return ErrNotFound
	}
	delete(s.record, id)
	return nil
}

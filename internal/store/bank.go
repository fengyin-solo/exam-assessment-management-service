package store

import (
	"exam/internal/model"
)

func (s *MemoryStore) CreateBank(e *model.Bank) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.bank {
		if exist.Name == e.Name {
			return ErrConflict
		}
	}
	s.bank[e.ID] = e
	return nil
}
func (s *MemoryStore) GetBank(id string) (*model.Bank, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.bank[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) GetBankByName(v string) (*model.Bank, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.bank {
		if e.Name == v {
			return e, nil
		}
	}
	return nil, ErrNotFound
}
func (s *MemoryStore) ListBanks() []*model.Bank {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Bank, 0, len(s.bank))
	for _, e := range s.bank {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateBank(e *model.Bank) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.bank[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.bank {
		if exist.ID != e.ID && exist.Name == e.Name {
			return ErrConflict
		}
	}
	s.bank[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteBank(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.bank[id]; !ok {
		return ErrNotFound
	}
	delete(s.bank, id)
	return nil
}

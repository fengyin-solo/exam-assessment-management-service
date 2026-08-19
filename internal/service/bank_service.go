package service

import (
	"sort"
	"time"

	"exam/internal/model"
	"exam/pkg/idgen"
)

// CreateBank 创建题库。
func (s *Service) CreateBank(input model.Bank) (*model.Bank, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Bank{
		ID:          input.ID,
		Name:        input.Name,
		Subject:     input.Subject,
		Description: input.Description,
		CreatedAt:   input.CreatedAt,
		UpdatedAt:   input.UpdatedAt,
	}
	if err := s.store.CreateBank(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListBanks 分页查询题库。
func (s *Service) ListBanks(filter model.BankFilter, page, size int) ([]*model.Bank, int, error) {
	all := s.store.ListBanks()
	matched := make([]*model.Bank, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Bank{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetBank 按 ID 查询题库。
func (s *Service) GetBank(id string) (*model.Bank, error) {
	return s.store.GetBank(id)
}

// UpdateBank 更新题库可编辑字段。
func (s *Service) UpdateBank(id string, patch model.Bank) (*model.Bank, error) {
	exist, err := s.store.GetBank(id)
	if err != nil {
		return nil, err
	}
	exist.Name = patch.Name
	exist.Subject = patch.Subject
	exist.Description = patch.Description
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateBank(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteBank 删除题库。
func (s *Service) DeleteBank(id string) error {
	return s.store.DeleteBank(id)
}

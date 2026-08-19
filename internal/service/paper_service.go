package service

import (
	"sort"
	"time"

	"exam/internal/model"
	"exam/pkg/idgen"
)

// CreatePaper 创建试卷。
func (s *Service) CreatePaper(input model.Paper) (*model.Paper, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Paper{
		ID:          input.ID,
		Title:       input.Title,
		BankID:      input.BankID,
		QuestionIDs: input.QuestionIDs,
		TotalScore:  input.TotalScore,
		Duration:    input.Duration,
		CreatedAt:   input.CreatedAt,
		UpdatedAt:   input.UpdatedAt,
	}
	if err := s.store.CreatePaper(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListPapers 分页查询试卷。
func (s *Service) ListPapers(filter model.PaperFilter, page, size int) ([]*model.Paper, int, error) {
	all := s.store.ListPapers()
	matched := make([]*model.Paper, 0, len(all))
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
		return []*model.Paper{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetPaper 按 ID 查询试卷。
func (s *Service) GetPaper(id string) (*model.Paper, error) {
	return s.store.GetPaper(id)
}

// UpdatePaper 更新试卷可编辑字段。
func (s *Service) UpdatePaper(id string, patch model.Paper) (*model.Paper, error) {
	exist, err := s.store.GetPaper(id)
	if err != nil {
		return nil, err
	}
	exist.Title = patch.Title
	exist.BankID = patch.BankID
	exist.QuestionIDs = patch.QuestionIDs
	exist.TotalScore = patch.TotalScore
	exist.Duration = patch.Duration
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdatePaper(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeletePaper 删除试卷。
func (s *Service) DeletePaper(id string) error {
	return s.store.DeletePaper(id)
}

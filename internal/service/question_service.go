package service

import (
	"sort"
	"time"

	"exam/internal/model"
	"exam/pkg/idgen"
)

// CreateQuestion 创建题目。
func (s *Service) CreateQuestion(input model.Question) (*model.Question, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Question{
		ID:         input.ID,
		BankID:     input.BankID,
		Type:       input.Type,
		Stem:       input.Stem,
		Options:    input.Options,
		Answer:     input.Answer,
		Difficulty: input.Difficulty,
		Score:      input.Score,
		CreatedAt:  input.CreatedAt,
		UpdatedAt:  input.UpdatedAt,
	}
	if err := s.store.CreateQuestion(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListQuestions 分页查询题目。
func (s *Service) ListQuestions(filter model.QuestionFilter, page, size int) ([]*model.Question, int, error) {
	all := s.store.ListQuestions()
	matched := make([]*model.Question, 0, len(all))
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
		return []*model.Question{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetQuestion 按 ID 查询题目。
func (s *Service) GetQuestion(id string) (*model.Question, error) {
	return s.store.GetQuestion(id)
}

// UpdateQuestion 更新题目可编辑字段。
func (s *Service) UpdateQuestion(id string, patch model.Question) (*model.Question, error) {
	exist, err := s.store.GetQuestion(id)
	if err != nil {
		return nil, err
	}
	exist.BankID = patch.BankID
	exist.Type = patch.Type
	exist.Stem = patch.Stem
	exist.Options = patch.Options
	exist.Answer = patch.Answer
	exist.Difficulty = patch.Difficulty
	exist.Score = patch.Score
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateQuestion(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteQuestion 删除题目。
func (s *Service) DeleteQuestion(id string) error {
	return s.store.DeleteQuestion(id)
}

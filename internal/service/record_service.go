package service

import (
	"sort"
	"time"

	"exam/internal/model"
	"exam/pkg/idgen"
)

// CreateRecord 创建答题记录。
func (s *Service) CreateRecord(input model.Record) (*model.Record, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Record{
		ID:          input.ID,
		ExamID:      input.ExamID,
		QuestionID:  input.QuestionID,
		GivenAnswer: input.GivenAnswer,
		Correct:     input.Correct,
		Score:       input.Score,
		CreatedAt:   input.CreatedAt,
		UpdatedAt:   input.UpdatedAt,
	}
	if err := s.store.CreateRecord(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListRecords 分页查询答题记录。
func (s *Service) ListRecords(filter model.RecordFilter, page, size int) ([]*model.Record, int, error) {
	all := s.store.ListRecords()
	matched := make([]*model.Record, 0, len(all))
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
		return []*model.Record{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetRecord 按 ID 查询答题记录。
func (s *Service) GetRecord(id string) (*model.Record, error) {
	return s.store.GetRecord(id)
}

// UpdateRecord 更新答题记录可编辑字段。
func (s *Service) UpdateRecord(id string, patch model.Record) (*model.Record, error) {
	exist, err := s.store.GetRecord(id)
	if err != nil {
		return nil, err
	}
	exist.ExamID = patch.ExamID
	exist.QuestionID = patch.QuestionID
	exist.GivenAnswer = patch.GivenAnswer
	exist.Correct = patch.Correct
	exist.Score = patch.Score
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateRecord(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteRecord 删除答题记录。
func (s *Service) DeleteRecord(id string) error {
	return s.store.DeleteRecord(id)
}

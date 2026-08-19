package service

import (
	"sort"
	"time"

	"exam/internal/model"
	"exam/pkg/idgen"
)

// CreateExam 创建考试。
func (s *Service) CreateExam(input model.Exam) (*model.Exam, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Exam{
		ID:        input.ID,
		PaperID:   input.PaperID,
		Candidate: input.Candidate,
		Status:    input.Status,
		Score:     input.Score,
		CreatedAt: input.CreatedAt,
		UpdatedAt: input.UpdatedAt,
	}
	if err := s.store.CreateExam(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListExams 分页查询考试。
func (s *Service) ListExams(filter model.ExamFilter, page, size int) ([]*model.Exam, int, error) {
	all := s.store.ListExams()
	matched := make([]*model.Exam, 0, len(all))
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
		return []*model.Exam{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetExam 按 ID 查询考试。
func (s *Service) GetExam(id string) (*model.Exam, error) {
	return s.store.GetExam(id)
}

// UpdateExam 更新考试可编辑字段。
func (s *Service) UpdateExam(id string, patch model.Exam) (*model.Exam, error) {
	exist, err := s.store.GetExam(id)
	if err != nil {
		return nil, err
	}
	exist.PaperID = patch.PaperID
	exist.Candidate = patch.Candidate
	exist.Status = patch.Status
	exist.Score = patch.Score
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateExam(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteExam 删除考试。
func (s *Service) DeleteExam(id string) error {
	return s.store.DeleteExam(id)
}

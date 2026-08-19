package service

import (
	"sort"
	"time"

	"exam/internal/model"
	"exam/pkg/idgen"
)

// ComposePaper 按题库自动组卷：挑选指定数量的题目并计算总分。
func (s *Service) ComposePaper(title, bankID, difficulty string, count, duration int) (*model.Paper, error) {
	if _, err := s.store.GetBank(bankID); err != nil {
		return nil, err
	}
	if count <= 0 {
		return nil, model.NewValidationError("count", "题目数量必须大于0")
	}
	if duration <= 0 {
		return nil, model.NewValidationError("duration", "时长必须大于0")
	}
	questions := s.store.ListQuestions()
	sort.SliceStable(questions, func(i, j int) bool { return questions[i].CreatedAt.Before(questions[j].CreatedAt) })
	var picked []string
	total := 0
	for _, q := range questions {
		if q.BankID != bankID {
			continue
		}
		if difficulty != "" && q.Difficulty != difficulty {
			continue
		}
		if len(picked) >= count {
			break
		}
		picked = append(picked, q.ID)
		total += q.Score
	}
	if len(picked) < count {
		return nil, model.NewValidationError("count", "题库中符合条件的题目不足")
	}
	return s.CreatePaper(model.Paper{
		Title:       title,
		BankID:      bankID,
		QuestionIDs: picked,
		TotalScore:  total,
		Duration:    duration,
	})
}

// SubmitAnswer 提交一道题的作答并即时判定对错。
func (s *Service) SubmitAnswer(examID, questionID, given string) (*model.Record, error) {
	exam, err := s.store.GetExam(examID)
	if err != nil {
		return nil, err
	}
	if exam.Status != "pending" {
		return nil, model.NewValidationError("status", "考试已判分，无法继续作答")
	}
	q, err := s.store.GetQuestion(questionID)
	if err != nil {
		return nil, err
	}
	rec := &model.Record{
		ID:          idgen.Hex(),
		ExamID:      examID,
		QuestionID:  questionID,
		GivenAnswer: given,
		Correct:     given == q.Answer,
		Score:       0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if rec.Correct {
		rec.Score = q.Score
	}
	if err := s.store.CreateRecord(rec); err != nil {
		return nil, err
	}
	return rec, nil
}

// GradeExam 判分：汇总答题记录得分，标记考试已判分。
func (s *Service) GradeExam(examID string) (*model.Exam, error) {
	exam, err := s.store.GetExam(examID)
	if err != nil {
		return nil, err
	}
	total := 0
	for _, r := range s.store.ListRecords() {
		if r.ExamID == examID {
			total += r.Score
		}
	}
	exam.Score = total
	exam.Status = "graded"
	exam.UpdatedAt = time.Now()
	if err := s.store.UpdateExam(exam); err != nil {
		return nil, err
	}
	return exam, nil
}

// BankStats 题库统计。
type BankStats struct {
	QuestionCount int            `json:"question_count"`
	ByType        map[string]int `json:"by_type"`
	ByDifficulty  map[string]int `json:"by_difficulty"`
}

func (s *Service) BankStats(bankID string) (*BankStats, error) {
	if _, err := s.store.GetBank(bankID); err != nil {
		return nil, err
	}
	st := &BankStats{ByType: map[string]int{}, ByDifficulty: map[string]int{}}
	for _, q := range s.store.ListQuestions() {
		if q.BankID != bankID {
			continue
		}
		st.QuestionCount++
		st.ByType[q.Type]++
		st.ByDifficulty[q.Difficulty]++
	}
	return st, nil
}

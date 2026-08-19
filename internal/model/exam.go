package model

import (
	"strings"
	"time"
)

// Exam 考试领域模型。
type Exam struct {
	ID        string    `json:"id"`
	PaperID   string    `json:"paper_id"`
	Candidate string    `json:"candidate"`
	Status    string    `json:"status"`
	Score     int       `json:"score"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Exam) Validate() error {
	e.PaperID = strings.TrimSpace(e.PaperID)
	if e.PaperID == "" {
		return NewValidationError("paper_id", "试卷ID不能为空")
	}
	e.Candidate = strings.TrimSpace(e.Candidate)
	if e.Candidate == "" {
		return NewValidationError("candidate", "考生不能为空")
	}
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = "pending"
	}
	if e.Status != "pending" && e.Status != "graded" {
		return NewValidationError("status", "状态取值不合法")
	}
	if e.Score < 0 {
		return NewValidationError("score", "得分不能为负")
	}
	return nil
}

// ExamFilter 查询过滤条件。
type ExamFilter struct {
	PaperID   string
	Candidate string
	Status    string
}

// Match 判断实体是否命中过滤条件。
func (f ExamFilter) Match(e *Exam) bool {
	if f.PaperID != "" && e.PaperID != f.PaperID {
		return false
	}
	if f.Candidate != "" {
		k := strings.ToLower(strings.TrimSpace(f.Candidate))
		if k != "" && !strings.Contains(strings.ToLower(e.Candidate), k) {
			return false
		}
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}

package model

import (
	"time"
	"strings"
)


// Record 答题记录领域模型。
type Record struct {
	ID string `json:"id"`
	ExamID string `json:"exam_id"`
	QuestionID string `json:"question_id"`
	GivenAnswer string `json:"given_answer"`
	Correct bool `json:"correct"`
	Score int `json:"score"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Record) Validate() error {
	e.ExamID = strings.TrimSpace(e.ExamID)
	if e.ExamID == "" { return NewValidationError("exam_id", "考试ID不能为空") }
	e.QuestionID = strings.TrimSpace(e.QuestionID)
	if e.QuestionID == "" { return NewValidationError("question_id", "题目ID不能为空") }
	e.GivenAnswer = strings.TrimSpace(e.GivenAnswer)
	if e.Score < 0 { return NewValidationError("score", "得分不能为负") }
	return nil
}

// RecordFilter 查询过滤条件。
type RecordFilter struct {
	ExamID string
}

// Match 判断实体是否命中过滤条件。
func (f RecordFilter) Match(e *Record) bool {
	if f.ExamID != "" && e.ExamID != f.ExamID { return false }
	return true
}

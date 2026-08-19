package model

import (
	"time"
	"strings"
)


// Paper 试卷领域模型。
type Paper struct {
	ID string `json:"id"`
	Title string `json:"title"`
	BankID string `json:"bank_id"`
	QuestionIDs []string `json:"question_ids"`
	TotalScore int `json:"total_score"`
	Duration int `json:"duration"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Paper) Validate() error {
	e.Title = strings.TrimSpace(e.Title)
	if e.Title == "" { return NewValidationError("title", "试卷标题不能为空") }
	e.BankID = strings.TrimSpace(e.BankID)
	if e.BankID == "" { return NewValidationError("bank_id", "题库ID不能为空") }
	if e.TotalScore < 0 { return NewValidationError("total_score", "总分不能为负") }
	if e.Duration <= 0 { return NewValidationError("duration", "时长(分钟)必须大于0") }
	return nil
}

// PaperFilter 查询过滤条件。
type PaperFilter struct {
	Title string
	BankID string
}

// Match 判断实体是否命中过滤条件。
func (f PaperFilter) Match(e *Paper) bool {
	if f.Title != "" {
		k := strings.ToLower(strings.TrimSpace(f.Title))
		if k != "" && !strings.Contains(strings.ToLower(e.Title), k) { return false }
	}
	if f.BankID != "" && e.BankID != f.BankID { return false }
	return true
}

package model

import (
	"strings"
	"time"
)

// Question 题目领域模型。
type Question struct {
	ID         string    `json:"id"`
	BankID     string    `json:"bank_id"`
	Type       string    `json:"type"`
	Stem       string    `json:"stem"`
	Options    []string  `json:"options"`
	Answer     string    `json:"answer"`
	Difficulty string    `json:"difficulty"`
	Score      int       `json:"score"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Question) Validate() error {
	e.BankID = strings.TrimSpace(e.BankID)
	if e.BankID == "" {
		return NewValidationError("bank_id", "题库ID不能为空")
	}
	e.Type = strings.TrimSpace(e.Type)
	if e.Type == "" {
		return NewValidationError("type", "题型不能为空")
	}
	if e.Type != "single" && e.Type != "multi" && e.Type != "judge" {
		return NewValidationError("type", "题型取值不合法")
	}
	e.Stem = strings.TrimSpace(e.Stem)
	if e.Stem == "" {
		return NewValidationError("stem", "题干不能为空")
	}
	if len(e.Options) == 0 {
		return NewValidationError("options", "选项不能为空")
	}
	e.Answer = strings.TrimSpace(e.Answer)
	if e.Answer == "" {
		return NewValidationError("answer", "答案不能为空")
	}
	e.Difficulty = strings.TrimSpace(e.Difficulty)
	if e.Difficulty == "" {
		e.Difficulty = "medium"
	}
	if e.Difficulty != "easy" && e.Difficulty != "medium" && e.Difficulty != "hard" {
		return NewValidationError("difficulty", "难度取值不合法")
	}
	if e.Score <= 0 {
		return NewValidationError("score", "分值必须大于0")
	}
	return nil
}

// QuestionFilter 查询过滤条件。
type QuestionFilter struct {
	BankID     string
	Type       string
	Stem       string
	Difficulty string
}

// Match 判断实体是否命中过滤条件。
func (f QuestionFilter) Match(e *Question) bool {
	if f.BankID != "" && e.BankID != f.BankID {
		return false
	}
	if f.Type != "" && e.Type != f.Type {
		return false
	}
	if f.Stem != "" {
		k := strings.ToLower(strings.TrimSpace(f.Stem))
		if k != "" && !strings.Contains(strings.ToLower(e.Stem), k) {
			return false
		}
	}
	if f.Difficulty != "" && e.Difficulty != f.Difficulty {
		return false
	}
	return true
}

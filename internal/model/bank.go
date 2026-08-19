package model

import (
	"time"
	"strings"
)


// Bank 题库领域模型。
type Bank struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Subject string `json:"subject"`
	Description string `json:"description"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Bank) Validate() error {
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" { return NewValidationError("name", "题库名称不能为空") }
	e.Subject = strings.TrimSpace(e.Subject)
	if e.Subject == "" { return NewValidationError("subject", "科目不能为空") }
	e.Description = strings.TrimSpace(e.Description)
	return nil
}

// BankFilter 查询过滤条件。
type BankFilter struct {
	Name string
	Subject string
}

// Match 判断实体是否命中过滤条件。
func (f BankFilter) Match(e *Bank) bool {
	if f.Name != "" {
		k := strings.ToLower(strings.TrimSpace(f.Name))
		if k != "" && !strings.Contains(strings.ToLower(e.Name), k) { return false }
	}
	if f.Subject != "" && e.Subject != f.Subject { return false }
	return true
}

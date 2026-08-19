// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"exam/internal/model"
)

var (
	// ErrNotFound 记录不存在。
	ErrNotFound = errors.New("记录不存在")
	// ErrConflict 记录已存在或状态冲突。
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateBank(e *model.Bank) error
	GetBank(id string) (*model.Bank, error)
	GetBankByName(v string) (*model.Bank, error)
	ListBanks() []*model.Bank
	UpdateBank(e *model.Bank) error
	DeleteBank(id string) error
	CreateQuestion(e *model.Question) error
	GetQuestion(id string) (*model.Question, error)
	ListQuestions() []*model.Question
	UpdateQuestion(e *model.Question) error
	DeleteQuestion(id string) error
	CreatePaper(e *model.Paper) error
	GetPaper(id string) (*model.Paper, error)
	ListPapers() []*model.Paper
	UpdatePaper(e *model.Paper) error
	DeletePaper(id string) error
	CreateExam(e *model.Exam) error
	GetExam(id string) (*model.Exam, error)
	ListExams() []*model.Exam
	UpdateExam(e *model.Exam) error
	DeleteExam(id string) error
	CreateRecord(e *model.Record) error
	GetRecord(id string) (*model.Record, error)
	ListRecords() []*model.Record
	UpdateRecord(e *model.Record) error
	DeleteRecord(id string) error
}

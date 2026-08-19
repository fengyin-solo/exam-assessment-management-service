package store

import (
	"sync"

	"exam/internal/model"
)

// MemoryStore 内存数据存储实现。
type MemoryStore struct {
	mu sync.RWMutex
	bank map[string]*model.Bank
	question map[string]*model.Question
	paper map[string]*model.Paper
	exam map[string]*model.Exam
	record map[string]*model.Record
}

// NewMemoryStore 创建空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		bank: make(map[string]*model.Bank),
		question: make(map[string]*model.Question),
		paper: make(map[string]*model.Paper),
		exam: make(map[string]*model.Exam),
		record: make(map[string]*model.Record),
	}
}

var _ Store = (*MemoryStore)(nil)

package service

import (
	"testing"

	"exam/internal/config"
	"exam/internal/model"
	"exam/internal/store"
	"exam/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestService_Bank(t *testing.T) {
	s := newTestService()
	created, err := s.CreateBank(model.Bank{Name: "test", Subject: "test", Description: "test",})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetBank(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListBanks(model.BankFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateBank(created.ID, model.Bank{Name: "test", Subject: "test", Description: "test",})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteBank(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetBank(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Question(t *testing.T) {
	s := newTestService()
	created, err := s.CreateQuestion(model.Question{BankID: "test", Type: "single", Stem: "test", Options: []string{"a", "b"}, Answer: "test", Difficulty: "easy", Score: 10,})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetQuestion(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListQuestions(model.QuestionFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateQuestion(created.ID, model.Question{BankID: "test", Type: "single", Stem: "test", Options: []string{"a", "b"}, Answer: "test", Difficulty: "easy", Score: 10,})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteQuestion(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetQuestion(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Paper(t *testing.T) {
	s := newTestService()
	created, err := s.CreatePaper(model.Paper{Title: "test", BankID: "test", QuestionIDs: []string{"a", "b"}, TotalScore: 10, Duration: 10,})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetPaper(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListPapers(model.PaperFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdatePaper(created.ID, model.Paper{Title: "test", BankID: "test", QuestionIDs: []string{"a", "b"}, TotalScore: 10, Duration: 10,})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeletePaper(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetPaper(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Exam(t *testing.T) {
	s := newTestService()
	created, err := s.CreateExam(model.Exam{PaperID: "test", Candidate: "test", Status: "pending", Score: 10,})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetExam(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListExams(model.ExamFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateExam(created.ID, model.Exam{PaperID: "test", Candidate: "test", Status: "pending", Score: 10,})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteExam(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetExam(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Record(t *testing.T) {
	s := newTestService()
	created, err := s.CreateRecord(model.Record{ExamID: "test", QuestionID: "test", GivenAnswer: "test", Correct: true, Score: 10,})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetRecord(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListRecords(model.RecordFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateRecord(created.ID, model.Record{ExamID: "test", QuestionID: "test", GivenAnswer: "test", Correct: true, Score: 10,})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteRecord(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetRecord(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

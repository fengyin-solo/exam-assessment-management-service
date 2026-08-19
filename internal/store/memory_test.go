package store

import (
	"testing"

	"exam/internal/model"
)

func TestMemoryStore_Bank(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Bank{ID: "id1", Name: "test", Subject: "test", Description: "test",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateBank(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetBank("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetBank("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListBanks()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetBank("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateBank(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateBank(&model.Bank{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteBank("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetBank("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Bank_Unique(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Bank{ID: "a", Name: "test", Subject: "test", Description: "test",}
	b := &model.Bank{ID: "b", Name: "test", Subject: "test", Description: "test",}
	if err := s.CreateBank(a); err != nil {
		t.Fatalf("create a: %v", err)
	}
	if err := s.CreateBank(b); err != ErrConflict {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
func TestMemoryStore_Question(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Question{ID: "id1", BankID: "test", Type: "single", Stem: "test", Options: []string{"a", "b"}, Answer: "test", Difficulty: "easy", Score: 10,}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateQuestion(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetQuestion("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetQuestion("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListQuestions()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetQuestion("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateQuestion(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateQuestion(&model.Question{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteQuestion("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetQuestion("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Paper(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Paper{ID: "id1", Title: "test", BankID: "test", QuestionIDs: []string{"a", "b"}, TotalScore: 10, Duration: 10,}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreatePaper(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetPaper("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetPaper("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListPapers()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetPaper("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdatePaper(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdatePaper(&model.Paper{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeletePaper("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetPaper("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Exam(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Exam{ID: "id1", PaperID: "test", Candidate: "test", Status: "pending", Score: 10,}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateExam(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetExam("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetExam("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListExams()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetExam("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateExam(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateExam(&model.Exam{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteExam("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetExam("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Record(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Record{ID: "id1", ExamID: "test", QuestionID: "test", GivenAnswer: "test", Correct: true, Score: 10,}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateRecord(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetRecord("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetRecord("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListRecords()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetRecord("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateRecord(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateRecord(&model.Record{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteRecord("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetRecord("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}

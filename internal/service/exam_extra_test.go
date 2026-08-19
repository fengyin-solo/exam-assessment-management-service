package service

import (
	"testing"

	"exam/internal/model"
)

func TestService_ComposeAndGrade(t *testing.T) {
	s := newTestService()
	b, _ := s.CreateBank(model.Bank{Name: "Go题库", Subject: "Go"})
	for i, ans := range []string{"A", "B"} {
		_, err := s.CreateQuestion(model.Question{
			BankID: b.ID, Type: "single", Stem: "题目", Options: []string{"A", "B", "C", "D"},
			Answer: ans, Difficulty: "easy", Score: 10,
		})
		if err != nil {
			t.Fatalf("create question %d: %v", i, err)
		}
	}
	p, err := s.ComposePaper("期中", b.ID, "easy", 2, 60)
	if err != nil {
		t.Fatalf("compose: %v", err)
	}
	if p.TotalScore != 20 || len(p.QuestionIDs) != 2 {
		t.Fatalf("unexpected paper: %+v", p)
	}
	e, _ := s.CreateExam(model.Exam{PaperID: p.ID, Candidate: "张三"})
	if _, err := s.SubmitAnswer(e.ID, p.QuestionIDs[0], "A"); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := s.SubmitAnswer(e.ID, p.QuestionIDs[1], "X"); err != nil {
		t.Fatalf("submit: %v", err)
	}
	graded, err := s.GradeExam(e.ID)
	if err != nil {
		t.Fatalf("grade: %v", err)
	}
	if graded.Score != 10 || graded.Status != "graded" {
		t.Fatalf("unexpected grade: %+v", graded)
	}
}

func TestService_BankStats(t *testing.T) {
	s := newTestService()
	b, _ := s.CreateBank(model.Bank{Name: "题库", Subject: "Java"})
	_, _ = s.CreateQuestion(model.Question{BankID: b.ID, Type: "judge", Stem: "S", Options: []string{"对", "错"}, Answer: "对", Difficulty: "hard", Score: 5})
	st, err := s.BankStats(b.ID)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if st.QuestionCount != 1 || st.ByType["judge"] != 1 || st.ByDifficulty["hard"] != 1 {
		t.Fatalf("unexpected stats: %+v", st)
	}
}

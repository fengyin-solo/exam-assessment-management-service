package handler

import (
	"net/http"

	"exam/pkg/httpx"
)

func (s *Server) registerExamExtraRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/exams/{id}/answers", s.submitAnswer)
	mux.HandleFunc("POST /api/exams/{id}/grade", s.gradeExam)
	mux.HandleFunc("GET /api/banks/{id}/stats", s.bankStats)
}

type submitAnswerRequest struct {
	QuestionID string `json:"question_id"`
	Answer     string `json:"answer"`
}

func (s *Server) submitAnswer(w http.ResponseWriter, r *http.Request) {
	var req submitAnswerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rec, err := s.svc.SubmitAnswer(r.PathValue("id"), req.QuestionID, req.Answer)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, rec)
}

func (s *Server) gradeExam(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GradeExam(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) bankStats(w http.ResponseWriter, r *http.Request) {
	st, err := s.svc.BankStats(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, st)
}

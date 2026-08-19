package handler

import (
	"net/http"

	"exam/internal/model"
	"exam/pkg/httpx"
)

// registerQuestionRoutes 注册题目路由。
func (s *Server) registerQuestionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/questions", s.createQuestion)
	mux.HandleFunc("GET /api/questions", s.listQuestions)
	mux.HandleFunc("GET /api/questions/{id}", s.getQuestion)
	mux.HandleFunc("PUT /api/questions/{id}", s.updateQuestion)
	mux.HandleFunc("DELETE /api/questions/{id}", s.deleteQuestion)

}

type createQuestionRequest struct {
	BankID string `json:"bank_id"`
	Type string `json:"type"`
	Stem string `json:"stem"`
	Options []string `json:"options"`
	Answer string `json:"answer"`
	Difficulty string `json:"difficulty"`
	Score int `json:"score"`
}

func (s *Server) createQuestion(w http.ResponseWriter, r *http.Request) {
	var req createQuestionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateQuestion(model.Question{
		BankID: req.BankID,
		Type: req.Type,
		Stem: req.Stem,
		Options: req.Options,
		Answer: req.Answer,
		Difficulty: req.Difficulty,
		Score: req.Score,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listQuestions(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.QuestionFilter{
		BankID: r.URL.Query().Get("bank_id"),
		Type: r.URL.Query().Get("type"),
		Stem: r.URL.Query().Get("stem"),
		Difficulty: r.URL.Query().Get("difficulty"),
	}
	items, total, err := s.svc.ListQuestions(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getQuestion(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetQuestion(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateQuestionRequest struct {
	BankID string `json:"bank_id"`
	Type string `json:"type"`
	Stem string `json:"stem"`
	Options []string `json:"options"`
	Answer string `json:"answer"`
	Difficulty string `json:"difficulty"`
	Score int `json:"score"`
}

func (s *Server) updateQuestion(w http.ResponseWriter, r *http.Request) {
	var req updateQuestionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateQuestion(r.PathValue("id"), model.Question{
		BankID: req.BankID,
		Type: req.Type,
		Stem: req.Stem,
		Options: req.Options,
		Answer: req.Answer,
		Difficulty: req.Difficulty,
		Score: req.Score,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteQuestion(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteQuestion(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

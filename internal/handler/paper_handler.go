package handler

import (
	"net/http"

	"exam/internal/model"
	"exam/pkg/httpx"
)

// registerPaperRoutes 注册试卷路由。
func (s *Server) registerPaperRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/papers", s.createPaper)
	mux.HandleFunc("GET /api/papers", s.listPapers)
	mux.HandleFunc("GET /api/papers/{id}", s.getPaper)
	mux.HandleFunc("PUT /api/papers/{id}", s.updatePaper)
	mux.HandleFunc("DELETE /api/papers/{id}", s.deletePaper)

}

type createPaperRequest struct {
	Title string `json:"title"`
	BankID string `json:"bank_id"`
	QuestionIDs []string `json:"question_ids"`
	TotalScore int `json:"total_score"`
	Duration int `json:"duration"`
}

func (s *Server) createPaper(w http.ResponseWriter, r *http.Request) {
	var req createPaperRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreatePaper(model.Paper{
		Title: req.Title,
		BankID: req.BankID,
		QuestionIDs: req.QuestionIDs,
		TotalScore: req.TotalScore,
		Duration: req.Duration,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listPapers(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PaperFilter{
		Title: r.URL.Query().Get("title"),
		BankID: r.URL.Query().Get("bank_id"),
	}
	items, total, err := s.svc.ListPapers(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPaper(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetPaper(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updatePaperRequest struct {
	Title string `json:"title"`
	BankID string `json:"bank_id"`
	QuestionIDs []string `json:"question_ids"`
	TotalScore int `json:"total_score"`
	Duration int `json:"duration"`
}

func (s *Server) updatePaper(w http.ResponseWriter, r *http.Request) {
	var req updatePaperRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdatePaper(r.PathValue("id"), model.Paper{
		Title: req.Title,
		BankID: req.BankID,
		QuestionIDs: req.QuestionIDs,
		TotalScore: req.TotalScore,
		Duration: req.Duration,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deletePaper(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeletePaper(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

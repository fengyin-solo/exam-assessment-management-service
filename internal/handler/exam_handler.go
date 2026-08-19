package handler

import (
	"net/http"

	"exam/internal/model"
	"exam/pkg/httpx"
)

// registerExamRoutes 注册考试路由。
func (s *Server) registerExamRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/exams", s.createExam)
	mux.HandleFunc("GET /api/exams", s.listExams)
	mux.HandleFunc("GET /api/exams/{id}", s.getExam)
	mux.HandleFunc("PUT /api/exams/{id}", s.updateExam)
	mux.HandleFunc("DELETE /api/exams/{id}", s.deleteExam)

}

type createExamRequest struct {
	PaperID string `json:"paper_id"`
	Candidate string `json:"candidate"`
	Status string `json:"status"`
	Score int `json:"score"`
}

func (s *Server) createExam(w http.ResponseWriter, r *http.Request) {
	var req createExamRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateExam(model.Exam{
		PaperID: req.PaperID,
		Candidate: req.Candidate,
		Status: req.Status,
		Score: req.Score,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listExams(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ExamFilter{
		PaperID: r.URL.Query().Get("paper_id"),
		Candidate: r.URL.Query().Get("candidate"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListExams(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getExam(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetExam(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateExamRequest struct {
	PaperID string `json:"paper_id"`
	Candidate string `json:"candidate"`
	Status string `json:"status"`
	Score int `json:"score"`
}

func (s *Server) updateExam(w http.ResponseWriter, r *http.Request) {
	var req updateExamRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateExam(r.PathValue("id"), model.Exam{
		PaperID: req.PaperID,
		Candidate: req.Candidate,
		Status: req.Status,
		Score: req.Score,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteExam(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteExam(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

package handler

import (
	"net/http"

	"exam/internal/model"
	"exam/pkg/httpx"
)

// registerRecordRoutes 注册答题记录路由。
func (s *Server) registerRecordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/records", s.createRecord)
	mux.HandleFunc("GET /api/records", s.listRecords)
	mux.HandleFunc("GET /api/records/{id}", s.getRecord)
	mux.HandleFunc("PUT /api/records/{id}", s.updateRecord)
	mux.HandleFunc("DELETE /api/records/{id}", s.deleteRecord)

}

type createRecordRequest struct {
	ExamID string `json:"exam_id"`
	QuestionID string `json:"question_id"`
	GivenAnswer string `json:"given_answer"`
	Correct bool `json:"correct"`
	Score int `json:"score"`
}

func (s *Server) createRecord(w http.ResponseWriter, r *http.Request) {
	var req createRecordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateRecord(model.Record{
		ExamID: req.ExamID,
		QuestionID: req.QuestionID,
		GivenAnswer: req.GivenAnswer,
		Correct: req.Correct,
		Score: req.Score,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listRecords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RecordFilter{
		ExamID: r.URL.Query().Get("exam_id"),
	}
	items, total, err := s.svc.ListRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRecord(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetRecord(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateRecordRequest struct {
	ExamID string `json:"exam_id"`
	QuestionID string `json:"question_id"`
	GivenAnswer string `json:"given_answer"`
	Correct bool `json:"correct"`
	Score int `json:"score"`
}

func (s *Server) updateRecord(w http.ResponseWriter, r *http.Request) {
	var req updateRecordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateRecord(r.PathValue("id"), model.Record{
		ExamID: req.ExamID,
		QuestionID: req.QuestionID,
		GivenAnswer: req.GivenAnswer,
		Correct: req.Correct,
		Score: req.Score,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteRecord(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteRecord(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

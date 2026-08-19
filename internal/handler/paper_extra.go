package handler

import (
	"net/http"

	"exam/pkg/httpx"
)

func (s *Server) registerPaperExtraRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/papers/compose", s.composePaper)
}

type composePaperRequest struct {
	Title      string `json:"title"`
	BankID     string `json:"bank_id"`
	Difficulty string `json:"difficulty"`
	Count      int    `json:"count"`
	Duration   int    `json:"duration"`
}

func (s *Server) composePaper(w http.ResponseWriter, r *http.Request) {
	var req composePaperRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.ComposePaper(req.Title, req.BankID, req.Difficulty, req.Count, req.Duration)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

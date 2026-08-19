package handler

import (
	"net/http"

	"exam/internal/model"
	"exam/pkg/httpx"
)

// registerBankRoutes 注册题库路由。
func (s *Server) registerBankRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/banks", s.createBank)
	mux.HandleFunc("GET /api/banks", s.listBanks)
	mux.HandleFunc("GET /api/banks/{id}", s.getBank)
	mux.HandleFunc("PUT /api/banks/{id}", s.updateBank)
	mux.HandleFunc("DELETE /api/banks/{id}", s.deleteBank)

}

type createBankRequest struct {
	Name string `json:"name"`
	Subject string `json:"subject"`
	Description string `json:"description"`
}

func (s *Server) createBank(w http.ResponseWriter, r *http.Request) {
	var req createBankRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateBank(model.Bank{
		Name: req.Name,
		Subject: req.Subject,
		Description: req.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listBanks(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.BankFilter{
		Name: r.URL.Query().Get("name"),
		Subject: r.URL.Query().Get("subject"),
	}
	items, total, err := s.svc.ListBanks(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getBank(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetBank(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateBankRequest struct {
	Name string `json:"name"`
	Subject string `json:"subject"`
	Description string `json:"description"`
}

func (s *Server) updateBank(w http.ResponseWriter, r *http.Request) {
	var req updateBankRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateBank(r.PathValue("id"), model.Bank{
		Name: req.Name,
		Subject: req.Subject,
		Description: req.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteBank(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteBank(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

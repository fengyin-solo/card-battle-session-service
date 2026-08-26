package handler

import (
	"net/http"

	"cardgame/internal/model"
	"cardgame/pkg/httpx"
)

func (s *Server) registerCardRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/cards", s.createCard)
	mux.HandleFunc("GET /api/cards", s.listCards)
	mux.HandleFunc("GET /api/cards/{id}", s.getCard)
	mux.HandleFunc("PUT /api/cards/{id}", s.updateCard)
	mux.HandleFunc("PUT /api/cards/{id}/status", s.updateCardStatus)
	mux.HandleFunc("DELETE /api/cards/{id}", s.deleteCard)
}

type createCardRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Rarity      string `json:"rarity"`
	Cost        int    `json:"cost"`
	Attack      int    `json:"attack"`
	Health      int    `json:"health"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (s *Server) createCard(w http.ResponseWriter, r *http.Request) {
	var req createCardRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateCard(model.Card{
		Name:        req.Name,
		Type:        req.Type,
		Rarity:      req.Rarity,
		Cost:        req.Cost,
		Attack:      req.Attack,
		Health:      req.Health,
		Description: req.Description,
		Status:      req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCards(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CardFilter{
		Type:    r.URL.Query().Get("type"),
		Rarity:  r.URL.Query().Get("rarity"),
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListCards(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetCard(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateCardRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Rarity      string `json:"rarity"`
	Cost        int    `json:"cost"`
	Attack      int    `json:"attack"`
	Health      int    `json:"health"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (s *Server) updateCard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCardRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateCard(id, model.Card{
		Name:        req.Name,
		Type:        req.Type,
		Rarity:      req.Rarity,
		Cost:        req.Cost,
		Attack:      req.Attack,
		Health:      req.Health,
		Description: req.Description,
		Status:      req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateCardStatusRequest struct {
	Status string `json:"status"`
}

func (s *Server) updateCardStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCardStatusRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateCardStatus(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCard(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

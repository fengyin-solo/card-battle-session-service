package handler

import (
	"net/http"

	"cardgame/internal/model"
	"cardgame/pkg/httpx"
)

func (s *Server) registerPlayerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/players", s.createPlayer)
	mux.HandleFunc("GET /api/players", s.listPlayers)
	mux.HandleFunc("GET /api/players/{id}", s.getPlayer)
	mux.HandleFunc("PUT /api/players/{id}", s.updatePlayer)
	mux.HandleFunc("DELETE /api/players/{id}", s.deletePlayer)
}

type createPlayerRequest struct {
	Name   string `json:"name"`
	Rating int    `json:"rating"`
}

func (s *Server) createPlayer(w http.ResponseWriter, r *http.Request) {
	var req createPlayerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreatePlayer(model.Player{Name: req.Name, Rating: req.Rating})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPlayers(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PlayerFilter{Keyword: r.URL.Query().Get("keyword")}
	items, total, err := s.svc.ListPlayers(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPlayer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := s.svc.GetPlayer(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

type updatePlayerRequest struct {
	Name   string `json:"name"`
	Rating int    `json:"rating"`
}

func (s *Server) updatePlayer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updatePlayerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdatePlayer(id, model.Player{Name: req.Name, Rating: req.Rating})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePlayer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeletePlayer(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

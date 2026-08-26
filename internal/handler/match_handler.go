package handler

import (
	"net/http"

	"cardgame/internal/model"
	"cardgame/pkg/httpx"
)

func (s *Server) registerMatchRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/matches", s.createMatch)
	mux.HandleFunc("GET /api/matches", s.listMatches)
	mux.HandleFunc("GET /api/matches/{id}", s.getMatch)
	mux.HandleFunc("PUT /api/matches/{id}", s.updateMatch)
	mux.HandleFunc("POST /api/matches/{id}/start", s.startMatch)
	mux.HandleFunc("POST /api/matches/{id}/finish", s.finishMatch)
	mux.HandleFunc("DELETE /api/matches/{id}", s.deleteMatch)
}

type createMatchRequest struct {
	PlayerAID string `json:"player_a_id"`
	PlayerBID string `json:"player_b_id"`
}

func (s *Server) createMatch(w http.ResponseWriter, r *http.Request) {
	var req createMatchRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	m, err := s.svc.CreateMatch(model.Match{PlayerAID: req.PlayerAID, PlayerBID: req.PlayerBID})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, m)
}

func (s *Server) listMatches(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.MatchFilter{
		Status:    r.URL.Query().Get("status"),
		PlayerAID: r.URL.Query().Get("player_a_id"),
		PlayerBID: r.URL.Query().Get("player_b_id"),
	}
	items, total, err := s.svc.ListMatches(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getMatch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	m, err := s.svc.GetMatch(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, m)
}

type updateMatchRequest struct {
	PlayerAID string `json:"player_a_id"`
	PlayerBID string `json:"player_b_id"`
}

func (s *Server) updateMatch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateMatchRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	m, err := s.svc.UpdateMatch(id, model.Match{PlayerAID: req.PlayerAID, PlayerBID: req.PlayerBID})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, m)
}

func (s *Server) startMatch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	m, err := s.svc.StartMatch(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, m)
}

type finishMatchRequest struct {
	WinnerID string `json:"winner_id"`
}

func (s *Server) finishMatch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req finishMatchRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	m, err := s.svc.FinishMatch(id, req.WinnerID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, m)
}

func (s *Server) deleteMatch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteMatch(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

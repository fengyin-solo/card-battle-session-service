package handler

import (
	"net/http"
	"strconv"

	"cardgame/internal/model"
	"cardgame/pkg/httpx"
)

func (s *Server) registerPlayRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/plays", s.createPlay)
	mux.HandleFunc("GET /api/plays", s.listPlays)
	mux.HandleFunc("GET /api/plays/{id}", s.getPlay)
	mux.HandleFunc("DELETE /api/plays/{id}", s.deletePlay)
	mux.HandleFunc("POST /api/plays/batch-delete", s.batchDeletePlays)
}

type createPlayRequest struct {
	MatchID  string `json:"match_id"`
	PlayerID string `json:"player_id"`
	CardID   string `json:"card_id"`
	Round    int    `json:"round"`
	Sequence int    `json:"sequence"`
}

func (s *Server) createPlay(w http.ResponseWriter, r *http.Request) {
	var req createPlayRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreatePlay(model.Play{
		MatchID:  req.MatchID,
		PlayerID: req.PlayerID,
		CardID:   req.CardID,
		Round:    req.Round,
		Sequence: req.Sequence,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPlays(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PlayFilter{
		MatchID:  r.URL.Query().Get("match_id"),
		PlayerID: r.URL.Query().Get("player_id"),
	}
	if v := r.URL.Query().Get("round"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			filter.Round = n
		}
	}
	items, total, err := s.svc.ListPlays(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPlay(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := s.svc.GetPlay(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePlay(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeletePlay(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) batchDeletePlays(w http.ResponseWriter, r *http.Request) {
	var req model.PlayBatchDelete
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	deleted, err := s.svc.BatchDeletePlays(req.IDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"deleted": deleted})
}

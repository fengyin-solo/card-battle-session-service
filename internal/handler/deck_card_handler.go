package handler

import (
	"net/http"

	"cardgame/internal/model"
	"cardgame/pkg/httpx"
)

func (s *Server) registerDeckCardRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/decks/{deck_id}/cards", s.createDeckCard)
	mux.HandleFunc("GET /api/decks/{deck_id}/cards", s.listDeckCards)
	mux.HandleFunc("PUT /api/deck-cards/{id}", s.updateDeckCard)
	mux.HandleFunc("DELETE /api/deck-cards/{id}", s.deleteDeckCard)
	mux.HandleFunc("POST /api/decks/{deck_id}/cards/batch", s.batchAdjustDeckCards)
}

type createDeckCardRequest struct {
	CardID string `json:"card_id"`
	Count  int    `json:"count"`
}

func (s *Server) createDeckCard(w http.ResponseWriter, r *http.Request) {
	deckID := r.PathValue("deck_id")
	var req createDeckCardRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	dc, err := s.svc.CreateDeckCard(model.DeckCard{DeckID: deckID, CardID: req.CardID, Count: req.Count})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, dc)
}

func (s *Server) listDeckCards(w http.ResponseWriter, r *http.Request) {
	deckID := r.PathValue("deck_id")
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.DeckCardFilter{DeckID: deckID}
	items, total, err := s.svc.ListDeckCards(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

type updateDeckCardRequest struct {
	Count int `json:"count"`
}

func (s *Server) updateDeckCard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateDeckCardRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	dc, err := s.svc.UpdateDeckCard(id, model.DeckCard{Count: req.Count})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, dc)
}

func (s *Server) deleteDeckCard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteDeckCard(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) batchAdjustDeckCards(w http.ResponseWriter, r *http.Request) {
	deckID := r.PathValue("deck_id")
	var req model.DeckCardBatchAdjust
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if err := s.svc.BatchAdjustDeckCards(deckID, req.Adjustments); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]string{"status": "ok"})
}

package handler

import (
	"net/http"

	"cardgame/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/overview", s.overview)
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.Overview()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

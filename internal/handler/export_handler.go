package handler

import (
	"net/http"

	"onlineedu/pkg/httpx"
)

func (s *Server) registerExportRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/export/summary", requireRole(s.exportSummary, "admin"))
}

func (s *Server) exportSummary(w http.ResponseWriter, r *http.Request) {
	summary := s.svc.ExportSummary()
	httpx.OK(w, summary)
}

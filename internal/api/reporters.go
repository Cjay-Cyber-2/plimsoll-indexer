package api

import (
	"encoding/json"
	"net/http"
	"github.com/go-chi/chi/v5"
)

// HandleListReporterAssets lists all assets a reporter covers.
func (s *Server) HandleListReporterAssets(w http.ResponseWriter, r *http.Request) {
	address := chi.URLParam(r, "address")
	assets, err := s.db.GetAssetsForReporter(r.Context(), address)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(assets)
}

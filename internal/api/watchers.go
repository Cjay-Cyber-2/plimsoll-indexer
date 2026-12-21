package api

import (
	"encoding/json"
	"net/http"
	"github.com/go-chi/chi/v5"
)

// HandleListAssetWatchers lists watchers subscribed to an asset.
func (s *Server) HandleListAssetWatchers(w http.ResponseWriter, r *http.Request) {
	sac := chi.URLParam(r, "sac")
	watchers, err := s.db.GetWatchersForAsset(r.Context(), sac)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(watchers)
}

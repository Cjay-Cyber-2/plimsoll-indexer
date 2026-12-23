package api

import (
	"encoding/json"
	"net/http"
	"strings"
)

// HandleListAssetWatchers lists watchers subscribed to an asset.
func (s *Server) HandleListAssetWatchers(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	var sac string
	for i, p := range parts {
		if p == "assets" && i+1 < len(parts) {
			sac = parts[i+1]
			break
		}
	}
	if sac == "" && len(parts) >= 3 {
		sac = parts[2]
	}
	watchers, err := s.Store.GetAssetWatchers(r.Context(), sac, 100, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(watchers)
}

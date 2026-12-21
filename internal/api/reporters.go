package api

import (
	"encoding/json"
	"net/http"
	"strings"
)

// HandleListReporterAssets lists all assets a reporter covers.
func (s *Server) HandleListReporterAssets(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	var address string
	for i, p := range parts {
		if p == "reporters" && i+1 < len(parts) {
			address = parts[i+1]
			break
		}
	}
	if address == "" && len(parts) >= 3 {
		address = parts[2]
	}
	assets, err := s.db.GetAssetsForReporter(r.Context(), address)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(assets)
}

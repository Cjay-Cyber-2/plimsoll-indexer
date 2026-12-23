package api

import (
	"net/http"
)

// HandleListAssetWatchers lists watchers subscribed to an asset.
func (s *Server) assetWatchers(w http.ResponseWriter, r *http.Request) {
	sac, ok := parseSAC(w, r)
	if !ok {
		return
		}
	limit, offset, ok := parseLimit(w, r), 0, true
	if !ok {
		return
	}
	if !s.requireAsset(w, r, sac) {
		return
	}
	watchers, err := s.Store.GetAssetWatchers(r.Context(), sac, limit, offset)
	if err != nil {
		s.fail(w, err)
		return
	}
	resp := map[string]any{
		"watchers": watchers,
	}
	if len(watchers) == limit {
		resp["next_offset"] = offset + len(watchers)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) HandleListAssetWatchers(w http.ResponseWriter, r *http.Request) {
	s.assetWatchers(w, r)
}

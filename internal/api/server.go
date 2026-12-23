package api

import (
	"net/http"
	"time"
)




func (s *Server) assetWatchers(w http.ResponseWriter, r *http.Request) {
	sac, err := parseSAC(r)
	if err != nil {
		serializeError(w, http.StatusBadRequest, "invalid_sac", err.Error())
		return
	}

	limit, offset, err := parseLimitOffset(r, 100, 1000)
	if err != nil {
		serializeError(w, http.StatusBadRequest, "invalid_limit_or_offset", err.Error())
		return
	}

	listed, err := s.store.IsAssetListed(r.Context(), sac)
	if err != nil {
		serializeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	if !listed {
		serializeError(w, http.StatusNotFound, "asset_not_found", "asset is not listed")
		return
	}

	watchers, err := s.store.GetAssetWatchers(r.Context(), sac, limit, offset)
	if err != nil {
		serializeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	resp := map[string]any{
		"watchers": watchers,
	}
	if len(watchers) == limit {
		resp["next_offset"] = offset + len(watchers)
	}
	serializeJSON(w, http.StatusOK, resp)
}
type Watcher struct {
	Address      string    `json:"address"`
	SubscribedAt time.Time `json:"subscribed_at"`
	Ledger       int64     `json:"ledger"`
}

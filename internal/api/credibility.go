package api

import (
	"net/http"
	"time"

	"github.com/plimsoll-protocol/plimsoll-indexer/internal/coverage"
)

type credibilityWeightJSON struct {
	Reporter       string    `json:"reporter"`
	Name           *string   `json:"name"`
	Tier           string    `json:"tier"`
	ReportCount    int       `json:"report_count"`
	LastReportAsOf time.Time `json:"last_report_as_of"`
	Stake          *string   `json:"stake"`
	WeightBps      *uint32   `json:"weight_bps"`
}

type credibilityWeightsJSON struct {
	SAC        string                  `json:"sac"`
	MinTier    string                  `json:"min_tier"`
	TotalStake string                  `json:"total_stake"`
	Reporters  []credibilityWeightJSON `json:"reporters"`
}

// credibilityWeights shows how the stake behind an asset's reserve reports is
// spread over the reporters who signed them. It describes the reporters and
// does not change the asset's coverage, which the contract does not weight.
func (s *Server) credibilityWeights(w http.ResponseWriter, r *http.Request) {
	sac, ok := parseSAC(w, r)
	if !ok {
		return
	}
	minTier, ok := parseTier(w, r)
	if !ok {
		return
	}
	if !s.requireAsset(w, r, sac) {
		return
	}
	stakes, err := s.Store.AssetReporterStakes(r.Context(), sac, minTier)
	if err != nil {
		s.fail(w, err)
		return
	}
	total, weights := coverage.CredibilityWeights(stakes)
	out := credibilityWeightsJSON{
		SAC:        sac,
		MinTier:    coverage.TierName(minTier),
		TotalStake: total.String(),
		Reporters:  make([]credibilityWeightJSON, 0, len(weights)),
	}
	for _, cw := range weights {
		item := credibilityWeightJSON{
			Reporter:       cw.Reporter,
			Name:           cw.Name,
			Tier:           coverage.TierName(cw.Tier),
			ReportCount:    cw.ReportCount,
			LastReportAsOf: cw.LastReportAsOf.UTC(),
			WeightBps:      cw.Bps,
		}
		if cw.Stake != nil {
			stake := cw.Stake.String()
			item.Stake = &stake
		}
		out.Reporters = append(out.Reporters, item)
	}
	writeJSON(w, http.StatusOK, out)
}
type reporterAssetJSON struct {
    SAC            string    `json:"sac"`
    Issuer         string    `json:"issuer"`
    Code           string    `json:"code"`
    Tier           string    `json:"tier"`
    ReportCount    int       `json:"report_count"`
    LastReportAsOf time.Time `json:"last_report_as_of"`
}

type reporterAssetsJSON struct {
    Assets []reporterAssetJSON `json:"assets"`
}

func isValidAddress(address string) bool {
	return len(address) == 56 && (address[0] == 'G' || address[0] == 'C' || address[0] == 'S' || address[0] == 'M')
}

func parseAddressParam(w http.ResponseWriter, r *http.Request, name string) (string, bool) {
	val := r.PathValue(name)
	if !isValidAddress(val) {
		writeError(w, http.StatusBadRequest, "invalid_address", "Invalid address parameter")
		return "", false
	}
	return val, true
}

func (s *Server) reporterAssets(w http.ResponseWriter, r *http.Request) {
    address, ok := parseAddressParam(w, r, "address")
    if !ok {
        return
    }
    if !s.requireReporter(w, r, address) {
        return
    }
    records, err := s.Store.ReporterAssets(r.Context(), address)
    if err != nil {
        s.fail(w, err)
        return
    }
    assets := make([]reporterAssetJSON, 0, len(records))
    for _, rec := range records {
        assets = append(assets, reporterAssetJSON{
            SAC:            rec.SAC,
            Issuer:         rec.Issuer,
            Code:           rec.Code,
            Tier:           coverage.TierName(rec.Tier),
            ReportCount:    rec.ReportCount,
            LastReportAsOf: rec.LastReportAsOf,
        })
    }
    writeJSON(w, http.StatusOK, reporterAssetsJSON{Assets: assets})
}

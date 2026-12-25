package store

import (
	"context"
	"strings"
	"testing"
)

// TestIndexOptimizationMigration checks issue #317: the indexes added by
// 0022_index_optimization.sql exist on a fresh database and the planner can use
// them for the queries they were added for.
func TestIndexOptimizationMigration(t *testing.T) {
	_, url := openStore(t)
	conn := connect(t, url)
	ctx := context.Background()

	want := []string{
		"reserve_reports_reporter_asof",
		"reserve_reports_doc_check_pending",
		"time_locked_actions_executable",
		"coverage_webhook_deliveries_webhook_order",
	}
	for _, name := range want {
		var valid bool
		err := conn.QueryRow(ctx, `
			SELECT i.indisvalid
			FROM pg_index i
			JOIN pg_class c ON c.oid = i.indexrelid
			JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE n.nspname = 'public' AND c.relname = $1`, name).Scan(&valid)
		if err != nil {
			t.Fatalf("index %s is missing: %v", name, err)
		}
		if !valid {
			t.Fatalf("index %s is not valid", name)
		}
	}

	seedReports(t, conn, 100, 100)

	// With sequential scans discouraged, the planner must pick the new
	// reporter/as_of index for the contributor query.
	if _, err := conn.Exec(ctx, `SET enable_seqscan = off`); err != nil {
		t.Fatal(err)
	}
	plan := queryPlan(t, conn, `
		SELECT sac, tier, amount::text, as_of, reporter, doc_uri
		FROM reserve_reports WHERE reporter = $1
		ORDER BY as_of DESC`, "GISS")
	if !strings.Contains(plan, "reserve_reports_reporter_asof") {
		t.Fatalf("reporter query does not use reserve_reports_reporter_asof:\n%s", plan)
	}

	plan = queryPlan(t, conn, `
		SELECT event_id, doc_uri, doc_hash FROM reserve_reports
		WHERE doc_check IS NULL AND doc_uri != ''
		ORDER BY posted_ledger DESC LIMIT 10`)
	if !strings.Contains(plan, "reserve_reports_doc_check_pending") {
		t.Fatalf("pending doc check query does not use reserve_reports_doc_check_pending:\n%s", plan)
	}
}

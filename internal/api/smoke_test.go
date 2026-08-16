package api_test

import (
	"net/http"
	"os"
	"strings"
	"testing"
)

// TestSmokeDump writes the body of every read route to a file so the exact numbers
// of the demo data set can be read off it. It only runs when SHOUHU_SMOKE is set,
// so it is a tool rather than part of the suite.
func TestSmokeDump(t *testing.T) {
	target := os.Getenv("SHOUHU_SMOKE")
	if target == "" {
		t.Skip("SHOUHU_SMOKE is not set")
	}
	server, _ := newServer(t)

	paths := []string{
		"/healthz",
		"/api/cells",
		"/api/cells/G-01",
		"/api/cells/G-05",
		"/api/cells/G-05/placement",
		"/api/cells/G-07/placement",
		"/api/cells/G-01/neighbours",
		"/api/species",
		"/api/species/SP-001",
		"/api/cameras",
		"/api/cameras/C-04",
		"/api/sightings",
		"/api/sightings?unreviewed=1",
		"/api/sightings?unnamed=1",
		"/api/patients",
		"/api/patients/R-001",
		"/api/patients/R-002",
		"/api/patients/R-005",
		"/api/threats",
		"/api/worklist",
		"/api/report/overview",
		"/api/report/species",
		"/api/report/grades",
		"/api/report/cells",
		"/api/report/hours",
		"/api/report/bands",
		"/api/report/placements",
		"/api/report/ledger",
		"/api/report/rings",
		"/api/report/room",
		"/api/report/threats",
		"/api/report/threat-kinds",
		"/api/report/watchlist",
		"/api/report/worklist",
	}

	var out strings.Builder
	for _, path := range paths {
		rec := do(t, server, http.MethodGet, path, "")
		out.WriteString("=== GET ")
		out.WriteString(path)
		out.WriteString(" -> ")
		out.WriteString(rec.Result().Status)
		out.WriteString("\n")
		out.WriteString(rec.Body.String())
	}

	// The two rounds are worth capturing too, in this order.
	for _, path := range []string{"/api/worklist/walk", "/api/sweep"} {
		rec := asWarden(t, server, http.MethodPost, path, "", "护林员甲")
		out.WriteString("=== POST ")
		out.WriteString(path)
		out.WriteString(" -> ")
		out.WriteString(rec.Result().Status)
		out.WriteString("\n")
		out.WriteString(rec.Body.String())
	}

	if err := os.WriteFile(target, []byte(out.String()), 0o644); err != nil {
		t.Fatalf("write %s: %v", target, err)
	}
}

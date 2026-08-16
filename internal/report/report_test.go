package report_test

import (
	"testing"

	"shouhu/internal/census"
	"shouhu/internal/grid"
	"shouhu/internal/model"
	"shouhu/internal/report"
	"shouhu/internal/rescue"
	"shouhu/internal/seed"
	"shouhu/internal/store"
	"shouhu/internal/worklist"
)

// newReport builds a report service on the demo data set.
func newReport(t *testing.T) (*report.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	grids := grid.New(st)
	censuses := census.New(st)
	rescues := rescue.New(st)
	worklists := worklist.New(st, grids)
	return report.New(st, grids, censuses, rescues, worklists), st
}

func TestOverviewOfTheDemoDataSet(t *testing.T) {
	service, _ := newReport(t)

	o := service.Overview()
	want := map[string][2]int{
		"day":              {o.Day, seed.Today},
		"cells":            {o.Cells, 7},
		"closed_cells":     {o.ClosedCells, 1},
		"area_ha":          {o.AreaHa, 1450},
		"cameras":          {o.Cameras, 8},
		"live_cameras":     {o.LiveCameras, 6},
		"usable_cameras":   {o.UsableCameras, 4},
		"species":          {o.Species, 7},
		"seen_species":     {o.SeenSpecies, 7},
		"watched_seen":     {o.WatchedSeen, 4},
		"frames":           {o.Frames, 17},
		"named_frames":     {o.NamedFrames, 12},
		"reviewed_frames":  {o.ReviewedFrames, 6},
		"pending_frames":   {o.PendingFrames, 11},
		"reviewed_percent": {o.ReviewedPercent(), 35},
		"head":             {o.Head, 40},
		"night_frames":     {o.NightFrames, 8},
		"patients":         {o.Patients, 5},
		"in_care":          {o.InCare, 1},
		"released":         {o.Released, 2},
		"threats":          {o.Threats, 6},
		"standing":         {o.StandingThreats, 4},
		"threat_weight":    {o.ThreatWeight, 18},
	}
	for name, pair := range want {
		if pair[0] != pair[1] {
			t.Errorf("%s = %d, want %d", name, pair[0], pair[1])
		}
	}
}

func TestOverviewOfEmptyBooks(t *testing.T) {
	st := store.New()
	grids := grid.New(st)
	censuses := census.New(st)
	rescues := rescue.New(st)
	service := report.New(st, grids, censuses, rescues, worklist.New(st, grids))

	o := service.Overview()
	if o.Cells != 0 || o.Cameras != 0 || o.Frames != 0 || o.Patients != 0 {
		t.Errorf("empty books came back with %+v", o)
	}
	if got := o.ReviewedPercent(); got != 0 {
		t.Errorf("ReviewedPercent of nothing = %d", got)
	}
	if got := len(service.Threats()); got != 0 {
		t.Errorf("%d threat row(s) on empty books", got)
	}
	if got := len(service.ThreatKinds()); got != 5 {
		t.Errorf("%d threat kind row(s) on empty books, want 5", got)
	}
	if got := len(service.Watchlist()); got != 0 {
		t.Errorf("%d watchlist row(s) on empty books", got)
	}
}

func TestThreatsPerCell(t *testing.T) {
	service, _ := newReport(t)

	rows := service.Threats()
	if len(rows) != 7 {
		t.Fatalf("%d threat row(s), want 7", len(rows))
	}

	want := []struct {
		cellID   string
		threats  int
		standing int
		weight   int
		worst    model.ThreatKind
	}{
		{seed.WestCellID, 2, 1, 8, model.ThreatSnare},
		{"G-02", 1, 1, 6, model.ThreatLogging},
		{seed.SouthCellID, 2, 2, 4, model.ThreatGrazing},
		{"G-01", 0, 0, 0, ""},
		{"G-03", 1, 0, 0, ""},
		{"G-04", 0, 0, 0, ""},
		{seed.ClosedCellID, 0, 0, 0, ""},
	}
	for i, tc := range want {
		row := rows[i]
		if row.CellID != tc.cellID {
			t.Errorf("row %d is about %s, want %s", i, row.CellID, tc.cellID)
			continue
		}
		if row.Threats != tc.threats || row.Standing != tc.standing || row.Weight != tc.weight {
			t.Errorf("%s = %d threat(s) / %d standing / weight %d, want %d / %d / %d",
				tc.cellID, row.Threats, row.Standing, row.Weight,
				tc.threats, tc.standing, tc.weight)
		}
		if row.WorstKind != tc.worst {
			t.Errorf("%s: the heaviest standing threat is %q, want %q",
				tc.cellID, row.WorstKind, tc.worst)
		}
	}
}

func TestThreatsAreSortedHeaviestFirst(t *testing.T) {
	service, _ := newReport(t)

	rows := service.Threats()
	for i := 1; i < len(rows); i++ {
		if rows[i-1].Weight < rows[i].Weight {
			t.Errorf("%s (weight %d) came before %s (weight %d)",
				rows[i-1].CellID, rows[i-1].Weight, rows[i].CellID, rows[i].Weight)
		}
		if rows[i-1].Weight == rows[i].Weight && rows[i-1].CellID >= rows[i].CellID {
			t.Errorf("%s came before %s at the same weight", rows[i-1].CellID, rows[i].CellID)
		}
	}
}

func TestThreatKinds(t *testing.T) {
	service, _ := newReport(t)

	rows := service.ThreatKinds()
	if len(rows) != 5 {
		t.Fatalf("%d threat kind row(s), want 5", len(rows))
	}
	want := []struct {
		kind     model.ThreatKind
		logged   int
		standing int
		weight   int
	}{
		{model.ThreatSnare, 2, 1, 8},
		{model.ThreatLogging, 1, 1, 6},
		{model.ThreatGrazing, 1, 1, 3},
		{model.ThreatInvasive, 1, 0, 0},
		{model.ThreatRubbish, 1, 1, 1},
	}
	for i, tc := range want {
		row := rows[i]
		if row.Kind != tc.kind {
			t.Errorf("row %d is about %q, want %q", i, row.Kind, tc.kind)
			continue
		}
		if row.Logged != tc.logged || row.Standing != tc.standing || row.Weight != tc.weight {
			t.Errorf("%q = %d logged / %d standing / weight %d, want %d / %d / %d",
				tc.kind, row.Logged, row.Standing, row.Weight,
				tc.logged, tc.standing, tc.weight)
		}
	}
}

func TestThreatsFollowAClearing(t *testing.T) {
	service, st := newReport(t)

	standing := st.ListThreats(store.ThreatFilter{CellID: seed.WestCellID, Standing: true})
	if len(standing) != 1 {
		t.Fatalf("%d standing threat(s) in %s, want 1", len(standing), seed.WestCellID)
	}
	if err := st.ClearThreat(standing[0].ID); err != nil {
		t.Fatalf("clear %s: %v", standing[0].ID, err)
	}

	for _, row := range service.Threats() {
		if row.CellID != seed.WestCellID {
			continue
		}
		if row.Standing != 0 || row.Weight != 0 || row.WorstKind != "" {
			t.Errorf("%s = %+v after clearing its last standing threat", row.CellID, row)
		}
	}
	if got := service.Overview().StandingThreats; got != 3 {
		t.Errorf("%d standing threat(s) after clearing one, want 3", got)
	}
}

func TestWatchlist(t *testing.T) {
	service, _ := newReport(t)

	rows := service.Watchlist()
	if len(rows) != 4 {
		t.Fatalf("%d watchlist row(s), want 4", len(rows))
	}
	want := []struct {
		code     string
		name     string
		frames   int
		cells    int
		first    int
		patients int
		released int
	}{
		{"SP-001", "雪豹", 2, 1, 4, 1, 0},
		{"SP-002", "黑颈鹤", 1, 1, 20, 0, 0},
		{"SP-003", "马麝", 2, 1, 9, 1, 0},
		{"SP-004", "藏雪鸡", 2, 2, 11, 1, 1},
	}
	for i, tc := range want {
		row := rows[i]
		if row.SpeciesCode != tc.code || row.Name != tc.name {
			t.Errorf("row %d = %s %s, want %s %s", i, row.SpeciesCode, row.Name, tc.code, tc.name)
			continue
		}
		if row.Frames != tc.frames || row.Cells != tc.cells || row.FirstDay != tc.first {
			t.Errorf("%s = %d frame(s) / %d cell(s) / first day %d, want %d / %d / %d",
				tc.code, row.Frames, row.Cells, row.FirstDay, tc.frames, tc.cells, tc.first)
		}
		if row.Patients != tc.patients || row.Released != tc.released {
			t.Errorf("%s = %d patient(s) / %d released, want %d / %d",
				tc.code, row.Patients, row.Released, tc.patients, tc.released)
		}
	}
}

func TestHandedOnListings(t *testing.T) {
	service, _ := newReport(t)

	if got := len(service.Species()); got != 7 {
		t.Errorf("%d species row(s), want 7", got)
	}
	if got := len(service.Grades()); got != 4 {
		t.Errorf("%d grade row(s), want 4", got)
	}
	if got := len(service.Cells()); got != 7 {
		t.Errorf("%d cell row(s), want 7", got)
	}
	if got := len(service.Hours()); got != 24 {
		t.Errorf("%d hour row(s), want 24", got)
	}
	if got := len(service.Bands()); got != model.BandCount {
		t.Errorf("%d band row(s), want %d", got, model.BandCount)
	}
	if got := len(service.Placements()); got != 7 {
		t.Errorf("%d placement(s), want 7", got)
	}
	if got := len(service.Ledger()); got != 5 {
		t.Errorf("%d ledger line(s), want 5", got)
	}
	if got := len(service.Rings()); got != 1 {
		t.Errorf("%d ring(s), want 1", got)
	}
	if got := len(service.Pending()); got != 11 {
		t.Errorf("%d frame(s) waiting, want 11", got)
	}
	if got := len(service.PendingByCell()); got != 5 {
		t.Errorf("%d worklist cell row(s), want 5", got)
	}
	room := service.Room()
	if room.Patients != 5 || room.InCare != 1 {
		t.Errorf("the room = %+v", room)
	}
}

func TestOverviewFollowsAWalk(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load: %v", err)
	}
	grids := grid.New(st)
	censuses := census.New(st)
	rescues := rescue.New(st)
	worklists := worklist.New(st, grids)
	service := report.New(st, grids, censuses, rescues, worklists)

	before := service.Overview()
	if before.PendingFrames != 11 {
		t.Fatalf("%d frame(s) waiting before the walk, want 11", before.PendingFrames)
	}
	if _, err := worklists.Walk(seed.Warden); err != nil {
		t.Fatalf("walk: %v", err)
	}
	after := service.Overview()
	if after.PendingFrames != 1 {
		t.Errorf("%d frame(s) waiting after the walk, want 1", after.PendingFrames)
	}
	if after.ReviewedFrames != 16 {
		t.Errorf("%d frame(s) gone through after the walk, want 16", after.ReviewedFrames)
	}
}

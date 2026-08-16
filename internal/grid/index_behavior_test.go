package grid_test

import (
	"testing"

	"shouhu/internal/grid"
	"shouhu/internal/model"
	"shouhu/internal/seed"
	"shouhu/internal/store"
)

// newGrid builds a grid service on the demo data set.
func newGrid(t *testing.T) (*grid.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return grid.New(st), st
}

func TestBandIndexOfAnOffsetEastOfTheStake(t *testing.T) {
	cases := []struct {
		offset int
		want   int
	}{
		{0, 0},
		{100, 0},
		{499, 0},
		{500, 1},
		{999, 1},
		{1000, 2},
		{1500, 3},
		{2000, 4},
		{3500, 7},
		{4000, 0},
		{4500, 1},
	}
	for _, tc := range cases {
		if got := grid.BandOf(tc.offset); got != tc.want {
			t.Errorf("BandOf(%d) = %d, want %d", tc.offset, got, tc.want)
		}
	}
}

func TestBandIndexOfAnOffsetWestOfTheStake(t *testing.T) {
	// West of the stake is a negative offset, and a band index is used straight
	// away to look the legend up, so it has to land inside 0..7 all the same.
	cases := []struct {
		offset int
		want   int
	}{
		{-1, 0},
		{-100, 0},
		{-499, 0},
		{-500, 7},
		{-600, 7},
		{-999, 7},
		{-1000, 6},
		{-1400, 6},
		{-1800, 5},
		{-2000, 4},
		{-3500, 1},
		{-4000, 0},
	}
	for _, tc := range cases {
		got := grid.BandOf(tc.offset)
		if got != tc.want {
			t.Errorf("BandOf(%d) = %d, want %d", tc.offset, got, tc.want)
		}
	}
}

func TestBandIndexIsNeverOutsideTheLegend(t *testing.T) {
	names := grid.BandNames()
	if len(names) != model.BandCount {
		t.Fatalf("the legend has %d band(s), want %d", len(names), model.BandCount)
	}
	for offset := -6000; offset <= 6000; offset += 37 {
		band := grid.BandOf(offset)
		if band < 0 || band >= len(names) {
			t.Fatalf("BandOf(%d) = %d, which is outside 0..%d", offset, band, len(names)-1)
		}
	}
}

func TestBandIndexNamesEveryOffset(t *testing.T) {
	cases := []struct {
		offset int
		want   string
	}{
		{0, "核心区"},
		{700, "缓冲一带"},
		{1200, "缓冲二带"},
		{1600, "缓冲三带"},
		{2100, "外围一带"},
		{-600, "边界带"},
		{-900, "边界带"},
		{-1400, "外围三带"},
		{-1800, "外围二带"},
	}
	for _, tc := range cases {
		if got := grid.BandName(tc.offset); got != tc.want {
			t.Errorf("BandName(%d) = %q, want %q", tc.offset, got, tc.want)
		}
	}
}

func TestBandIndexOfTheCellsWestOfTheStake(t *testing.T) {
	service, _ := newGrid(t)

	// G-05 sits 600 m west of the stake and G-07 sits 1400 m west and 1800 m
	// south of it, so all three of their offsets are negative.
	placement, err := service.Of(seed.WestCellID)
	if err != nil {
		t.Fatalf("place %s: %v", seed.WestCellID, err)
	}
	if placement.EastingM != -600 {
		t.Fatalf("%s sits at %d m east", seed.WestCellID, placement.EastingM)
	}
	if placement.EastBand != 7 || placement.EastBandName != "边界带" {
		t.Errorf("%s falls in band %d (%q), want 7 (边界带)",
			seed.WestCellID, placement.EastBand, placement.EastBandName)
	}
	if placement.NorthBand != 0 {
		t.Errorf("%s falls in north band %d, want 0", seed.WestCellID, placement.NorthBand)
	}
	if placement.Ring != 1 {
		t.Errorf("%s sits on ring %d, want 1", seed.WestCellID, placement.Ring)
	}

	corner, err := service.Of(seed.ClosedCellID)
	if err != nil {
		t.Fatalf("place %s: %v", seed.ClosedCellID, err)
	}
	if corner.EastBand != 6 || corner.EastBandName != "外围三带" {
		t.Errorf("%s falls in east band %d (%q), want 6 (外围三带)",
			seed.ClosedCellID, corner.EastBand, corner.EastBandName)
	}
	if corner.NorthBand != 5 || corner.NorthBandName != "外围二带" {
		t.Errorf("%s falls in north band %d (%q), want 5 (外围二带)",
			seed.ClosedCellID, corner.NorthBand, corner.NorthBandName)
	}
	if corner.Ring != 3 {
		t.Errorf("%s sits on ring %d, want 3", seed.ClosedCellID, corner.Ring)
	}

	south, err := service.Of(seed.SouthCellID)
	if err != nil {
		t.Fatalf("place %s: %v", seed.SouthCellID, err)
	}
	if south.NorthBand != 7 || south.NorthBandName != "边界带" {
		t.Errorf("%s falls in north band %d (%q), want 7 (边界带)",
			seed.SouthCellID, south.NorthBand, south.NorthBandName)
	}
}

func TestBandIndexPlacesEveryCell(t *testing.T) {
	service, st := newGrid(t)

	placements := service.All()
	if len(placements) != 7 {
		t.Fatalf("%d placement(s), want 7", len(placements))
	}
	names := grid.BandNames()
	for _, placement := range placements {
		if placement.EastBand < 0 || placement.EastBand >= len(names) {
			t.Errorf("%s falls in east band %d, which is outside the legend",
				placement.CellID, placement.EastBand)
		}
		if placement.NorthBand < 0 || placement.NorthBand >= len(names) {
			t.Errorf("%s falls in north band %d, which is outside the legend",
				placement.CellID, placement.NorthBand)
		}
		if placement.Ring < 0 {
			t.Errorf("%s sits on ring %d", placement.CellID, placement.Ring)
		}
	}
	if len(placements) != len(st.ListCells()) {
		t.Errorf("%d placement(s) for %d cell(s)", len(placements), len(st.ListCells()))
	}
}

func TestBandIndexCountsTheBandsUp(t *testing.T) {
	service, _ := newGrid(t)

	bands := service.Bands()
	if len(bands) != model.BandCount {
		t.Fatalf("%d band row(s), want %d", len(bands), model.BandCount)
	}

	want := []struct {
		name    string
		cells   int
		areaHa  int
		cameras int
	}{
		{"核心区", 3, 710, 4},
		{"缓冲一带", 1, 180, 1},
		{"缓冲二带", 1, 260, 1},
		{"缓冲三带", 0, 0, 0},
		{"外围一带", 0, 0, 0},
		{"外围二带", 0, 0, 0},
		{"外围三带", 1, 90, 1},
		{"边界带", 1, 210, 1},
	}
	for i, tc := range want {
		row := bands[i]
		if row.Band != i || row.Name != tc.name {
			t.Errorf("row %d = band %d %q, want %d %q", i, row.Band, row.Name, i, tc.name)
			continue
		}
		if row.Cells != tc.cells || row.AreaHa != tc.areaHa || row.Cameras != tc.cameras {
			t.Errorf("%s holds %d cell(s) / %d ha / %d camera(s), want %d / %d / %d",
				tc.name, row.Cells, row.AreaHa, row.Cameras, tc.cells, tc.areaHa, tc.cameras)
		}
	}

	cells, area, cameras := 0, 0, 0
	for _, row := range bands {
		cells += row.Cells
		area += row.AreaHa
		cameras += row.Cameras
	}
	if cells != 7 || area != 1450 || cameras != 8 {
		t.Errorf("the bands add up to %d cell(s) / %d ha / %d camera(s), want 7 / 1450 / 8",
			cells, area, cameras)
	}
}

func TestBandIndexLabelsACell(t *testing.T) {
	service, _ := newGrid(t)

	label, err := service.Label(seed.WestCellID)
	if err != nil {
		t.Fatalf("label %s: %v", seed.WestCellID, err)
	}
	want := "G-05 西沟冷杉（东边界带 北核心区 第1环）"
	if label != want {
		t.Errorf("label = %q, want %q", label, want)
	}
}

func TestBandIndexRingIsNeverNegative(t *testing.T) {
	cases := []struct {
		offset int
		want   int
	}{
		{0, 0}, {400, 0}, {500, 1}, {-400, 0}, {-500, 1},
		{-600, 1}, {-1400, 2}, {-1800, 3}, {2100, 4},
	}
	for _, tc := range cases {
		if got := grid.Ring(tc.offset); got != tc.want {
			t.Errorf("Ring(%d) = %d, want %d", tc.offset, got, tc.want)
		}
	}
}

func TestBandIndexRefusals(t *testing.T) {
	service, _ := newGrid(t)

	if _, err := service.Of("G-99"); err == nil {
		t.Error("a cell that is not in the reserve was placed all the same")
	}
	if _, err := service.Neighbours("G-99"); err == nil {
		t.Error("the neighbours of a cell that does not exist came back")
	}
	if _, err := service.Label("G-99"); err == nil {
		t.Error("a cell that does not exist was labelled all the same")
	}
}

func TestBandIndexNeighbours(t *testing.T) {
	service, _ := newGrid(t)

	cases := []struct {
		cellID string
		want   []string
	}{
		{"G-01", []string{"G-02", "G-05", "G-06"}},
		{"G-02", []string{"G-01"}},
		{"G-03", []string{"G-04"}},
		{"G-04", []string{"G-03"}},
		{"G-05", []string{"G-01"}},
		{"G-06", []string{"G-01"}},
		{"G-07", nil},
	}
	for _, tc := range cases {
		got, err := service.Neighbours(tc.cellID)
		if err != nil {
			t.Fatalf("neighbours of %s: %v", tc.cellID, err)
		}
		if len(got) != len(tc.want) {
			t.Errorf("%s touches %v, want %v", tc.cellID, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("%s touches %v, want %v", tc.cellID, got, tc.want)
				break
			}
		}
	}
}

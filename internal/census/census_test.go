package census_test

import (
	"testing"

	"shouhu/internal/census"
	"shouhu/internal/model"
	"shouhu/internal/seed"
	"shouhu/internal/store"
)

// newCensus builds a census service on the demo data set.
func newCensus(t *testing.T) (*census.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return census.New(st), st
}

func TestBySpeciesOfTheDemoDataSet(t *testing.T) {
	service, _ := newCensus(t)

	rows := service.BySpecies()
	if len(rows) != 7 {
		t.Fatalf("%d species row(s), want 7", len(rows))
	}

	want := []struct {
		code    string
		name    string
		grade   model.Grade
		frames  int
		head    int
		cameras int
		cells   int
		first   int
		night   int
	}{
		{"SP-001", "雪豹", model.GradeFirst, 2, 2, 1, 1, 4, 2},
		{"SP-002", "黑颈鹤", model.GradeFirst, 1, 5, 1, 1, 20, 0},
		{"SP-003", "马麝", model.GradeSecond, 2, 4, 1, 1, 9, 2},
		{"SP-004", "藏雪鸡", model.GradeSecond, 2, 8, 2, 2, 11, 0},
		{"SP-005", "赤狐", model.GradeLocal, 1, 1, 1, 1, 7, 1},
		{"SP-006", "岩羊", model.GradeCommon, 3, 18, 3, 2, 6, 1},
		{"SP-007", "喜鹊", model.GradeCommon, 1, 2, 1, 1, 24, 0},
	}
	for i, tc := range want {
		row := rows[i]
		if row.SpeciesCode != tc.code || row.Name != tc.name || row.Grade != tc.grade {
			t.Errorf("row %d = %s %s %s, want %s %s %s",
				i, row.SpeciesCode, row.Name, row.Grade, tc.code, tc.name, tc.grade)
			continue
		}
		if row.Frames != tc.frames || row.Head != tc.head {
			t.Errorf("%s: %d frame(s) / %d head, want %d / %d",
				tc.code, row.Frames, row.Head, tc.frames, tc.head)
		}
		if row.Cameras != tc.cameras || row.Cells != tc.cells {
			t.Errorf("%s: %d camera(s) / %d cell(s), want %d / %d",
				tc.code, row.Cameras, row.Cells, tc.cameras, tc.cells)
		}
		if row.FirstDay != tc.first || row.NightFrames != tc.night {
			t.Errorf("%s: first day %d / %d night frame(s), want %d / %d",
				tc.code, row.FirstDay, row.NightFrames, tc.first, tc.night)
		}
	}
}

func TestBySpeciesSortsTheStrictestFirst(t *testing.T) {
	service, _ := newCensus(t)

	rows := service.BySpecies()
	for i := 1; i < len(rows); i++ {
		left := model.GradeRank(rows[i-1].Grade)
		right := model.GradeRank(rows[i].Grade)
		if left < right {
			t.Errorf("%s (%s) came before %s (%s)",
				rows[i-1].SpeciesCode, rows[i-1].Grade, rows[i].SpeciesCode, rows[i].Grade)
		}
		if left == right && rows[i-1].SpeciesCode >= rows[i].SpeciesCode {
			t.Errorf("%s came before %s at the same grade",
				rows[i-1].SpeciesCode, rows[i].SpeciesCode)
		}
	}
}

func TestBySpeciesWatched(t *testing.T) {
	service, _ := newCensus(t)

	watched := 0
	for _, row := range service.BySpecies() {
		if row.Watched() {
			watched++
			if row.Grade != model.GradeFirst && row.Grade != model.GradeSecond {
				t.Errorf("%s is %q but counts as watched", row.SpeciesCode, row.Grade)
			}
		}
	}
	if watched != 4 {
		t.Errorf("%d watched species, want 4", watched)
	}
}

func TestByGrade(t *testing.T) {
	service, _ := newCensus(t)

	rows := service.ByGrade()
	if len(rows) != 4 {
		t.Fatalf("%d grade row(s), want 4", len(rows))
	}
	want := []struct {
		grade   model.Grade
		label   string
		species int
		frames  int
		head    int
	}{
		{model.GradeFirst, "国家一级", 2, 3, 7},
		{model.GradeSecond, "国家二级", 2, 4, 12},
		{model.GradeLocal, "省级", 1, 1, 1},
		{model.GradeCommon, "一般", 2, 4, 20},
	}
	for i, tc := range want {
		row := rows[i]
		if row.Grade != tc.grade || row.Label != tc.label {
			t.Errorf("row %d = %s %q, want %s %q", i, row.Grade, row.Label, tc.grade, tc.label)
			continue
		}
		if row.Species != tc.species || row.Frames != tc.frames || row.Head != tc.head {
			t.Errorf("%s = %d species / %d frame(s) / %d head, want %d / %d / %d",
				tc.label, row.Species, row.Frames, row.Head, tc.species, tc.frames, tc.head)
		}
	}
}

func TestByCell(t *testing.T) {
	service, _ := newCensus(t)

	rows := service.ByCell()
	if len(rows) != 7 {
		t.Fatalf("%d cell row(s), want 7", len(rows))
	}
	byID := map[string]census.CellRow{}
	for _, row := range rows {
		byID[row.CellID] = row
	}
	want := []struct {
		cellID  string
		cameras int
		live    int
		frames  int
		species int
		watched int
	}{
		{"G-01", 2, 2, 8, 3, 1},
		{"G-02", 1, 1, 3, 2, 1},
		{"G-03", 1, 1, 1, 0, 0},
		{"G-04", 1, 1, 3, 2, 2},
		{seed.WestCellID, 1, 0, 0, 0, 0},
		{seed.SouthCellID, 1, 1, 2, 2, 1},
		{seed.ClosedCellID, 1, 0, 0, 0, 0},
	}
	for _, tc := range want {
		row, ok := byID[tc.cellID]
		if !ok {
			t.Errorf("%s is not on the census", tc.cellID)
			continue
		}
		if row.Cameras != tc.cameras || row.LiveCameras != tc.live {
			t.Errorf("%s = %d camera(s) / %d live, want %d / %d",
				tc.cellID, row.Cameras, row.LiveCameras, tc.cameras, tc.live)
		}
		if row.Frames != tc.frames || row.Species != tc.species || row.WatchedSpecies != tc.watched {
			t.Errorf("%s = %d frame(s) / %d species / %d watched, want %d / %d / %d",
				tc.cellID, row.Frames, row.Species, row.WatchedSpecies,
				tc.frames, tc.species, tc.watched)
		}
	}
}

func TestByHour(t *testing.T) {
	service, _ := newCensus(t)

	rows := service.ByHour()
	if len(rows) != 24 {
		t.Fatalf("%d hour row(s), want 24", len(rows))
	}
	for hour, row := range rows {
		if row.Hour != hour {
			t.Fatalf("row %d is about hour %d", hour, row.Hour)
		}
		if want := hour >= 20 || hour < 5; row.Night != want {
			t.Errorf("hour %d Night = %v, want %v", hour, row.Night, want)
		}
	}

	want := map[int][2]int{
		2: {1, 1}, 3: {2, 3}, 7: {2, 7}, 8: {1, 4}, 9: {1, 6},
		11: {1, 2}, 12: {1, 3}, 14: {2, 5}, 16: {1, 9},
		21: {1, 2}, 22: {1, 1}, 23: {3, 5},
	}
	frames, head := 0, 0
	for hour, row := range rows {
		frames += row.Frames
		head += row.Head
		pair, ok := want[hour]
		if !ok {
			if row.Frames != 0 {
				t.Errorf("hour %d has %d frame(s), want none", hour, row.Frames)
			}
			continue
		}
		if row.Frames != pair[0] || row.Head != pair[1] {
			t.Errorf("hour %d = %d frame(s) / %d head, want %d / %d",
				hour, row.Frames, row.Head, pair[0], pair[1])
		}
	}
	if frames != 17 {
		t.Errorf("the hours add up to %d frame(s), want 17", frames)
	}
	if head != 48 {
		t.Errorf("the hours add up to %d head, want 48", head)
	}
}

func TestTotals(t *testing.T) {
	service, _ := newCensus(t)

	totals := service.Totals()
	want := map[string][2]int{
		"species":         {totals.Species, 7},
		"seen_species":    {totals.SeenSpecies, 7},
		"watched_seen":    {totals.WatchedSeen, 4},
		"frames":          {totals.Frames, 17},
		"named_frames":    {totals.NamedFrames, 12},
		"reviewed_frames": {totals.ReviewedFrames, 6},
		"head":            {totals.Head, 40},
		"night_frames":    {totals.NightFrames, 8},
		"named_percent":   {totals.NamedPercent(), 70},
		"review_percent":  {totals.ReviewedPercent(), 35},
	}
	for name, pair := range want {
		if pair[0] != pair[1] {
			t.Errorf("%s = %d, want %d", name, pair[0], pair[1])
		}
	}
}

func TestTotalsOfEmptyBooks(t *testing.T) {
	service := census.New(store.New())

	totals := service.Totals()
	if totals.Frames != 0 || totals.Species != 0 {
		t.Errorf("empty books came back with %+v", totals)
	}
	if got := totals.NamedPercent(); got != 0 {
		t.Errorf("NamedPercent of nothing = %d", got)
	}
	if got := totals.ReviewedPercent(); got != 0 {
		t.Errorf("ReviewedPercent of nothing = %d", got)
	}
	if got := len(service.ByCell()); got != 0 {
		t.Errorf("%d cell row(s) on empty books", got)
	}
	if got := len(service.ByHour()); got != 24 {
		t.Errorf("%d hour row(s) on empty books, want 24", got)
	}
}

func TestUnnamedFramesAreNotCounted(t *testing.T) {
	service, st := newCensus(t)

	before := service.Totals()
	if err := st.NameSighting("S-0013", seed.CommonSpecies); err != nil {
		t.Fatalf("name S-0013: %v", err)
	}
	after := service.Totals()

	if after.NamedFrames != before.NamedFrames+1 {
		t.Errorf("%d named frame(s) after naming one, want %d",
			after.NamedFrames, before.NamedFrames+1)
	}
	if after.Frames != before.Frames {
		t.Errorf("the number of frames changed from %d to %d", before.Frames, after.Frames)
	}
	if after.Head != before.Head+1 {
		t.Errorf("%d head after naming a frame of one, want %d", after.Head, before.Head+1)
	}
}

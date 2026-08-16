package seed_test

import (
	"testing"

	"shouhu/internal/model"
	"shouhu/internal/seed"
	"shouhu/internal/store"
)

func TestLoadRefusesNoStore(t *testing.T) {
	if err := seed.Load(nil); err == nil {
		t.Error("the demo data set loaded onto nothing at all")
	}
}

func TestLoadSetsTheDay(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := st.Today(); got != seed.Today {
		t.Errorf("the books stand on day %d, want %d", got, seed.Today)
	}
}

func TestLoadIsRepeatable(t *testing.T) {
	first := store.New()
	if err := seed.Load(first); err != nil {
		t.Fatalf("load once: %v", err)
	}
	second := store.New()
	if err := seed.Load(second); err != nil {
		t.Fatalf("load twice: %v", err)
	}

	if len(first.ListCells()) != len(second.ListCells()) {
		t.Error("two loads gave different numbers of cells")
	}
	firstFrames := first.ListSightings(store.SightingFilter{})
	secondFrames := second.ListSightings(store.SightingFilter{})
	if len(firstFrames) != len(secondFrames) {
		t.Fatalf("two loads gave %d and %d frame(s)", len(firstFrames), len(secondFrames))
	}
	for i := range firstFrames {
		if firstFrames[i] != secondFrames[i] {
			t.Errorf("frame %d differs between loads: %+v vs %+v",
				i, firstFrames[i], secondFrames[i])
		}
	}
}

func TestLoadCells(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load: %v", err)
	}

	cells := st.ListCells()
	if len(cells) != 7 {
		t.Fatalf("%d cell(s), want 7", len(cells))
	}

	west, err := st.Cell(seed.WestCellID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.WestCellID, err)
	}
	if west.EastingM >= 0 {
		t.Errorf("%s sits %d m east, want a negative offset", west.ID, west.EastingM)
	}
	south, err := st.Cell(seed.SouthCellID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.SouthCellID, err)
	}
	if south.NorthingM >= 0 {
		t.Errorf("%s sits %d m north, want a negative offset", south.ID, south.NorthingM)
	}
	closed, err := st.Cell(seed.ClosedCellID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.ClosedCellID, err)
	}
	if !closed.Closed {
		t.Errorf("%s is open to releases", closed.ID)
	}
	if closed.EastingM >= 0 || closed.NorthingM >= 0 {
		t.Errorf("%s sits at %d / %d, want both negative",
			closed.ID, closed.EastingM, closed.NorthingM)
	}

	area := 0
	open := 0
	for _, cell := range cells {
		area += cell.AreaHa
		if !cell.Closed {
			open++
		}
	}
	if area != 1450 {
		t.Errorf("the reserve is %d ha, want 1450", area)
	}
	if open != 6 {
		t.Errorf("%d cell(s) are open to releases, want 6", open)
	}
}

func TestLoadSpecies(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load: %v", err)
	}

	list := st.ListSpecies(store.SpeciesFilter{})
	if len(list) != 7 {
		t.Fatalf("%d species, want 7", len(list))
	}
	first, err := st.Species(seed.FirstGradeSpecies)
	if err != nil {
		t.Fatalf("read %s: %v", seed.FirstGradeSpecies, err)
	}
	if first.Grade != model.GradeFirst || !first.Watched() {
		t.Errorf("%s = %+v, want a watched first grade species", first.Code, first)
	}
	second, err := st.Species(seed.SecondGradeSpecies)
	if err != nil {
		t.Fatalf("read %s: %v", seed.SecondGradeSpecies, err)
	}
	if second.Grade != model.GradeSecond || !second.Watched() {
		t.Errorf("%s = %+v, want a watched second grade species", second.Code, second)
	}
	common, err := st.Species(seed.CommonSpecies)
	if err != nil {
		t.Fatalf("read %s: %v", seed.CommonSpecies, err)
	}
	if common.Grade != model.GradeCommon || common.Watched() {
		t.Errorf("%s = %+v, want an unwatched common species", common.Code, common)
	}
}

func TestLoadCameras(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load: %v", err)
	}

	cameras := st.ListCameras(store.CameraFilter{})
	if len(cameras) != 8 {
		t.Fatalf("%d camera(s), want 8", len(cameras))
	}

	flat, err := st.Camera(seed.FlatCameraID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.FlatCameraID, err)
	}
	if !flat.BatteryLow() || flat.Usable() {
		t.Errorf("%s = %+v, want a post whose batteries have run down", flat.ID, flat)
	}
	stolen, err := st.Camera(seed.StolenCameraID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.StolenCameraID, err)
	}
	if stolen.State != model.CameraStolen || stolen.Live() {
		t.Errorf("%s = %+v, want a post off its tree", stolen.ID, stolen)
	}
	full, err := st.Camera(seed.FullCameraID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.FullCameraID, err)
	}
	if !full.CardFull() || full.Usable() {
		t.Errorf("%s = %+v, want a post whose card is full", full.ID, full)
	}
	pulled, err := st.Camera(seed.PulledCameraID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.PulledCameraID, err)
	}
	if pulled.State != model.CameraPulled {
		t.Errorf("%s = %+v, want a post taken in on purpose", pulled.ID, pulled)
	}

	live, usable := 0, 0
	for _, camera := range cameras {
		if camera.Live() {
			live++
		}
		if camera.Usable() {
			usable++
		}
	}
	if live != 6 {
		t.Errorf("%d post(s) are still filing frames, want 6", live)
	}
	if usable != 4 {
		t.Errorf("%d post(s) can be counted on, want 4", usable)
	}
}

func TestLoadSightings(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load: %v", err)
	}

	frames := st.ListSightings(store.SightingFilter{})
	if len(frames) != 17 {
		t.Fatalf("%d frame(s), want 17", len(frames))
	}
	if frames[0].ID != "S-0001" || frames[len(frames)-1].ID != "S-0017" {
		t.Errorf("the frames run %s..%s, want S-0001..S-0017",
			frames[0].ID, frames[len(frames)-1].ID)
	}

	reviewed := st.ListSightings(store.SightingFilter{Unreviewed: false})
	if len(reviewed) != 17 {
		t.Fatalf("%d frame(s) all told", len(reviewed))
	}
	waiting := st.ListSightings(store.SightingFilter{Unreviewed: true})
	if len(waiting) != 11 {
		t.Errorf("%d frame(s) waiting, want 11", len(waiting))
	}
	unnamed := st.ListSightings(store.SightingFilter{Unnamed: true})
	if len(unnamed) != 5 {
		t.Errorf("%d frame(s) nobody has named, want 5", len(unnamed))
	}
	for _, sighting := range unnamed {
		if sighting.Reviewed {
			t.Errorf("%s has no species but was already gone through", sighting.ID)
		}
	}

	// The first six were gone through, the rest were not.
	for _, sighting := range frames {
		want := sighting.ID <= "S-0006"
		if sighting.Reviewed != want {
			t.Errorf("%s Reviewed = %v, want %v", sighting.ID, sighting.Reviewed, want)
		}
	}
}

func TestLoadPatients(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load: %v", err)
	}

	patients := st.ListPatients(store.PatientFilter{})
	if len(patients) != 5 {
		t.Fatalf("%d file(s), want 5", len(patients))
	}

	inCare, err := st.Patient(seed.InCarePatientID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.InCarePatientID, err)
	}
	if !inCare.Open() {
		t.Errorf("%s is not open", inCare.ID)
	}
	if inCare.Release != nil || inCare.Necropsy != nil {
		t.Errorf("%s already carries a release or a post mortem", inCare.ID)
	}

	released, err := st.Patient(seed.ReleasedPatientID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.ReleasedPatientID, err)
	}
	if released.Release == nil {
		t.Fatalf("%s went out but carries no release", released.ID)
	}
	if released.Necropsy != nil {
		t.Errorf("%s went out but carries a post mortem", released.ID)
	}
	if released.Release.RingNo != "B-0142" {
		t.Errorf("%s wears ring %q, want B-0142", released.ID, released.Release.RingNo)
	}

	died, err := st.Patient(seed.DiedPatientID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.DiedPatientID, err)
	}
	if died.Necropsy == nil {
		t.Fatalf("%s died but carries no post mortem", died.ID)
	}
	if died.Release != nil {
		t.Errorf("%s died but carries a release", died.ID)
	}

	moved, err := st.Patient("R-005")
	if err != nil {
		t.Fatalf("read R-005: %v", err)
	}
	if moved.State != model.PatientMoved {
		t.Errorf("R-005 is %s, want moved", moved.State)
	}
	if moved.Release != nil || moved.Necropsy != nil {
		t.Error("R-005 was handed on but carries a release or a post mortem")
	}
}

func TestLoadThreats(t *testing.T) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load: %v", err)
	}

	threats := st.ListThreats(store.ThreatFilter{})
	if len(threats) != 6 {
		t.Fatalf("%d threat(s), want 6", len(threats))
	}
	standing := st.ListThreats(store.ThreatFilter{Standing: true})
	if len(standing) != 4 {
		t.Errorf("%d standing threat(s), want 4", len(standing))
	}
	weight := 0
	for _, threat := range standing {
		weight += model.ThreatWeight(threat.Kind)
	}
	if weight != 18 {
		t.Errorf("the standing threats add up to %d, want 18", weight)
	}
}

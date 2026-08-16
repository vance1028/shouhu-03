package store_test

import (
	"errors"
	"testing"

	"shouhu/internal/errs"
	"shouhu/internal/model"
	"shouhu/internal/seed"
	"shouhu/internal/store"
)

// loaded builds books with the demo data set on them.
func loaded(t *testing.T) *store.Store {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return st
}

func TestEmptyBooks(t *testing.T) {
	st := store.New()
	if got := st.Today(); got != 1 {
		t.Errorf("fresh books stand on day %d, want 1", got)
	}
	if got := len(st.ListCells()); got != 0 {
		t.Errorf("%d cell(s) on fresh books", got)
	}
	if got := len(st.ListCameras(store.CameraFilter{})); got != 0 {
		t.Errorf("%d camera(s) on fresh books", got)
	}
	if got := len(st.ListSightings(store.SightingFilter{})); got != 0 {
		t.Errorf("%d frame(s) on fresh books", got)
	}
	if got := len(st.ListPatients(store.PatientFilter{})); got != 0 {
		t.Errorf("%d file(s) on fresh books", got)
	}
}

func TestSetToday(t *testing.T) {
	st := store.New()
	if err := st.SetToday(30); err != nil {
		t.Fatalf("move to day 30: %v", err)
	}
	if got := st.Today(); got != 30 {
		t.Errorf("the books stand on day %d, want 30", got)
	}
	for _, day := range []int{0, -1, -30} {
		if err := st.SetToday(day); err == nil {
			t.Errorf("day %d was accepted", day)
		} else if !errors.Is(err, errs.BadRequest) {
			t.Errorf("day %d reported %v", day, err)
		}
	}
}

func TestCellsAreSortedAndCopied(t *testing.T) {
	st := loaded(t)

	cells := st.ListCells()
	if len(cells) != 7 {
		t.Fatalf("%d cell(s), want 7", len(cells))
	}
	for i := 1; i < len(cells); i++ {
		if cells[i-1].ID >= cells[i].ID {
			t.Errorf("the cells came back out of order: %s before %s", cells[i-1].ID, cells[i].ID)
		}
	}

	cells[0].Name = "meddled"
	if again := st.ListCells(); again[0].Name == "meddled" {
		t.Error("meddling with the returned slice changed the books")
	}
}

func TestCellRefusals(t *testing.T) {
	st := store.New()

	if err := st.PutCell(model.Cell{Habitat: model.HabitatForest}); err == nil {
		t.Error("a cell with no identifier went on the books")
	}
	if err := st.PutCell(model.Cell{ID: "G-01", Habitat: "swamp"}); err == nil {
		t.Error("a cell with a habitat nobody knows went on the books")
	}
	if _, err := st.Cell("G-99"); !errors.Is(err, errs.CellNotFound) {
		t.Errorf("a cell that does not exist reported %v", err)
	}
	if err := st.CloseCell("G-99", true); !errors.Is(err, errs.CellNotFound) {
		t.Errorf("shutting a cell that does not exist reported %v", err)
	}
}

func TestCloseAndOpenACell(t *testing.T) {
	st := loaded(t)

	if err := st.CloseCell("G-01", true); err != nil {
		t.Fatalf("shut G-01: %v", err)
	}
	cell, err := st.Cell("G-01")
	if err != nil {
		t.Fatalf("read G-01: %v", err)
	}
	if !cell.Closed {
		t.Error("G-01 is still open to releases")
	}
	if err := st.CloseCell("G-01", false); err != nil {
		t.Fatalf("open G-01: %v", err)
	}
	cell, _ = st.Cell("G-01")
	if cell.Closed {
		t.Error("G-01 is still shut to releases")
	}
}

func TestSpeciesFilter(t *testing.T) {
	st := loaded(t)

	all := st.ListSpecies(store.SpeciesFilter{})
	if len(all) != 7 {
		t.Fatalf("%d species, want 7", len(all))
	}
	cases := []struct {
		grade model.Grade
		want  int
	}{
		{model.GradeFirst, 2},
		{model.GradeSecond, 2},
		{model.GradeLocal, 1},
		{model.GradeCommon, 2},
	}
	for _, tc := range cases {
		got := st.ListSpecies(store.SpeciesFilter{Grade: tc.grade})
		if len(got) != tc.want {
			t.Errorf("%d species at %q, want %d", len(got), tc.grade, tc.want)
		}
		for _, one := range got {
			if one.Grade != tc.grade {
				t.Errorf("%s is %q but came back under %q", one.Code, one.Grade, tc.grade)
			}
		}
	}
	if _, err := st.Species("SP-999"); !errors.Is(err, errs.SpeciesNotFound) {
		t.Errorf("a species that is not on the list reported %v", err)
	}
	if err := st.PutSpecies(model.Species{Code: "SP-100", Grade: "royal"}); err == nil {
		t.Error("a species of a grade nobody knows went on the list")
	}
	if err := st.PutSpecies(model.Species{Grade: model.GradeCommon}); err == nil {
		t.Error("a species with no code went on the list")
	}
}

func TestCameraFilters(t *testing.T) {
	st := loaded(t)

	if got := len(st.ListCameras(store.CameraFilter{})); got != 8 {
		t.Fatalf("%d camera(s), want 8", got)
	}
	cases := []struct {
		filter store.CameraFilter
		want   int
	}{
		{store.CameraFilter{CellID: "G-01"}, 2},
		{store.CameraFilter{CellID: "G-02"}, 1},
		{store.CameraFilter{CellID: "G-09"}, 0},
		{store.CameraFilter{State: model.CameraWorking}, 6},
		{store.CameraFilter{State: model.CameraStolen}, 1},
		{store.CameraFilter{State: model.CameraPulled}, 1},
		{store.CameraFilter{CellID: "G-01", State: model.CameraWorking}, 2},
	}
	for _, tc := range cases {
		if got := len(st.ListCameras(tc.filter)); got != tc.want {
			t.Errorf("%+v gave %d camera(s), want %d", tc.filter, got, tc.want)
		}
	}
}

func TestCameraRefusals(t *testing.T) {
	st := loaded(t)

	if err := st.PutCamera(model.Camera{ID: "C-09", CellID: "G-99", State: model.CameraWorking}); !errors.Is(err, errs.CellNotFound) {
		t.Errorf("a camera in a cell that does not exist reported %v", err)
	}
	if err := st.PutCamera(model.Camera{ID: "C-09", CellID: "G-01", State: "hanging"}); err == nil {
		t.Error("a camera in a state nobody knows went on the books")
	}
	if err := st.PutCamera(model.Camera{CellID: "G-01", State: model.CameraWorking}); err == nil {
		t.Error("a camera with no identifier went on the books")
	}
	if _, err := st.Camera("C-99"); !errors.Is(err, errs.CameraNotFound) {
		t.Errorf("a camera that was never set up reported %v", err)
	}
	if err := st.SetCameraState("C-99", model.CameraWorking); !errors.Is(err, errs.CameraNotFound) {
		t.Errorf("moving a camera that does not exist reported %v", err)
	}
	if err := st.SetCameraState("C-01", "hanging"); err == nil {
		t.Error("a camera was moved to a state nobody knows")
	}
	if err := st.ServiceCamera("C-99", 50, 50, 30); !errors.Is(err, errs.CameraNotFound) {
		t.Errorf("visiting a camera that does not exist reported %v", err)
	}
}

func TestServiceACamera(t *testing.T) {
	st := loaded(t)

	if err := st.ServiceCamera(seed.FlatCameraID, 100, 0, 30); err != nil {
		t.Fatalf("visit %s: %v", seed.FlatCameraID, err)
	}
	camera, err := st.Camera(seed.FlatCameraID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.FlatCameraID, err)
	}
	if camera.BatteryPercent != 100 || camera.CardPercent != 0 || camera.LastCheckDay != 30 {
		t.Errorf("%s = %+v after the visit", camera.ID, camera)
	}
	if !camera.Usable() {
		t.Errorf("%s is still not usable after a visit", camera.ID)
	}
}

func TestSightingFilters(t *testing.T) {
	st := loaded(t)

	if got := len(st.ListSightings(store.SightingFilter{})); got != 17 {
		t.Fatalf("%d frame(s), want 17", got)
	}
	cases := []struct {
		filter store.SightingFilter
		want   int
	}{
		{store.SightingFilter{Unreviewed: true}, 11},
		{store.SightingFilter{Unnamed: true}, 5},
		{store.SightingFilter{Unnamed: true, Unreviewed: true}, 5},
		{store.SightingFilter{CameraID: "C-01"}, 5},
		{store.SightingFilter{CameraID: "C-06"}, 0},
		{store.SightingFilter{SpeciesCode: seed.FirstGradeSpecies}, 2},
		{store.SightingFilter{SpeciesCode: seed.CommonSpecies}, 3},
		{store.SightingFilter{Day: 18}, 3},
		{store.SightingFilter{Day: 99}, 0},
		{store.SightingFilter{Day: 18, CameraID: "C-02"}, 2},
	}
	for _, tc := range cases {
		if got := len(st.ListSightings(tc.filter)); got != tc.want {
			t.Errorf("%+v gave %d frame(s), want %d", tc.filter, got, tc.want)
		}
	}
}

func TestSightingRefusals(t *testing.T) {
	st := loaded(t)

	id := st.NextSightingID()
	if err := st.PutSighting(model.Sighting{ID: id, CameraID: "C-99", Day: 1, Hour: 3}); !errors.Is(err, errs.CameraNotFound) {
		t.Errorf("a frame off a camera that does not exist reported %v", err)
	}
	if err := st.PutSighting(model.Sighting{ID: id, CameraID: "C-01", SpeciesCode: "SP-999", Day: 1, Hour: 3}); !errors.Is(err, errs.SpeciesNotFound) {
		t.Errorf("a frame naming a species that is not on the list reported %v", err)
	}
	for _, hour := range []int{-1, 24, 99} {
		if err := st.PutSighting(model.Sighting{ID: id, CameraID: "C-01", Day: 1, Hour: hour}); err == nil {
			t.Errorf("a frame at hour %d went on the books", hour)
		}
	}
	if err := st.PutSighting(model.Sighting{CameraID: "C-01", Day: 1, Hour: 3}); err == nil {
		t.Error("a frame with no identifier went on the books")
	}
	if _, err := st.Sighting("S-9999"); !errors.Is(err, errs.SightingNotFound) {
		t.Errorf("a frame that was never filed reported %v", err)
	}
	if err := st.NameSighting("S-9999", seed.CommonSpecies); !errors.Is(err, errs.SightingNotFound) {
		t.Errorf("naming a frame that does not exist reported %v", err)
	}
	if err := st.NameSighting("S-0009", "SP-999"); !errors.Is(err, errs.SpeciesNotFound) {
		t.Errorf("naming a frame after nothing on the list reported %v", err)
	}
	if err := st.ReviewSighting("S-9999", ""); !errors.Is(err, errs.SightingNotFound) {
		t.Errorf("going through a frame that does not exist reported %v", err)
	}
}

func TestNameAndReviewASighting(t *testing.T) {
	st := loaded(t)

	if err := st.NameSighting("S-0013", seed.CommonSpecies); err != nil {
		t.Fatalf("name S-0013: %v", err)
	}
	sighting, err := st.Sighting("S-0013")
	if err != nil {
		t.Fatalf("read S-0013: %v", err)
	}
	if sighting.SpeciesCode != seed.CommonSpecies || !sighting.Named() {
		t.Errorf("S-0013 = %+v after being named", sighting)
	}

	if err := st.NameSighting("S-0013", ""); err != nil {
		t.Fatalf("unname S-0013: %v", err)
	}
	sighting, _ = st.Sighting("S-0013")
	if sighting.Named() {
		t.Error("S-0013 still carries a species")
	}

	if err := st.ReviewSighting("S-0013", "看过了"); err != nil {
		t.Fatalf("go through S-0013: %v", err)
	}
	sighting, _ = st.Sighting("S-0013")
	if !sighting.Reviewed || sighting.Note != "看过了" {
		t.Errorf("S-0013 = %+v after being gone through", sighting)
	}

	// Going through it again with no note leaves the note alone.
	if err := st.ReviewSighting("S-0013", ""); err != nil {
		t.Fatalf("go through S-0013 again: %v", err)
	}
	sighting, _ = st.Sighting("S-0013")
	if sighting.Note != "看过了" {
		t.Errorf("the note became %q", sighting.Note)
	}
}

func TestPatientsAreCopiedInAndOut(t *testing.T) {
	st := loaded(t)

	patient, err := st.Patient(seed.ReleasedPatientID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.ReleasedPatientID, err)
	}
	patient.Release.CellID = "G-09"
	again, _ := st.Patient(seed.ReleasedPatientID)
	if again.Release.CellID == "G-09" {
		t.Error("meddling with the file that came back changed the books")
	}

	fresh := &model.Patient{
		ID: st.NextPatientID(), SpeciesCode: seed.CommonSpecies,
		FoundCellID: "G-01", IntakeDay: 30, State: model.PatientInCare,
	}
	if err := st.PutPatient(fresh); err != nil {
		t.Fatalf("put a fresh file: %v", err)
	}
	fresh.State = model.PatientDied
	stored, _ := st.Patient(fresh.ID)
	if stored.State != model.PatientInCare {
		t.Error("changing the file after putting it changed the books")
	}
}

func TestPatientFilters(t *testing.T) {
	st := loaded(t)

	if got := len(st.ListPatients(store.PatientFilter{})); got != 5 {
		t.Fatalf("%d file(s), want 5", got)
	}
	cases := []struct {
		filter store.PatientFilter
		want   int
	}{
		{store.PatientFilter{Open: true}, 1},
		{store.PatientFilter{State: model.PatientReleased}, 2},
		{store.PatientFilter{State: model.PatientDied}, 1},
		{store.PatientFilter{State: model.PatientMoved}, 1},
		{store.PatientFilter{SpeciesCode: seed.CommonSpecies}, 1},
		{store.PatientFilter{SpeciesCode: "SP-999"}, 0},
	}
	for _, tc := range cases {
		if got := len(st.ListPatients(tc.filter)); got != tc.want {
			t.Errorf("%+v gave %d file(s), want %d", tc.filter, got, tc.want)
		}
	}
}

func TestPatientRefusals(t *testing.T) {
	st := loaded(t)

	if err := st.PutPatient(nil); err == nil {
		t.Error("nothing at all went on the books as a file")
	}
	if err := st.PutPatient(&model.Patient{SpeciesCode: seed.CommonSpecies, State: model.PatientInCare}); err == nil {
		t.Error("a file with no identifier went on the books")
	}
	if err := st.PutPatient(&model.Patient{ID: "R-900", SpeciesCode: "SP-999", State: model.PatientInCare}); !errors.Is(err, errs.SpeciesNotFound) {
		t.Errorf("a file on a species that is not on the list reported %v", err)
	}
	if err := st.PutPatient(&model.Patient{ID: "R-900", SpeciesCode: seed.CommonSpecies, State: "mending"}); err == nil {
		t.Error("a file in a state nobody knows went on the books")
	}
	if _, err := st.Patient("R-900"); !errors.Is(err, errs.PatientNotFound) {
		t.Errorf("a file that was never opened reported %v", err)
	}
}

func TestThreatFilters(t *testing.T) {
	st := loaded(t)

	if got := len(st.ListThreats(store.ThreatFilter{})); got != 6 {
		t.Fatalf("%d threat(s), want 6", got)
	}
	cases := []struct {
		filter store.ThreatFilter
		want   int
	}{
		{store.ThreatFilter{Standing: true}, 4},
		{store.ThreatFilter{CellID: seed.WestCellID}, 2},
		{store.ThreatFilter{CellID: seed.SouthCellID}, 2},
		{store.ThreatFilter{Kind: model.ThreatSnare}, 2},
		{store.ThreatFilter{Kind: model.ThreatSnare, Standing: true}, 1},
		{store.ThreatFilter{Kind: model.ThreatRubbish}, 1},
	}
	for _, tc := range cases {
		if got := len(st.ListThreats(tc.filter)); got != tc.want {
			t.Errorf("%+v gave %d threat(s), want %d", tc.filter, got, tc.want)
		}
	}
}

func TestClearAThreat(t *testing.T) {
	st := loaded(t)

	standing := st.ListThreats(store.ThreatFilter{Standing: true})
	if len(standing) != 4 {
		t.Fatalf("%d standing threat(s), want 4", len(standing))
	}
	if err := st.ClearThreat(standing[0].ID); err != nil {
		t.Fatalf("clear %s: %v", standing[0].ID, err)
	}
	if got := len(st.ListThreats(store.ThreatFilter{Standing: true})); got != 3 {
		t.Errorf("%d standing threat(s) after clearing one, want 3", got)
	}
	if err := st.ClearThreat("T-999"); err == nil {
		t.Error("a threat that was never logged was cleared")
	}
	if _, err := st.Threat("T-999"); err == nil {
		t.Error("a threat that was never logged was read")
	}
	if err := st.PutThreat(model.Threat{ID: "T-900", CellID: "G-99", Kind: model.ThreatSnare}); !errors.Is(err, errs.CellNotFound) {
		t.Errorf("a threat in a cell that does not exist reported %v", err)
	}
	if err := st.PutThreat(model.Threat{ID: "T-900", CellID: "G-01", Kind: "noise"}); err == nil {
		t.Error("a threat of a kind nobody knows went on the books")
	}
	if err := st.PutThreat(model.Threat{CellID: "G-01", Kind: model.ThreatSnare}); err == nil {
		t.Error("a threat with no identifier went on the books")
	}
}

func TestRunningNumbers(t *testing.T) {
	st := store.New()

	want := []string{"S-0001", "S-0002", "S-0003"}
	for _, id := range want {
		if got := st.NextSightingID(); got != id {
			t.Errorf("the next frame is %q, want %q", got, id)
		}
	}
	for _, id := range []string{"R-001", "R-002"} {
		if got := st.NextPatientID(); got != id {
			t.Errorf("the next file is %q, want %q", got, id)
		}
	}
	for _, id := range []string{"T-001", "T-002"} {
		if got := st.NextThreatID(); got != id {
			t.Errorf("the next threat is %q, want %q", got, id)
		}
	}
}

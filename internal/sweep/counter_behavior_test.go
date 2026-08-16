package sweep_test

import (
	"testing"

	"shouhu/internal/errs"
	"shouhu/internal/model"
	"shouhu/internal/seed"
	"shouhu/internal/store"
	"shouhu/internal/sweep"
	"shouhu/internal/triage"
)

// newSweep builds a sweep service on the demo data set.
func newSweep(t *testing.T) (*sweep.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return sweep.New(st), st
}

func TestSweepCounterOfTheWholeReserve(t *testing.T) {
	service, _ := newSweep(t)

	round, err := service.Run(seed.Warden)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}

	// C-08 was taken in on purpose, so seven of the eight posts are gone out to.
	if round.Posts != 7 {
		t.Fatalf("the round went out to %d post(s), want 7", round.Posts)
	}
	if len(round.Checks) != 7 {
		t.Fatalf("%d finding(s), want 7", len(round.Checks))
	}
	if round.Ok != 4 || round.Faulty != 3 {
		t.Errorf("the round found %d in order and %d not, want 4 and 3", round.Ok, round.Faulty)
	}
	if round.NeedAVisit != 3 {
		t.Errorf("%d post(s) need somebody to walk out, want 3", round.NeedAVisit)
	}
	if round.Frames != 17 {
		t.Errorf("the round found %d frame(s) waiting, want 17", round.Frames)
	}
	if round.Warden != seed.Warden {
		t.Errorf("the round was signed to %q, want %q", round.Warden, seed.Warden)
	}
	if round.Clean() {
		t.Error("the round reported nothing wrong even though three posts are faulty")
	}
}

func TestSweepCounterWhenEveryPostIsTakenIn(t *testing.T) {
	service, st := newSweep(t)

	// Every post taken in on purpose means every goroutine leaves by the early way
	// out. That path has to take the counter down exactly once as well.
	for _, camera := range st.ListCameras(store.CameraFilter{}) {
		if err := st.SetCameraState(camera.ID, model.CameraPulled); err != nil {
			t.Fatalf("pull %s: %v", camera.ID, err)
		}
	}

	round, err := service.Run(seed.Warden)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if round.Posts != 0 || len(round.Checks) != 0 {
		t.Fatalf("the round went out to %d post(s), want none", round.Posts)
	}
	if !round.Clean() {
		t.Errorf("the round found %d fault(s) at no posts at all", round.Faulty)
	}
}

func TestSweepCounterWhenOnePostIsTakenIn(t *testing.T) {
	service, st := newSweep(t)

	// One post out and seven in: the early way out and the ordinary one run side by
	// side in the same round.
	if err := st.SetCameraState("C-01", model.CameraPulled); err != nil {
		t.Fatalf("pull C-01: %v", err)
	}
	round, err := service.Run(seed.Warden)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if round.Posts != 6 {
		t.Errorf("the round went out to %d post(s), want 6", round.Posts)
	}
	for _, check := range round.Checks {
		if check.CameraID == "C-01" {
			t.Error("a post that was taken in was gone out to all the same")
		}
	}
}

func TestSweepCounterOverManyRounds(t *testing.T) {
	service, st := newSweep(t)

	// Half the posts taken in, run over and over. A counter that is taken down
	// twice on the early way out brings the whole process down on the first round,
	// so getting through twenty of them is the point.
	for _, id := range []string{"C-02", "C-04", "C-06", "C-08"} {
		if err := st.SetCameraState(id, model.CameraPulled); err != nil {
			t.Fatalf("pull %s: %v", id, err)
		}
	}
	for round := 0; round < 20; round++ {
		got, err := service.Run(seed.Warden)
		if err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
		if got.Posts != 4 {
			t.Fatalf("round %d went out to %d post(s), want 4", round, got.Posts)
		}
	}
}

func TestSweepCounterWithASinglePost(t *testing.T) {
	st := store.New()
	if err := st.PutCell(model.Cell{ID: "G-01", Name: "独格", Habitat: model.HabitatForest, AreaHa: 10}); err != nil {
		t.Fatalf("put the cell: %v", err)
	}
	if err := st.PutCamera(model.Camera{ID: "C-01", Name: "独台", CellID: "G-01",
		BatteryPercent: 90, CardPercent: 10, State: model.CameraPulled}); err != nil {
		t.Fatalf("put the camera: %v", err)
	}

	round, err := sweep.New(st).Run(seed.Warden)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if round.Posts != 0 {
		t.Errorf("the round went out to %d post(s), want none", round.Posts)
	}
}

func TestSweepCounterFindsWhatIsWrong(t *testing.T) {
	service, _ := newSweep(t)

	round, err := service.Run(seed.Warden)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}

	byID := map[string]sweep.Check{}
	for _, check := range round.Checks {
		byID[check.CameraID] = check
	}
	want := map[string]errs.Code{
		"C-01":              "",
		"C-02":              "",
		"C-03":              "",
		"C-05":              "",
		seed.FlatCameraID:   errs.CodeCameraFlat,
		seed.StolenCameraID: errs.CodeCameraStolen,
		seed.FullCameraID:   errs.CodeCardFull,
	}
	for id, code := range want {
		check, ok := byID[id]
		if !ok {
			t.Errorf("%s was never gone out to", id)
			continue
		}
		if check.Code != code {
			t.Errorf("%s came back %q, want %q", id, check.Code, code)
		}
		if check.Ok != (code == "") {
			t.Errorf("%s reported ok=%v with code %q", id, check.Ok, check.Code)
		}
	}
}

func TestSweepCounterSortsTheFindings(t *testing.T) {
	service, _ := newSweep(t)

	round, err := service.Run(seed.Warden)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	want := []string{"C-01", "C-02", "C-03", "C-04", "C-05", "C-06", "C-07"}
	for i, id := range want {
		if round.Checks[i].CameraID != id {
			t.Errorf("finding %d is about %s, want %s", i, round.Checks[i].CameraID, id)
		}
	}
}

func TestSweepCounterFaultsAndReactions(t *testing.T) {
	service, _ := newSweep(t)

	round, err := service.Run(seed.Warden)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}

	faults := sweep.Faults(round)
	if len(faults) != 3 {
		t.Fatalf("%d fault(s), want 3", len(faults))
	}
	if got := triage.Worst(faults); got != triage.ReactionVisit {
		t.Errorf("the worst reaction is %q, want %q", got, triage.ReactionVisit)
	}
	for _, tally := range triage.Tallies(faults) {
		if tally.Reaction == triage.ReactionVisit && tally.Failures != 3 {
			t.Errorf("%d fault(s) call for a visit, want 3", tally.Failures)
		}
	}
}

func TestSweepCounterByCell(t *testing.T) {
	service, _ := newSweep(t)

	round, err := service.Run(seed.Warden)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}

	rows := sweep.ByCell(round)
	if len(rows) != 6 {
		t.Fatalf("%d cell row(s), want 6", len(rows))
	}
	byID := map[string]sweep.CellRow{}
	for _, row := range rows {
		byID[row.CellID] = row
	}
	want := []struct {
		cellID string
		posts  int
		ok     int
		faulty int
		frames int
	}{
		{"G-01", 2, 2, 0, 8},
		{"G-02", 1, 1, 0, 3},
		{"G-03", 1, 0, 1, 1},
		{"G-04", 1, 1, 0, 3},
		{"G-05", 1, 0, 1, 0},
		{"G-06", 1, 0, 1, 2},
	}
	for _, tc := range want {
		row, ok := byID[tc.cellID]
		if !ok {
			t.Errorf("%s is not on the round at all", tc.cellID)
			continue
		}
		if row.Posts != tc.posts || row.Ok != tc.ok ||
			row.Faulty != tc.faulty || row.Frames != tc.frames {
			t.Errorf("%s = %d post(s) / %d ok / %d faulty / %d frame(s), want %d / %d / %d / %d",
				tc.cellID, row.Posts, row.Ok, row.Faulty, row.Frames,
				tc.posts, tc.ok, tc.faulty, tc.frames)
		}
	}
}

func TestSweepCounterRefusals(t *testing.T) {
	service, _ := newSweep(t)

	if _, err := service.Run(""); err == nil {
		t.Error("a sweep nobody signed for went ahead")
	}
}

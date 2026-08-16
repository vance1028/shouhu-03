package rescue_test

import (
	"testing"

	"shouhu/internal/model"
	"shouhu/internal/rescue"
	"shouhu/internal/seed"
	"shouhu/internal/store"
)

// newRescue builds a rescue service on the demo data set.
func newRescue(t *testing.T) (*rescue.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return rescue.New(st), st
}

func TestLedgerOptionalOfAFileThatIsStillOpen(t *testing.T) {
	service, _ := newRescue(t)

	// An animal still being looked after has neither a release nor a post mortem,
	// so the three columns that come out of those stay empty.
	line, err := service.Of(seed.InCarePatientID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.InCarePatientID, err)
	}
	if line.State != model.PatientInCare {
		t.Fatalf("%s is %s, want in care", line.PatientID, line.State)
	}
	if line.OutcomeDay != 0 {
		t.Errorf("%s has an outcome on day %d, want none", line.PatientID, line.OutcomeDay)
	}
	if line.OutcomeCellID != "" {
		t.Errorf("%s was let go into %q, want nowhere", line.PatientID, line.OutcomeCellID)
	}
	if line.RingNo != "" || line.Cause != "" || line.Warden != "" {
		t.Errorf("%s = ring %q / cause %q / warden %q, want all empty",
			line.PatientID, line.RingNo, line.Cause, line.Warden)
	}
	// Day 21 to day 30 is nine days of care so far.
	if line.DaysInCare != 9 {
		t.Errorf("%s has been looked after %d day(s), want 9", line.PatientID, line.DaysInCare)
	}
	if got, want := line.Summary(), "R-001 马麝 在治 已治9天"; got != want {
		t.Errorf("the summary is %q, want %q", got, want)
	}
}

func TestLedgerOptionalOfAFileThatEndedInARelease(t *testing.T) {
	service, _ := newRescue(t)

	line, err := service.Of(seed.ReleasedPatientID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.ReleasedPatientID, err)
	}
	if line.OutcomeDay != 19 || line.OutcomeCellID != seed.SouthCellID {
		t.Errorf("%s went out on day %d into %q, want day 19 into %s",
			line.PatientID, line.OutcomeDay, line.OutcomeCellID, seed.SouthCellID)
	}
	if line.RingNo != "B-0142" {
		t.Errorf("%s wears ring %q, want B-0142", line.PatientID, line.RingNo)
	}
	if line.Cause != "" {
		t.Errorf("%s has a post mortem cause %q even though it was let go",
			line.PatientID, line.Cause)
	}
	if line.Warden != seed.Warden {
		t.Errorf("%s was signed off by %q, want %q", line.PatientID, line.Warden, seed.Warden)
	}
	if line.DaysInCare != 7 {
		t.Errorf("%s was looked after %d day(s), want 7", line.PatientID, line.DaysInCare)
	}
	if got, want := line.Summary(), "R-002 岩羊 已放归 第19天放归 G-06"; got != want {
		t.Errorf("the summary is %q, want %q", got, want)
	}
}

func TestLedgerOptionalOfAFileThatEndedInAPostMortem(t *testing.T) {
	service, _ := newRescue(t)

	line, err := service.Of(seed.DiedPatientID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.DiedPatientID, err)
	}
	if line.OutcomeDay != 17 || line.Cause != "失血" {
		t.Errorf("%s ended on day %d with %q, want day 17 with 失血",
			line.PatientID, line.OutcomeDay, line.Cause)
	}
	if line.OutcomeCellID != "" || line.RingNo != "" {
		t.Errorf("%s was let go into %q wearing %q even though it died",
			line.PatientID, line.OutcomeCellID, line.RingNo)
	}
	if line.Warden != "护林员乙" {
		t.Errorf("%s was signed off by %q, want 护林员乙", line.PatientID, line.Warden)
	}
	if line.DaysInCare != 2 {
		t.Errorf("%s was looked after %d day(s), want 2", line.PatientID, line.DaysInCare)
	}
}

func TestLedgerOptionalOfAFileThatWasHandedOn(t *testing.T) {
	service, _ := newRescue(t)

	// An animal passed to a bigger centre is closed, but it grew neither of the
	// optional halves either.
	line, err := service.Of("R-005")
	if err != nil {
		t.Fatalf("read R-005: %v", err)
	}
	if line.State != model.PatientMoved {
		t.Fatalf("R-005 is %s, want moved", line.State)
	}
	if line.OutcomeDay != 0 || line.OutcomeCellID != "" || line.Cause != "" || line.Warden != "" {
		t.Errorf("R-005 = day %d / cell %q / cause %q / warden %q, want all empty",
			line.OutcomeDay, line.OutcomeCellID, line.Cause, line.Warden)
	}
	if line.DaysInCare != 3 {
		t.Errorf("R-005 was looked after %d day(s), want 3", line.DaysInCare)
	}
}

func TestLedgerOptionalOfTheWholeRoom(t *testing.T) {
	service, _ := newRescue(t)

	lines := service.Ledger(store.PatientFilter{})
	if len(lines) != 5 {
		t.Fatalf("%d ledger line(s), want 5", len(lines))
	}

	want := []struct {
		id      string
		state   model.PatientState
		day     int
		cell    string
		ring    string
		cause   string
		days    int
		hasHalf bool
	}{
		{"R-001", model.PatientInCare, 0, "", "", "", 9, false},
		{"R-002", model.PatientReleased, 19, "G-06", "B-0142", "", 7, true},
		{"R-003", model.PatientDied, 17, "", "", "失血", 2, true},
		{"R-004", model.PatientReleased, 26, "G-04", "", "", 2, true},
		{"R-005", model.PatientMoved, 0, "", "", "", 3, false},
	}
	for i, tc := range want {
		line := lines[i]
		if line.PatientID != tc.id || line.State != tc.state {
			t.Errorf("line %d = %s %s, want %s %s", i, line.PatientID, line.State, tc.id, tc.state)
			continue
		}
		if line.OutcomeDay != tc.day || line.OutcomeCellID != tc.cell ||
			line.RingNo != tc.ring || line.Cause != tc.cause {
			t.Errorf("%s = day %d / cell %q / ring %q / cause %q, want %d / %q / %q / %q",
				tc.id, line.OutcomeDay, line.OutcomeCellID, line.RingNo, line.Cause,
				tc.day, tc.cell, tc.ring, tc.cause)
		}
		if line.DaysInCare != tc.days {
			t.Errorf("%s was looked after %d day(s), want %d", tc.id, line.DaysInCare, tc.days)
		}
	}
}

func TestLedgerOptionalOfARoomWhereNothingIsClosed(t *testing.T) {
	service, st := newRescue(t)

	// Five fresh files, none of which has grown either optional half.
	for i := 0; i < 5; i++ {
		if _, err := service.TakeIn(rescue.Intake{
			SpeciesCode: seed.CommonSpecies,
			FoundCellID: seed.CentreCellID,
			Condition:   "体弱",
		}); err != nil {
			t.Fatalf("take one in: %v", err)
		}
	}

	lines := service.Ledger(store.PatientFilter{Open: true})
	if len(lines) != 6 {
		t.Fatalf("%d open file(s), want 6", len(lines))
	}
	for _, line := range lines {
		if line.OutcomeDay != 0 || line.OutcomeCellID != "" || line.Cause != "" {
			t.Errorf("%s is open but carries an outcome: %+v", line.PatientID, line)
		}
	}
	if got := len(st.ListPatients(store.PatientFilter{Open: true})); got != 6 {
		t.Errorf("the books hold %d open file(s), want 6", got)
	}
}

func TestLedgerOptionalAfterALetGo(t *testing.T) {
	service, _ := newRescue(t)

	if _, err := service.Release(seed.InCarePatientID, "G-02", "B-0207", seed.Warden); err != nil {
		t.Fatalf("let %s go: %v", seed.InCarePatientID, err)
	}
	line, err := service.Of(seed.InCarePatientID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.InCarePatientID, err)
	}
	if line.State != model.PatientReleased {
		t.Fatalf("%s is %s, want released", line.PatientID, line.State)
	}
	if line.OutcomeDay != seed.Today || line.OutcomeCellID != "G-02" || line.RingNo != "B-0207" {
		t.Errorf("%s = day %d / cell %q / ring %q, want %d / G-02 / B-0207",
			line.PatientID, line.OutcomeDay, line.OutcomeCellID, line.RingNo, seed.Today)
	}
	if line.Cause != "" {
		t.Errorf("%s carries a post mortem cause %q", line.PatientID, line.Cause)
	}
}

func TestLedgerOptionalAfterAPostMortem(t *testing.T) {
	service, _ := newRescue(t)

	if _, err := service.RecordDeath(seed.InCarePatientID, "感染", seed.Warden); err != nil {
		t.Fatalf("close %s: %v", seed.InCarePatientID, err)
	}
	line, err := service.Of(seed.InCarePatientID)
	if err != nil {
		t.Fatalf("read %s: %v", seed.InCarePatientID, err)
	}
	if line.Cause != "感染" || line.OutcomeDay != seed.Today {
		t.Errorf("%s = day %d with %q, want %d with 感染",
			line.PatientID, line.OutcomeDay, line.Cause, seed.Today)
	}
	if line.OutcomeCellID != "" || line.RingNo != "" {
		t.Errorf("%s was let go into %q wearing %q", line.PatientID, line.OutcomeCellID, line.RingNo)
	}
}

func TestLedgerOptionalRings(t *testing.T) {
	service, _ := newRescue(t)

	rings := service.Rings()
	if len(rings) != 1 {
		t.Fatalf("%d ring(s) out there, want 1", len(rings))
	}
	if rings[0].RingNo != "B-0142" || rings[0].PatientID != "R-002" {
		t.Errorf("the ring = %+v, want B-0142 off R-002", rings[0])
	}
	if rings[0].CellID != seed.SouthCellID || rings[0].Day != 19 {
		t.Errorf("the ring went out into %q on day %d, want %s on day 19",
			rings[0].CellID, rings[0].Day, seed.SouthCellID)
	}
	if rings[0].SpeciesName != "岩羊" {
		t.Errorf("the ring is on a %q, want 岩羊", rings[0].SpeciesName)
	}
}

func TestLedgerOptionalTotals(t *testing.T) {
	service, _ := newRescue(t)

	totals := service.Totals()
	want := map[string][2]int{
		"patients":  {totals.Patients, 5},
		"in_care":   {totals.InCare, 1},
		"released":  {totals.Released, 2},
		"died":      {totals.Died, 1},
		"moved":     {totals.Moved, 1},
		"ringed":    {totals.Ringed, 1},
		"care_days": {totals.CareDays, 23},
		"watched":   {totals.WatchedPatients, 3},
		"release_%": {totals.ReleasePercent(), 50},
	}
	for name, pair := range want {
		if pair[0] != pair[1] {
			t.Errorf("%s = %d, want %d", name, pair[0], pair[1])
		}
	}
}

func TestLedgerOptionalRefusals(t *testing.T) {
	service, _ := newRescue(t)

	if _, err := service.Of("R-999"); err == nil {
		t.Error("a file that was never opened was read all the same")
	}
	if _, err := service.Release("R-999", "G-01", "", seed.Warden); err == nil {
		t.Error("a file that was never opened was closed all the same")
	}
	if _, err := service.Release(seed.ReleasedPatientID, "G-01", "", seed.Warden); err == nil {
		t.Error("an animal that already went out went out twice")
	}
	if _, err := service.Release(seed.InCarePatientID, seed.ClosedCellID, "", seed.Warden); err == nil {
		t.Error("an animal was let go into a cell that is shut to releases")
	}
	if _, err := service.Release(seed.InCarePatientID, "G-01", "", ""); err == nil {
		t.Error("a release nobody signed for went ahead")
	}
	if _, err := service.RecordDeath(seed.InCarePatientID, "", seed.Warden); err == nil {
		t.Error("a post mortem with nothing to say went ahead")
	}
}

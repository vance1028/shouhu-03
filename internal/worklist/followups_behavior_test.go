package worklist_test

import (
	"testing"

	"shouhu/internal/grid"
	"shouhu/internal/seed"
	"shouhu/internal/store"
	"shouhu/internal/worklist"
)

// newWorklist builds a worklist service on the demo data set.
func newWorklist(t *testing.T) (*worklist.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return worklist.New(st, grid.New(st)), st
}

// ids pulls the frame identifiers out of a list of items.
func ids(items []worklist.Item) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.SightingID)
	}
	return out
}

// walkedIDs pulls the frame identifiers out of what a walk went through.
func walkedIDs(round worklist.Round) []string {
	out := make([]string, 0, len(round.Walked))
	for _, walked := range round.Walked {
		out = append(out, walked.SightingID)
	}
	return out
}

// same reports whether two lists of identifiers hold the same thing.
func same(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestWalkFollowUpsGoesThroughWhatItAdded(t *testing.T) {
	service, _ := newWorklist(t)

	round, err := service.Walk(seed.Warden)
	if err != nil {
		t.Fatalf("walk: %v", err)
	}

	if round.Started != 6 {
		t.Fatalf("the walk started from %d frame(s), want 6", round.Started)
	}
	if round.FollowUps != 4 {
		t.Fatalf("the walk added %d cross check(s), want 4", round.FollowUps)
	}
	if round.Reviewed != 10 {
		t.Errorf("the walk went through %d frame(s), want 10: "+
			"the cross checks it put on the list have to be walked too", round.Reviewed)
	}
	if len(round.Walked) != 10 {
		t.Errorf("the walk logged %d frame(s), want 10: %v", len(round.Walked), walkedIDs(round))
	}

	want := []string{
		"S-0007", "S-0008", "S-0009", "S-0010", "S-0011", "S-0012",
		"S-0013", "S-0014", "S-0015", "S-0016",
	}
	if got := walkedIDs(round); !same(got, want) {
		t.Errorf("the walk went through %v, want %v", got, want)
	}
}

func TestWalkFollowUpsLeavesOnlyWhatNothingCalledFor(t *testing.T) {
	service, st := newWorklist(t)

	round, err := service.Walk(seed.Warden)
	if err != nil {
		t.Fatalf("walk: %v", err)
	}

	// S-0017 sits in an hour no strictly protected frame was filed in, so nothing
	// calls it in and it is the only frame left waiting.
	if round.Left != 1 {
		t.Fatalf("%d frame(s) left waiting, want 1", round.Left)
	}
	if round.Complete() {
		t.Error("the walk reported nothing left even though one frame is still waiting")
	}

	left := st.ListSightings(store.SightingFilter{Unreviewed: true})
	if len(left) != 1 || left[0].ID != "S-0017" {
		t.Errorf("the frames left waiting are %v, want [S-0017]",
			ids(service.Pending()))
	}
}

func TestWalkFollowUpsMarksTheAddedFramesAsGoneThrough(t *testing.T) {
	service, st := newWorklist(t)

	if _, err := service.Walk(seed.Warden); err != nil {
		t.Fatalf("walk: %v", err)
	}

	for _, id := range []string{"S-0013", "S-0014", "S-0015", "S-0016"} {
		sighting, err := st.Sighting(id)
		if err != nil {
			t.Fatalf("read %s: %v", id, err)
		}
		if !sighting.Reviewed {
			t.Errorf("%s was added to the list but never gone through", id)
		}
		if sighting.Note != "邻格交叉核对" {
			t.Errorf("%s carries the note %q, want 邻格交叉核对", id, sighting.Note)
		}
	}
}

func TestWalkFollowUpsSaysWhichFrameCalledForWhat(t *testing.T) {
	service, _ := newWorklist(t)

	round, err := service.Walk(seed.Warden)
	if err != nil {
		t.Fatalf("walk: %v", err)
	}

	added := map[string]int{}
	for _, walked := range round.Walked {
		added[walked.SightingID] = walked.AddedFollowUps
	}
	want := map[string]int{
		"S-0007": 1, "S-0008": 0, "S-0009": 1, "S-0010": 1,
		"S-0011": 1, "S-0012": 0,
		"S-0013": 0, "S-0014": 0, "S-0015": 0, "S-0016": 0,
	}
	for id, count := range want {
		got, ok := added[id]
		if !ok {
			t.Errorf("%s is not on the walk at all", id)
			continue
		}
		if got != count {
			t.Errorf("%s called for %d cross check(s), want %d", id, got, count)
		}
	}
}

func TestWalkFollowUpsOfASecondWalk(t *testing.T) {
	service, _ := newWorklist(t)

	if _, err := service.Walk(seed.Warden); err != nil {
		t.Fatalf("first walk: %v", err)
	}
	second, err := service.Walk(seed.Warden)
	if err != nil {
		t.Fatalf("second walk: %v", err)
	}

	// Everything a walk can reach has been reached, so a second walk starts from
	// nothing and adds nothing.
	if second.Started != 0 || second.Reviewed != 0 || second.FollowUps != 0 {
		t.Errorf("the second walk = %+v, want nothing started, gone through or added", second)
	}
	if second.Left != 1 {
		t.Errorf("the second walk left %d frame(s), want 1", second.Left)
	}
}

func TestWalkFollowUpsWhenEveryFrameIsNamed(t *testing.T) {
	service, st := newWorklist(t)

	// Naming the five frames nobody had named puts them on the list a walk starts
	// from, so the walk needs no cross checks at all and still clears the lot.
	for _, id := range []string{"S-0013", "S-0014", "S-0015", "S-0016", "S-0017"} {
		if err := st.NameSighting(id, seed.CommonSpecies); err != nil {
			t.Fatalf("name %s: %v", id, err)
		}
	}

	round, err := service.Walk(seed.Warden)
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if round.Started != 11 || round.Reviewed != 11 {
		t.Errorf("the walk started from %d and went through %d, want 11 and 11",
			round.Started, round.Reviewed)
	}
	if round.FollowUps != 0 {
		t.Errorf("the walk added %d cross check(s), want none", round.FollowUps)
	}
	if !round.Complete() {
		t.Errorf("%d frame(s) left waiting, want none", round.Left)
	}
}

func TestWalkFollowUpsWhenNothingIsNamed(t *testing.T) {
	service, st := newWorklist(t)

	// With nothing named, the walk has nowhere to start and nothing to add.
	for _, sighting := range st.ListSightings(store.SightingFilter{}) {
		if err := st.NameSighting(sighting.ID, ""); err != nil {
			t.Fatalf("unname %s: %v", sighting.ID, err)
		}
	}

	round, err := service.Walk(seed.Warden)
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if round.Started != 0 || round.Reviewed != 0 || round.FollowUps != 0 {
		t.Errorf("the walk = %+v, want nothing at all", round)
	}
	if round.Left != 11 {
		t.Errorf("%d frame(s) left waiting, want 11", round.Left)
	}
}

func TestWalkFollowUpsOfALongRunOfAdditions(t *testing.T) {
	service, st := newWorklist(t)

	// Six more unnamed frames in the very hour the core cell's first grade frame
	// was filed in. Every one of them is a cross check the walk has to reach, so a
	// walk that only looks at the frames it started with misses all six.
	for i := 0; i < 6; i++ {
		id := st.NextSightingID()
		if err := st.PutSighting(sightingAt(id, "C-02", 18, 23)); err != nil {
			t.Fatalf("file %s: %v", id, err)
		}
	}

	round, err := service.Walk(seed.Warden)
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if round.Started != 6 {
		t.Fatalf("the walk started from %d frame(s), want 6", round.Started)
	}
	if round.FollowUps != 10 {
		t.Fatalf("the walk added %d cross check(s), want 10", round.FollowUps)
	}
	if round.Reviewed != 16 {
		t.Errorf("the walk went through %d frame(s), want 16", round.Reviewed)
	}
	if round.Left != 1 {
		t.Errorf("%d frame(s) left waiting, want 1", round.Left)
	}
}

func TestWalkFollowUpsDoNotGoRoundInCircles(t *testing.T) {
	service, st := newWorklist(t)

	round, err := service.Walk(seed.Warden)
	if err != nil {
		t.Fatalf("walk: %v", err)
	}

	// Nothing is gone through twice.
	seen := map[string]bool{}
	for _, walked := range round.Walked {
		if seen[walked.SightingID] {
			t.Errorf("%s was gone through twice", walked.SightingID)
		}
		seen[walked.SightingID] = true
	}
	if len(seen) != round.Reviewed {
		t.Errorf("%d frame(s) logged once each but %d were gone through",
			len(seen), round.Reviewed)
	}
	if got := len(st.ListSightings(store.SightingFilter{Unreviewed: true})); got != round.Left {
		t.Errorf("the books say %d frame(s) are waiting but the walk says %d", got, round.Left)
	}
}

func TestWalkFollowUpsRefusals(t *testing.T) {
	service, _ := newWorklist(t)

	if _, err := service.Walk(""); err == nil {
		t.Error("a walk nobody signed for went ahead")
	}
}

func TestWalkFollowUpsLeaveThePendingListAlone(t *testing.T) {
	service, _ := newWorklist(t)

	pending := service.Pending()
	if len(pending) != 11 {
		t.Fatalf("%d frame(s) waiting, want 11", len(pending))
	}
	ready := service.Ready()
	if len(ready) != 6 {
		t.Fatalf("%d frame(s) a walk can start from, want 6: %v", len(ready), ids(ready))
	}
	for _, item := range ready {
		if item.SpeciesCode == "" {
			t.Errorf("%s has no species but is on the list a walk starts from", item.SightingID)
		}
	}
	rows := service.ByCell()
	if len(rows) != 5 {
		t.Errorf("the waiting frames touch %d cell(s), want 5", len(rows))
	}
}

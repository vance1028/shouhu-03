package triage_test

import (
	"errors"
	"fmt"
	"testing"

	"shouhu/internal/errs"
	"shouhu/internal/triage"
)

// wrapped puts one failure of a code inside another failure of the same code, the
// way the services do on the way up.
func wrapped(code errs.Code, depth int) error {
	err := errs.New(code, "at the post")
	for i := 0; i < depth; i++ {
		err = errs.Wrap(code, err, "layer %d", i)
	}
	return err
}

func TestTriageWrappedOfABareSentinel(t *testing.T) {
	// A bare sentinel is the easy case and has to keep working.
	cases := []struct {
		err  error
		want triage.Reaction
	}{
		{errs.CameraFlat, triage.ReactionVisit},
		{errs.CardFull, triage.ReactionVisit},
		{errs.CameraStolen, triage.ReactionVisit},
		{errs.StationBusy, triage.ReactionRetry},
		{errs.WeatherClosed, triage.ReactionRetry},
		{errs.Cancelled, triage.ReactionRetry},
		{errs.HabitatClosed, triage.ReactionHandOff},
		{errs.PatientClosed, triage.ReactionHandOff},
		{errs.NoWarden, triage.ReactionHandOff},
		{errs.BadRequest, triage.ReactionRefuse},
		{errs.CameraNotFound, triage.ReactionRefuse},
		{nil, triage.ReactionNone},
	}
	for _, tc := range cases {
		if got := triage.Of(tc.err); got != tc.want {
			t.Errorf("Of(%v) = %q, want %q", tc.err, got, tc.want)
		}
	}
}

func TestTriageWrappedOfAFreshFailure(t *testing.T) {
	// A failure the services built themselves is not the sentinel value, it only
	// carries the same code. It still has to be decided on the same way.
	cases := []struct {
		code errs.Code
		want triage.Reaction
	}{
		{errs.CodeCameraFlat, triage.ReactionVisit},
		{errs.CodeCardFull, triage.ReactionVisit},
		{errs.CodeCameraStolen, triage.ReactionVisit},
		{errs.CodeStationBusy, triage.ReactionRetry},
		{errs.CodeWeatherClosed, triage.ReactionRetry},
		{errs.CodeCancelled, triage.ReactionRetry},
		{errs.CodeHabitatClosed, triage.ReactionHandOff},
		{errs.CodePatientClosed, triage.ReactionHandOff},
		{errs.CodeNoWarden, triage.ReactionHandOff},
		{errs.CodeBadRequest, triage.ReactionRefuse},
		{errs.CodeCameraNotFound, triage.ReactionRefuse},
	}
	for _, tc := range cases {
		err := errs.New(tc.code, "camera C-04 is down to 8%%")
		if got := triage.Of(err); got != tc.want {
			t.Errorf("Of(a fresh %s) = %q, want %q: a failure only carries a code, "+
				"it is not the sentinel itself", tc.code, got, tc.want)
		}
	}
}

func TestTriageWrappedOfAWrappedFailure(t *testing.T) {
	// This is what the services really hand up: a failure wrapped once or twice on
	// the way out of the layer that raised it.
	cases := []struct {
		code errs.Code
		want triage.Reaction
	}{
		{errs.CodeCameraFlat, triage.ReactionVisit},
		{errs.CodeCardFull, triage.ReactionVisit},
		{errs.CodeCameraStolen, triage.ReactionVisit},
		{errs.CodeStationBusy, triage.ReactionRetry},
		{errs.CodeWeatherClosed, triage.ReactionRetry},
		{errs.CodeHabitatClosed, triage.ReactionHandOff},
		{errs.CodePatientClosed, triage.ReactionHandOff},
		{errs.CodeNoWarden, triage.ReactionHandOff},
	}
	for _, depth := range []int{1, 2, 3} {
		for _, tc := range cases {
			err := wrapped(tc.code, depth)
			if got := triage.Of(err); got != tc.want {
				t.Errorf("Of(%s wrapped %d time(s)) = %q, want %q",
					tc.code, depth, got, tc.want)
			}
		}
	}
}

func TestTriageWrappedAgreesWithErrorsIs(t *testing.T) {
	// The chain itself is sound: errors.Is finds the sentinel through any number of
	// wrappings. Whatever decides on a failure has to agree with it.
	pairs := []struct {
		code     errs.Code
		sentinel error
	}{
		{errs.CodeCameraFlat, errs.CameraFlat},
		{errs.CodeCardFull, errs.CardFull},
		{errs.CodeCameraStolen, errs.CameraStolen},
		{errs.CodeStationBusy, errs.StationBusy},
		{errs.CodeHabitatClosed, errs.HabitatClosed},
		{errs.CodeNoWarden, errs.NoWarden},
	}
	for _, pair := range pairs {
		err := wrapped(pair.code, 2)
		if !errors.Is(err, pair.sentinel) {
			t.Fatalf("errors.Is could not find %v in a wrapped %s", pair.sentinel, pair.code)
		}
		if triage.Of(err) == triage.ReactionRefuse {
			t.Errorf("errors.Is finds %v in the failure but it was still refused",
				pair.sentinel)
		}
	}
}

func TestTriageWrappedOfAFailureUnderAnotherPackagesWrapping(t *testing.T) {
	// fmt.Errorf with %w is a chain too, and the decision has to walk it.
	err := fmt.Errorf("read the post: %w", errs.New(errs.CodeCameraFlat, "8%%"))
	if got := triage.Of(err); got != triage.ReactionVisit {
		t.Errorf("Of(a failure under fmt.Errorf) = %q, want %q", got, triage.ReactionVisit)
	}
	if !triage.NeedsAVisit(err) {
		t.Error("a flat camera under fmt.Errorf does not call for a visit")
	}
}

func TestTriageWrappedHelpers(t *testing.T) {
	flat := wrapped(errs.CodeCameraFlat, 1)
	busy := wrapped(errs.CodeStationBusy, 1)
	bad := wrapped(errs.CodeBadRequest, 1)

	if !triage.NeedsAVisit(flat) {
		t.Error("a wrapped flat camera does not call for a visit")
	}
	if triage.Retryable(flat) {
		t.Error("a wrapped flat camera was called worth another go")
	}
	if !triage.Retryable(busy) {
		t.Error("a wrapped busy station is not worth another go")
	}
	if triage.NeedsAVisit(busy) {
		t.Error("a wrapped busy station was said to need a visit")
	}
	if triage.Retryable(bad) || triage.NeedsAVisit(bad) {
		t.Error("wrapped nonsense was called worth another go or a visit")
	}
	if triage.Retryable(nil) || triage.NeedsAVisit(nil) {
		t.Error("a success was called worth another go or a visit")
	}
}

func TestTriageWrappedNotes(t *testing.T) {
	err := errs.Wrap(errs.CodeCameraFlat,
		errs.New(errs.CodeCameraFlat, "camera C-04 is down to 8%%"), "sweep of C-04")

	note := triage.NoteOf(err)
	if note.Code != errs.CodeCameraFlat {
		t.Errorf("the note is about %q, want %q", note.Code, errs.CodeCameraFlat)
	}
	if note.DeepestCode != errs.CodeCameraFlat {
		t.Errorf("the innermost code is %q, want %q", note.DeepestCode, errs.CodeCameraFlat)
	}
	if note.Reaction != triage.ReactionVisit {
		t.Errorf("the note says %q, want %q", note.Reaction, triage.ReactionVisit)
	}
	if note.ReactionLabel != "派人巡查" {
		t.Errorf("the note prints %q, want 派人巡查", note.ReactionLabel)
	}
	if note.Missing {
		t.Error("a flat camera was counted as something that was not there")
	}

	gone := triage.NoteOf(errs.Wrap(errs.CodeCameraNotFound,
		errs.New(errs.CodeCameraNotFound, "C-99"), "sweep of C-99"))
	if !gone.Missing {
		t.Error("a camera that was never set up was not counted as missing")
	}
	if gone.Reaction != triage.ReactionRefuse {
		t.Errorf("a camera that was never set up got %q, want %q",
			gone.Reaction, triage.ReactionRefuse)
	}
}

func TestTriageWrappedTallies(t *testing.T) {
	failures := []error{
		wrapped(errs.CodeCameraFlat, 1),
		wrapped(errs.CodeCardFull, 2),
		wrapped(errs.CodeCameraStolen, 1),
		wrapped(errs.CodeStationBusy, 1),
		wrapped(errs.CodeHabitatClosed, 1),
		wrapped(errs.CodeBadRequest, 1),
	}

	counts := map[triage.Reaction]int{}
	for _, tally := range triage.Tallies(failures) {
		counts[tally.Reaction] = tally.Failures
	}
	want := map[triage.Reaction]int{
		triage.ReactionNone:    0,
		triage.ReactionRetry:   1,
		triage.ReactionVisit:   3,
		triage.ReactionHandOff: 1,
		triage.ReactionRefuse:  1,
	}
	for reaction, count := range want {
		if counts[reaction] != count {
			t.Errorf("%q got %d failure(s), want %d", reaction, counts[reaction], count)
		}
	}

	if got := triage.Worst(failures); got != triage.ReactionRefuse {
		t.Errorf("the worst of the batch is %q, want %q", got, triage.ReactionRefuse)
	}
	if got := triage.Worst(failures[:4]); got != triage.ReactionVisit {
		t.Errorf("the worst of the first four is %q, want %q", got, triage.ReactionVisit)
	}
	if got := triage.Worst(nil); got != triage.ReactionNone {
		t.Errorf("the worst of nothing is %q, want %q", got, triage.ReactionNone)
	}
}

func TestTriageWrappedCodes(t *testing.T) {
	failures := []error{
		wrapped(errs.CodeCameraFlat, 1),
		wrapped(errs.CodeCameraFlat, 2),
		wrapped(errs.CodeCardFull, 1),
		nil,
	}
	codes := triage.Codes(failures)
	if len(codes) != 2 {
		t.Fatalf("%d code(s), want 2: %v", len(codes), codes)
	}
	if codes[0] != errs.CodeCameraFlat || codes[1] != errs.CodeCardFull {
		t.Errorf("the codes are %v, want [CAMERA_FLAT CARD_FULL]", codes)
	}
}

func TestTriageWrappedReactionsAndLabels(t *testing.T) {
	reactions := triage.Reactions()
	if len(reactions) != 5 {
		t.Fatalf("%d reaction(s), want 5", len(reactions))
	}
	want := map[triage.Reaction]string{
		triage.ReactionNone:    "无需处置",
		triage.ReactionRetry:   "稍后重试",
		triage.ReactionVisit:   "派人巡查",
		triage.ReactionHandOff: "转人工",
		triage.ReactionRefuse:  "驳回",
	}
	for reaction, label := range want {
		if got := triage.ReactionLabel(reaction); got != label {
			t.Errorf("ReactionLabel(%q) = %q, want %q", reaction, got, label)
		}
	}
	if got := triage.ReactionLabel("nonsense"); got != "nonsense" {
		t.Errorf("ReactionLabel of something unknown = %q", got)
	}
}

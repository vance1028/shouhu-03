package errs_test

import (
	"errors"
	"fmt"
	"testing"

	"shouhu/internal/errs"
)

func TestNewCarriesItsCode(t *testing.T) {
	err := errs.New(errs.CodeCameraFlat, "camera %s is down to %d%%", "C-04", 8)
	if got := errs.CodeOf(err); got != errs.CodeCameraFlat {
		t.Errorf("CodeOf = %q, want %q", got, errs.CodeCameraFlat)
	}
	if got, want := errs.DetailOf(err), "camera C-04 is down to 8%"; got != want {
		t.Errorf("DetailOf = %q, want %q", got, want)
	}
	if got, want := err.Error(), "CAMERA_FLAT: camera C-04 is down to 8%"; got != want {
		t.Errorf("Error = %q, want %q", got, want)
	}
	if errors.Unwrap(err) != nil {
		t.Error("a fresh failure has something under it")
	}
}

func TestIsFindsASentinelByCode(t *testing.T) {
	pairs := []struct {
		code     errs.Code
		sentinel error
	}{
		{errs.CodeBadRequest, errs.BadRequest},
		{errs.CodeCameraNotFound, errs.CameraNotFound},
		{errs.CodeCellNotFound, errs.CellNotFound},
		{errs.CodeSpeciesNotFound, errs.SpeciesNotFound},
		{errs.CodeSightingNotFound, errs.SightingNotFound},
		{errs.CodePatientNotFound, errs.PatientNotFound},
		{errs.CodeCameraFlat, errs.CameraFlat},
		{errs.CodeCameraStolen, errs.CameraStolen},
		{errs.CodeCardFull, errs.CardFull},
		{errs.CodeAlreadyReviewed, errs.AlreadyReviewed},
		{errs.CodePatientClosed, errs.PatientClosed},
		{errs.CodeHabitatClosed, errs.HabitatClosed},
		{errs.CodeNoWarden, errs.NoWarden},
		{errs.CodeWeatherClosed, errs.WeatherClosed},
		{errs.CodeCancelled, errs.Cancelled},
		{errs.CodeStationBusy, errs.StationBusy},
	}
	for _, pair := range pairs {
		err := errs.New(pair.code, "raised")
		if !errors.Is(err, pair.sentinel) {
			t.Errorf("a fresh %s is not the %s sentinel", pair.code, pair.code)
		}
		for _, other := range pairs {
			if other.code == pair.code {
				continue
			}
			if errors.Is(err, other.sentinel) {
				t.Errorf("a %s was matched against the %s sentinel", pair.code, other.code)
			}
		}
	}
}

func TestWrapKeepsTheChain(t *testing.T) {
	inner := errs.New(errs.CodeCellNotFound, "cell G-99 is not in the reserve")
	outer := errs.Wrap(errs.CodeBadRequest, inner, "release of R-001")

	if got := errs.CodeOf(outer); got != errs.CodeBadRequest {
		t.Errorf("the outermost code is %q, want %q", got, errs.CodeBadRequest)
	}
	if got := errs.Deepest(outer); got != errs.CodeCellNotFound {
		t.Errorf("the innermost code is %q, want %q", got, errs.CodeCellNotFound)
	}
	if !errors.Is(outer, errs.CellNotFound) {
		t.Error("the wrapped failure lost the cell that was not there")
	}
	if !errors.Is(outer, errs.BadRequest) {
		t.Error("the wrapped failure lost its own code")
	}
	if errors.Unwrap(outer) != inner {
		t.Error("Unwrap did not hand back the failure underneath")
	}
	if got, want := outer.Error(),
		"BAD_REQUEST: release of R-001: CELL_NOT_FOUND: cell G-99 is not in the reserve"; got != want {
		t.Errorf("Error = %q, want %q", got, want)
	}
}

func TestWrapOfNothing(t *testing.T) {
	err := errs.Wrap(errs.CodeBadRequest, nil, "nothing underneath")
	if errors.Unwrap(err) != nil {
		t.Error("wrapping nothing still put something underneath")
	}
	if got := errs.Deepest(err); got != errs.CodeBadRequest {
		t.Errorf("the innermost code is %q, want %q", got, errs.CodeBadRequest)
	}
}

func TestDeepestWalksEveryLayer(t *testing.T) {
	err := errs.New(errs.CodeSpeciesNotFound, "SP-999")
	for i := 0; i < 5; i++ {
		err = errs.Wrap(errs.CodeBadRequest, err, "layer %d", i)
	}
	if got := errs.Deepest(err); got != errs.CodeSpeciesNotFound {
		t.Errorf("the innermost code is %q, want %q", got, errs.CodeSpeciesNotFound)
	}
	if got := errs.CodeOf(err); got != errs.CodeBadRequest {
		t.Errorf("the outermost code is %q, want %q", got, errs.CodeBadRequest)
	}
	if !errors.Is(err, errs.SpeciesNotFound) {
		t.Error("five layers of wrapping lost the species that was not on the list")
	}
}

func TestDeepestOfSomethingElse(t *testing.T) {
	plain := errors.New("something the reserve knows nothing about")
	if got := errs.CodeOf(plain); got != "" {
		t.Errorf("CodeOf of a plain failure = %q, want empty", got)
	}
	if got := errs.Deepest(plain); got != "" {
		t.Errorf("Deepest of a plain failure = %q, want empty", got)
	}
	if got := errs.DetailOf(plain); got != plain.Error() {
		t.Errorf("DetailOf of a plain failure = %q", got)
	}
	if errs.Missing(plain) {
		t.Error("a plain failure was counted as something that was not there")
	}
	if got := errs.CodeOf(nil); got != "" {
		t.Errorf("CodeOf(nil) = %q", got)
	}
	if got := errs.DetailOf(nil); got != "" {
		t.Errorf("DetailOf(nil) = %q", got)
	}
}

func TestChainThroughAnotherPackage(t *testing.T) {
	inner := errs.New(errs.CodePatientNotFound, "R-999 was never taken in")
	outer := fmt.Errorf("read the file: %w", inner)

	if !errors.Is(outer, errs.PatientNotFound) {
		t.Error("fmt.Errorf broke the chain")
	}
	if got := errs.CodeOf(outer); got != errs.CodePatientNotFound {
		t.Errorf("CodeOf through fmt.Errorf = %q", got)
	}
	if !errs.Missing(outer) {
		t.Error("a missing file under fmt.Errorf was not counted as missing")
	}
}

func TestErrorsAsReachesTheFault(t *testing.T) {
	inner := errs.New(errs.CodeCardFull, "card 98%% full")
	outer := errs.Wrap(errs.CodeBadRequest, inner, "file a frame")

	var fault *errs.Fault
	if !errors.As(outer, &fault) {
		t.Fatal("errors.As could not reach the fault")
	}
	if fault.Code != errs.CodeBadRequest {
		t.Errorf("errors.As reached the %q layer, want the outermost %q",
			fault.Code, errs.CodeBadRequest)
	}
	var next *errs.Fault
	if !errors.As(fault.Unwrap(), &next) {
		t.Fatal("errors.As could not reach the layer underneath")
	}
	if next.Code != errs.CodeCardFull {
		t.Errorf("the layer underneath is %q, want %q", next.Code, errs.CodeCardFull)
	}
}

func TestMissingCoversEveryLookup(t *testing.T) {
	missing := []errs.Code{
		errs.CodeCameraNotFound, errs.CodeCellNotFound, errs.CodeSpeciesNotFound,
		errs.CodeSightingNotFound, errs.CodePatientNotFound,
	}
	for _, code := range missing {
		if !errs.Missing(errs.New(code, "gone")) {
			t.Errorf("%s was not counted as something that was not there", code)
		}
		if !errs.Missing(errs.Wrap(errs.CodeBadRequest, errs.New(code, "gone"), "wrapped")) {
			t.Errorf("a wrapped %s was not counted as missing", code)
		}
	}
	present := []errs.Code{
		errs.CodeBadRequest, errs.CodeCameraFlat, errs.CodeCardFull,
		errs.CodeNoWarden, errs.CodeStationBusy,
	}
	for _, code := range present {
		if errs.Missing(errs.New(code, "raised")) {
			t.Errorf("%s was counted as something that was not there", code)
		}
	}
}

func TestNilFaultIsSafe(t *testing.T) {
	var fault *errs.Fault
	if got := fault.Error(); got != "<nil fault>" {
		t.Errorf("a nil fault prints as %q", got)
	}
	if fault.Unwrap() != nil {
		t.Error("a nil fault has something under it")
	}
	if fault.Is(errs.BadRequest) {
		t.Error("a nil fault matched a sentinel")
	}
}

func TestSentinelsPrintTheirCode(t *testing.T) {
	cases := []struct {
		code     errs.Code
		sentinel error
	}{
		{errs.CodeBadRequest, errs.BadRequest},
		{errs.CodeNoWarden, errs.NoWarden},
		{errs.CodeCameraFlat, errs.CameraFlat},
		{errs.CodeStationBusy, errs.StationBusy},
	}
	for _, tc := range cases {
		if got := tc.sentinel.Error(); got != string(tc.code) {
			t.Errorf("the %s sentinel prints as %q", tc.code, got)
		}
		if got := errs.SentinelFor(tc.code); got != tc.sentinel {
			t.Errorf("SentinelFor(%s) is not the %s sentinel", tc.code, tc.code)
		}
	}
	if got := errs.SentinelFor("NOT_A_CODE"); got != nil {
		t.Errorf("SentinelFor of a code nobody knows = %v", got)
	}
}

func TestAFaultReportsItselfAsItsSentinel(t *testing.T) {
	// A failure is not the sentinel value, it only stands for it. Handing the two
	// to errors.Is the other way round therefore finds nothing: a bare sentinel has
	// no chain to walk.
	err := errs.New(errs.CodeCameraFlat, "camera C-04 is down to 8%%")
	if !errors.Is(err, errs.CameraFlat) {
		t.Fatal("a fresh failure does not stand for its sentinel")
	}
	if errors.Is(errs.CameraFlat, err) {
		t.Error("the bare sentinel was matched against a failure")
	}
	if errors.Is(errs.CameraFlat, errs.New(errs.CodeCameraFlat, "another one")) {
		t.Error("the bare sentinel was matched against another failure of its code")
	}
	if !errors.Is(errs.CameraFlat, errs.CameraFlat) {
		t.Error("the sentinel is not itself")
	}
}

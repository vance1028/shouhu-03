// Package errs carries the failures of the guard station.
//
// A failure has a code, a sentence a warden can read, and possibly another
// failure underneath it. The code is what the rest of the program decides on, so
// every failure can be matched by code with errors.Is and taken apart with
// errors.As or errors.Unwrap.
package errs

import (
	"errors"
	"fmt"
)

// Code names what went wrong.
type Code string

// The codes the guard station raises.
const (
	// CodeBadRequest is asked-for nonsense.
	CodeBadRequest Code = "BAD_REQUEST"
	// CodeCameraNotFound is a camera post nobody set up.
	CodeCameraNotFound Code = "CAMERA_NOT_FOUND"
	// CodeCellNotFound is a grid cell outside the reserve.
	CodeCellNotFound Code = "CELL_NOT_FOUND"
	// CodeSpeciesNotFound is a species that is not on the list.
	CodeSpeciesNotFound Code = "SPECIES_NOT_FOUND"
	// CodeSightingNotFound is a frame nobody filed.
	CodeSightingNotFound Code = "SIGHTING_NOT_FOUND"
	// CodePatientNotFound is an animal the rescue room never took in.
	CodePatientNotFound Code = "PATIENT_NOT_FOUND"
	// CodeCameraFlat is a camera whose batteries have run down.
	CodeCameraFlat Code = "CAMERA_FLAT"
	// CodeCameraStolen is a camera that was taken off its tree.
	CodeCameraStolen Code = "CAMERA_STOLEN"
	// CodeCardFull is a camera whose card has no room left.
	CodeCardFull Code = "CARD_FULL"
	// CodeAlreadyReviewed is a frame somebody has already gone through.
	CodeAlreadyReviewed Code = "ALREADY_REVIEWED"
	// CodePatientClosed is an animal whose file is already closed.
	CodePatientClosed Code = "PATIENT_CLOSED"
	// CodeHabitatClosed is a cell nobody may release an animal into.
	CodeHabitatClosed Code = "HABITAT_CLOSED"
	// CodeNoWarden is work nobody signed for.
	CodeNoWarden Code = "NO_WARDEN"
	// CodeWeatherClosed is a day the reserve is shut to work.
	CodeWeatherClosed Code = "WEATHER_CLOSED"
	// CodeCancelled is work the caller gave up on.
	CodeCancelled Code = "CANCELLED"
	// CodeStationBusy is a station that cannot take more work.
	CodeStationBusy Code = "STATION_BUSY"
)

// The sentinels the rest of the program matches on.
//
// Each one is a bare value that stands for its code and nothing else. A failure of
// that code reports itself as this sentinel, so errors.Is finds it under any
// number of wrappings.
var (
	BadRequest       = errors.New(string(CodeBadRequest))
	CameraNotFound   = errors.New(string(CodeCameraNotFound))
	CellNotFound     = errors.New(string(CodeCellNotFound))
	SpeciesNotFound  = errors.New(string(CodeSpeciesNotFound))
	SightingNotFound = errors.New(string(CodeSightingNotFound))
	PatientNotFound  = errors.New(string(CodePatientNotFound))
	CameraFlat       = errors.New(string(CodeCameraFlat))
	CameraStolen     = errors.New(string(CodeCameraStolen))
	CardFull         = errors.New(string(CodeCardFull))
	AlreadyReviewed  = errors.New(string(CodeAlreadyReviewed))
	PatientClosed    = errors.New(string(CodePatientClosed))
	HabitatClosed    = errors.New(string(CodeHabitatClosed))
	NoWarden         = errors.New(string(CodeNoWarden))
	WeatherClosed    = errors.New(string(CodeWeatherClosed))
	Cancelled        = errors.New(string(CodeCancelled))
	StationBusy      = errors.New(string(CodeStationBusy))
)

// sentinels maps every code onto the sentinel that stands for it.
var sentinels = map[Code]error{
	CodeBadRequest:       BadRequest,
	CodeCameraNotFound:   CameraNotFound,
	CodeCellNotFound:     CellNotFound,
	CodeSpeciesNotFound:  SpeciesNotFound,
	CodeSightingNotFound: SightingNotFound,
	CodePatientNotFound:  PatientNotFound,
	CodeCameraFlat:       CameraFlat,
	CodeCameraStolen:     CameraStolen,
	CodeCardFull:         CardFull,
	CodeAlreadyReviewed:  AlreadyReviewed,
	CodePatientClosed:    PatientClosed,
	CodeHabitatClosed:    HabitatClosed,
	CodeNoWarden:         NoWarden,
	CodeWeatherClosed:    WeatherClosed,
	CodeCancelled:        Cancelled,
	CodeStationBusy:      StationBusy,
}

// SentinelFor returns the sentinel that stands for a code, or nil for a code
// nobody knows.
func SentinelFor(code Code) error {
	return sentinels[code]
}

// Fault is one failure of the guard station.
type Fault struct {
	// Code names what went wrong.
	Code Code
	// Detail is the sentence a warden reads.
	Detail string
	// cause is the failure this one was built on top of, if any.
	cause error
}

// Error implements error.
func (f *Fault) Error() string {
	if f == nil {
		return "<nil fault>"
	}
	if f.cause != nil {
		return fmt.Sprintf("%s: %s: %v", f.Code, f.Detail, f.cause)
	}
	return fmt.Sprintf("%s: %s", f.Code, f.Detail)
}

// Unwrap hands back the failure underneath, so errors.Is and errors.As reach it.
func (f *Fault) Unwrap() error {
	if f == nil {
		return nil
	}
	return f.cause
}

// Is reports whether the failure stands for target.
//
// A failure reports itself as the sentinel of its code, which is what lets a
// wrapped failure be matched against that sentinel with errors.Is.
func (f *Fault) Is(target error) bool {
	if f == nil || target == nil {
		return false
	}
	return target == sentinels[f.Code]
}

// New builds a failure of one code.
func New(code Code, format string, args ...any) error {
	return &Fault{Code: code, Detail: fmt.Sprintf(format, args...)}
}

// Wrap builds a failure of one code on top of another failure, keeping the
// chain so the cause stays reachable.
func Wrap(code Code, cause error, format string, args ...any) error {
	if cause == nil {
		return New(code, format, args...)
	}
	return &Fault{Code: code, Detail: fmt.Sprintf(format, args...), cause: cause}
}

// CodeOf returns the code of the outermost failure, or an empty code when err is
// nil or is not one of ours.
func CodeOf(err error) Code {
	var fault *Fault
	if errors.As(err, &fault) {
		return fault.Code
	}
	return ""
}

// DetailOf returns the sentence of the outermost failure.
func DetailOf(err error) string {
	var fault *Fault
	if errors.As(err, &fault) {
		return fault.Detail
	}
	if err == nil {
		return ""
	}
	return err.Error()
}

// Deepest returns the code of the innermost failure of ours in the chain.
func Deepest(err error) Code {
	code := Code("")
	for err != nil {
		if fault, ok := err.(*Fault); ok {
			code = fault.Code
		}
		err = errors.Unwrap(err)
	}
	return code
}

// Missing reports whether err says something was not there.
func Missing(err error) bool {
	return errors.Is(err, CameraNotFound) ||
		errors.Is(err, CellNotFound) ||
		errors.Is(err, SpeciesNotFound) ||
		errors.Is(err, SightingNotFound) ||
		errors.Is(err, PatientNotFound)
}

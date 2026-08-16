// Package rescue keeps the rescue room's files.
//
// A file grows two optional halves as the animal's stay ends: a release for one
// that went back out and a post mortem for one that did not. Both are pointers
// that stay nil until they happen, so anything that reads them has to check
// first — a file that is still open has neither.
package rescue

import (
	"fmt"
	"sort"

	"shouhu/internal/errs"
	"shouhu/internal/model"
	"shouhu/internal/store"
)

// Service keeps the files.
type Service struct {
	store *store.Store
}

// New builds a rescue service.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// Intake is what the rescue room was handed.
type Intake struct {
	SpeciesCode string `json:"species_code"`
	// FoundCellID is the grid cell the animal was found in.
	FoundCellID string `json:"found_cell_id"`
	// Condition is what is wrong with it.
	Condition string `json:"condition"`
}

// TakeIn opens a file on one animal.
func (s *Service) TakeIn(intake Intake) (*model.Patient, error) {
	if intake.Condition == "" {
		return nil, errs.New(errs.CodeBadRequest, "take in: say what is wrong with it")
	}
	species, err := s.store.Species(intake.SpeciesCode)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.Cell(intake.FoundCellID); err != nil {
		return nil, err
	}

	patient := &model.Patient{
		ID:          s.store.NextPatientID(),
		SpeciesCode: species.Code,
		FoundCellID: intake.FoundCellID,
		IntakeDay:   s.store.Today(),
		Condition:   intake.Condition,
		State:       model.PatientInCare,
	}
	if err := s.store.PutPatient(patient); err != nil {
		return nil, err
	}
	return patient.Clone(), nil
}

// Release lets one animal go, into a cell that is open to releases.
func (s *Service) Release(patientID, cellID, ringNo, warden string) (*model.Patient, error) {
	if warden == "" {
		return nil, errs.New(errs.CodeNoWarden, "release of %s: nobody signed for it", patientID)
	}
	patient, err := s.store.Patient(patientID)
	if err != nil {
		return nil, err
	}
	if !patient.Open() {
		return nil, errs.New(errs.CodePatientClosed, "patient %s is %s", patient.ID, patient.State)
	}
	cell, err := s.store.Cell(cellID)
	if err != nil {
		return nil, errs.Wrap(errs.CodeOf(err), err, "release of %s", patient.ID)
	}
	if cell.Closed {
		return nil, errs.New(errs.CodeHabitatClosed, "cell %s is shut to releases", cell.ID)
	}

	patient.State = model.PatientReleased
	patient.Release = &model.Release{
		Day:    s.store.Today(),
		CellID: cell.ID,
		RingNo: ringNo,
		Warden: warden,
	}
	if err := s.store.PutPatient(patient); err != nil {
		return nil, err
	}
	return patient.Clone(), nil
}

// RecordDeath closes a file on an animal that did not make it.
func (s *Service) RecordDeath(patientID, cause, warden string) (*model.Patient, error) {
	if warden == "" {
		return nil, errs.New(errs.CodeNoWarden, "post mortem of %s: nobody signed for it", patientID)
	}
	if cause == "" {
		return nil, errs.New(errs.CodeBadRequest, "post mortem of %s: say what it found", patientID)
	}
	patient, err := s.store.Patient(patientID)
	if err != nil {
		return nil, err
	}
	if !patient.Open() {
		return nil, errs.New(errs.CodePatientClosed, "patient %s is %s", patient.ID, patient.State)
	}

	patient.State = model.PatientDied
	patient.Necropsy = &model.Necropsy{
		Day:    s.store.Today(),
		Cause:  cause,
		Warden: warden,
	}
	if err := s.store.PutPatient(patient); err != nil {
		return nil, err
	}
	return patient.Clone(), nil
}

// HandOn passes an animal to a bigger centre.
func (s *Service) HandOn(patientID, warden string) (*model.Patient, error) {
	if warden == "" {
		return nil, errs.New(errs.CodeNoWarden, "hand on of %s: nobody signed for it", patientID)
	}
	patient, err := s.store.Patient(patientID)
	if err != nil {
		return nil, err
	}
	if !patient.Open() {
		return nil, errs.New(errs.CodePatientClosed, "patient %s is %s", patient.ID, patient.State)
	}
	patient.State = model.PatientMoved
	if err := s.store.PutPatient(patient); err != nil {
		return nil, err
	}
	return patient.Clone(), nil
}

// Line is one line of the rescue room's ledger.
//
// The three columns that come out of the optional halves of a file are left empty
// for a file that has not grown them: an animal still being looked after has no
// release day, no release cell and nothing a post mortem found.
type Line struct {
	PatientID string `json:"patient_id"`
	// SpeciesCode is what the animal is.
	SpeciesCode string `json:"species_code"`
	// SpeciesName is what the list calls it.
	SpeciesName string `json:"species_name"`
	// GradeLabel is what the log calls how strictly it is protected.
	GradeLabel string `json:"grade_label"`
	// IntakeDay is the day of the season it came in.
	IntakeDay int `json:"intake_day"`
	// State is where it stands.
	State model.PatientState `json:"state"`
	// StateLabel is what the log calls that state.
	StateLabel string `json:"state_label"`
	// Condition is what was wrong with it.
	Condition string `json:"condition"`
	// OutcomeDay is the day its stay ended, 0 while the file is open.
	OutcomeDay int `json:"outcome_day"`
	// OutcomeCellID is the cell it was let go into, empty unless it was.
	OutcomeCellID string `json:"outcome_cell_id,omitempty"`
	// RingNo is the ring it was marked with, empty unless it was marked.
	RingNo string `json:"ring_no,omitempty"`
	// Cause is what a post mortem found, empty unless one was done.
	Cause string `json:"cause,omitempty"`
	// Warden is who closed the file, empty while it is open.
	Warden string `json:"warden,omitempty"`
	// DaysInCare is how many days the animal was looked after, counted to today
	// while the file is still open.
	DaysInCare int `json:"days_in_care"`
}

// Summary renders the line the way the ledger prints it.
func (l Line) Summary() string {
	switch {
	case l.OutcomeCellID != "":
		return fmt.Sprintf("%s %s %s 第%d天放归 %s", l.PatientID, l.SpeciesName,
			l.StateLabel, l.OutcomeDay, l.OutcomeCellID)
	case l.Cause != "":
		return fmt.Sprintf("%s %s %s 第%d天 %s", l.PatientID, l.SpeciesName,
			l.StateLabel, l.OutcomeDay, l.Cause)
	default:
		return fmt.Sprintf("%s %s %s 已治%d天", l.PatientID, l.SpeciesName,
			l.StateLabel, l.DaysInCare)
	}
}

// lineOf builds one line of the ledger out of a file.
//
// The optional halves are read only after they have been checked for, because a
// file that is still open carries neither of them.
func (s *Service) lineOf(patient *model.Patient) Line {
	line := Line{
		PatientID:   patient.ID,
		SpeciesCode: patient.SpeciesCode,
		IntakeDay:   patient.IntakeDay,
		State:       patient.State,
		StateLabel:  model.PatientStateLabel(patient.State),
		Condition:   patient.Condition,
	}
	if species, err := s.store.Species(patient.SpeciesCode); err == nil {
		line.SpeciesName = species.Name
		line.GradeLabel = model.GradeLabel(species.Grade)
	}

	if patient.Release != nil {
		line.OutcomeDay = patient.Release.Day
		line.OutcomeCellID = patient.Release.CellID
		line.RingNo = patient.Release.RingNo
		line.Warden = patient.Release.Warden
	}
	if patient.Necropsy != nil {
		line.OutcomeDay = patient.Necropsy.Day
		line.Cause = patient.Necropsy.Cause
		line.Warden = patient.Necropsy.Warden
	}

	last := line.OutcomeDay
	if last == 0 {
		last = s.store.Today()
	}
	if days := last - patient.IntakeDay; days > 0 {
		line.DaysInCare = days
	}
	return line
}

// Of returns the ledger line of one file.
func (s *Service) Of(patientID string) (Line, error) {
	patient, err := s.store.Patient(patientID)
	if err != nil {
		return Line{}, err
	}
	return s.lineOf(patient), nil
}

// Ledger returns the whole ledger, by identifier.
func (s *Service) Ledger(filter store.PatientFilter) []Line {
	patients := s.store.ListPatients(filter)
	out := make([]Line, 0, len(patients))
	for _, patient := range patients {
		out = append(out, s.lineOf(patient))
	}
	return out
}

// Released returns the ledger lines of the animals that went back out, by
// identifier.
func (s *Service) Released() []Line {
	return s.Ledger(store.PatientFilter{State: model.PatientReleased})
}

// RingRow is one animal that went out wearing a ring.
type RingRow struct {
	RingNo string `json:"ring_no"`
	// PatientID is the file it came off.
	PatientID string `json:"patient_id"`
	// SpeciesName is what the list calls the animal.
	SpeciesName string `json:"species_name"`
	// CellID is the cell it went out into.
	CellID string `json:"cell_id"`
	// Day is the day of the season it went out.
	Day int `json:"day"`
}

// Rings returns the rings the station has put out, by ring number.
func (s *Service) Rings() []RingRow {
	out := make([]RingRow, 0, 4)
	for _, line := range s.Released() {
		if line.RingNo == "" {
			continue
		}
		out = append(out, RingRow{
			RingNo:      line.RingNo,
			PatientID:   line.PatientID,
			SpeciesName: line.SpeciesName,
			CellID:      line.OutcomeCellID,
			Day:         line.OutcomeDay,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RingNo < out[j].RingNo })
	return out
}

// Totals is the whole rescue room in one line.
type Totals struct {
	// Patients is how many files the room has.
	Patients int `json:"patients"`
	// InCare is how many are still open.
	InCare int `json:"in_care"`
	// Released is how many animals went back out.
	Released int `json:"released"`
	// Died is how many did not make it.
	Died int `json:"died"`
	// Moved is how many went on to a bigger centre.
	Moved int `json:"moved"`
	// Ringed is how many went out wearing a ring.
	Ringed int `json:"ringed"`
	// CareDays is how many days of care the room has put in.
	CareDays int `json:"care_days"`
	// WatchedPatients is how many of the animals are ones we report on.
	WatchedPatients int `json:"watched_patients"`
}

// ReleasePercent returns how much of the closed work ended in a release, in whole
// percent.
func (t Totals) ReleasePercent() int {
	closed := t.Released + t.Died + t.Moved
	if closed == 0 {
		return 0
	}
	return t.Released * 100 / closed
}

// Totals adds the whole rescue room up.
func (s *Service) Totals() Totals {
	totals := Totals{}
	for _, line := range s.Ledger(store.PatientFilter{}) {
		totals.Patients++
		totals.CareDays += line.DaysInCare
		if line.RingNo != "" {
			totals.Ringed++
		}
		switch line.State {
		case model.PatientInCare:
			totals.InCare++
		case model.PatientReleased:
			totals.Released++
		case model.PatientDied:
			totals.Died++
		case model.PatientMoved:
			totals.Moved++
		}
		if species, err := s.store.Species(line.SpeciesCode); err == nil && species.Watched() {
			totals.WatchedPatients++
		}
	}
	return totals
}

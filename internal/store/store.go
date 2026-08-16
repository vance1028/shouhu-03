// Package store keeps the guard station's books in memory.
//
// Everything is handed out sorted by identifier and handed out as a copy, so a
// caller can never reach in and change the books behind the station's back.
package store

import (
	"sort"
	"sync"

	"shouhu/internal/errs"
	"shouhu/internal/model"
)

// Store is the guard station's books.
type Store struct {
	mu        sync.RWMutex
	cells     map[string]model.Cell
	species   map[string]model.Species
	cameras   map[string]model.Camera
	sightings map[string]model.Sighting
	patients  map[string]*model.Patient
	threats   map[string]model.Threat
	nextSight int
	nextCase  int
	nextTip   int
	// Today is the day of the season the station is on.
	today int
}

// New builds an empty set of books.
func New() *Store {
	return &Store{
		cells:     map[string]model.Cell{},
		species:   map[string]model.Species{},
		cameras:   map[string]model.Camera{},
		sightings: map[string]model.Sighting{},
		patients:  map[string]*model.Patient{},
		threats:   map[string]model.Threat{},
		today:     1,
	}
}

// Today returns the day of the season the station is on.
func (s *Store) Today() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.today
}

// SetToday moves the station on to a day of the season.
func (s *Store) SetToday(day int) error {
	if day <= 0 {
		return errs.New(errs.CodeBadRequest, "day %d is not on the calendar", day)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.today = day
	return nil
}

// PutCell puts one grid cell on the books.
func (s *Store) PutCell(cell model.Cell) error {
	if cell.ID == "" {
		return errs.New(errs.CodeBadRequest, "a cell needs an identifier")
	}
	if !model.KnownHabitat(cell.Habitat) {
		return errs.New(errs.CodeBadRequest, "cell %s: unknown habitat %q", cell.ID, cell.Habitat)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cells[cell.ID] = cell
	return nil
}

// Cell returns one grid cell.
func (s *Store) Cell(id string) (model.Cell, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cell, ok := s.cells[id]
	if !ok {
		return model.Cell{}, errs.New(errs.CodeCellNotFound, "cell %s is not in the reserve", id)
	}
	return cell, nil
}

// ListCells returns every grid cell, by identifier.
func (s *Store) ListCells() []model.Cell {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Cell, 0, len(s.cells))
	for _, cell := range s.cells {
		out = append(out, cell)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// CloseCell shuts a cell to releases, or opens it again.
func (s *Store) CloseCell(id string, closed bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cell, ok := s.cells[id]
	if !ok {
		return errs.New(errs.CodeCellNotFound, "cell %s is not in the reserve", id)
	}
	cell.Closed = closed
	s.cells[id] = cell
	return nil
}

// PutSpecies puts one species on the list.
func (s *Store) PutSpecies(species model.Species) error {
	if species.Code == "" {
		return errs.New(errs.CodeBadRequest, "a species needs a code")
	}
	if !model.KnownGrade(species.Grade) {
		return errs.New(errs.CodeBadRequest, "species %s: unknown grade %q", species.Code, species.Grade)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.species[species.Code] = species
	return nil
}

// Species returns one species off the list.
func (s *Store) Species(code string) (model.Species, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	species, ok := s.species[code]
	if !ok {
		return model.Species{}, errs.New(errs.CodeSpeciesNotFound, "species %s is not on the list", code)
	}
	return species, nil
}

// SpeciesFilter narrows a species listing.
type SpeciesFilter struct {
	Grade model.Grade
}

// ListSpecies returns the species on the list, by code.
func (s *Store) ListSpecies(filter SpeciesFilter) []model.Species {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Species, 0, len(s.species))
	for _, species := range s.species {
		if filter.Grade != "" && species.Grade != filter.Grade {
			continue
		}
		out = append(out, species)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// PutCamera puts one camera post on the books.
func (s *Store) PutCamera(camera model.Camera) error {
	if camera.ID == "" {
		return errs.New(errs.CodeBadRequest, "a camera needs an identifier")
	}
	if !model.KnownCameraState(camera.State) {
		return errs.New(errs.CodeBadRequest, "camera %s: unknown state %q", camera.ID, camera.State)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cells[camera.CellID]; !ok {
		return errs.New(errs.CodeCellNotFound, "camera %s hangs in cell %s, which is not in the reserve",
			camera.ID, camera.CellID)
	}
	s.cameras[camera.ID] = camera
	return nil
}

// Camera returns one camera post.
func (s *Store) Camera(id string) (model.Camera, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	camera, ok := s.cameras[id]
	if !ok {
		return model.Camera{}, errs.New(errs.CodeCameraNotFound, "camera %s was never set up", id)
	}
	return camera, nil
}

// CameraFilter narrows a camera listing.
type CameraFilter struct {
	CellID string
	State  model.CameraState
}

// ListCameras returns the camera posts, by identifier.
func (s *Store) ListCameras(filter CameraFilter) []model.Camera {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Camera, 0, len(s.cameras))
	for _, camera := range s.cameras {
		if filter.CellID != "" && camera.CellID != filter.CellID {
			continue
		}
		if filter.State != "" && camera.State != filter.State {
			continue
		}
		out = append(out, camera)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// SetCameraState moves a camera post to a state.
func (s *Store) SetCameraState(id string, state model.CameraState) error {
	if !model.KnownCameraState(state) {
		return errs.New(errs.CodeBadRequest, "unknown camera state %q", state)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	camera, ok := s.cameras[id]
	if !ok {
		return errs.New(errs.CodeCameraNotFound, "camera %s was never set up", id)
	}
	camera.State = state
	s.cameras[id] = camera
	return nil
}

// ServiceCamera writes back what a visit to a camera post found.
func (s *Store) ServiceCamera(id string, batteryPercent, cardPercent, day int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	camera, ok := s.cameras[id]
	if !ok {
		return errs.New(errs.CodeCameraNotFound, "camera %s was never set up", id)
	}
	camera.BatteryPercent = batteryPercent
	camera.CardPercent = cardPercent
	camera.LastCheckDay = day
	s.cameras[id] = camera
	return nil
}

// NextSightingID hands out the next frame identifier.
func (s *Store) NextSightingID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextSight++
	return sequence("S", s.nextSight, 4)
}

// PutSighting puts one frame on the books.
func (s *Store) PutSighting(sighting model.Sighting) error {
	if sighting.ID == "" {
		return errs.New(errs.CodeBadRequest, "a sighting needs an identifier")
	}
	if sighting.Hour < 0 || sighting.Hour > 23 {
		return errs.New(errs.CodeBadRequest, "sighting %s: hour %d is not on the clock",
			sighting.ID, sighting.Hour)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cameras[sighting.CameraID]; !ok {
		return errs.New(errs.CodeCameraNotFound, "sighting %s came off camera %s, which was never set up",
			sighting.ID, sighting.CameraID)
	}
	if sighting.SpeciesCode != "" {
		if _, ok := s.species[sighting.SpeciesCode]; !ok {
			return errs.New(errs.CodeSpeciesNotFound, "sighting %s names species %s, which is not on the list",
				sighting.ID, sighting.SpeciesCode)
		}
	}
	s.sightings[sighting.ID] = sighting
	return nil
}

// Sighting returns one frame.
func (s *Store) Sighting(id string) (model.Sighting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sighting, ok := s.sightings[id]
	if !ok {
		return model.Sighting{}, errs.New(errs.CodeSightingNotFound, "sighting %s was never filed", id)
	}
	return sighting, nil
}

// SightingFilter narrows a frame listing.
type SightingFilter struct {
	CameraID    string
	SpeciesCode string
	Day         int
	// Unnamed keeps only the frames nobody has named yet.
	Unnamed bool
	// Unreviewed keeps only the frames nobody has gone through yet.
	Unreviewed bool
}

// ListSightings returns the frames on the books, by identifier.
func (s *Store) ListSightings(filter SightingFilter) []model.Sighting {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Sighting, 0, len(s.sightings))
	for _, sighting := range s.sightings {
		if filter.CameraID != "" && sighting.CameraID != filter.CameraID {
			continue
		}
		if filter.SpeciesCode != "" && sighting.SpeciesCode != filter.SpeciesCode {
			continue
		}
		if filter.Day != 0 && sighting.Day != filter.Day {
			continue
		}
		if filter.Unnamed && sighting.Named() {
			continue
		}
		if filter.Unreviewed && sighting.Reviewed {
			continue
		}
		out = append(out, sighting)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// NameSighting writes a species onto a frame.
func (s *Store) NameSighting(id, speciesCode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sighting, ok := s.sightings[id]
	if !ok {
		return errs.New(errs.CodeSightingNotFound, "sighting %s was never filed", id)
	}
	if speciesCode != "" {
		if _, ok := s.species[speciesCode]; !ok {
			return errs.New(errs.CodeSpeciesNotFound, "species %s is not on the list", speciesCode)
		}
	}
	sighting.SpeciesCode = speciesCode
	s.sightings[id] = sighting
	return nil
}

// ReviewSighting marks a frame as gone through.
func (s *Store) ReviewSighting(id, note string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sighting, ok := s.sightings[id]
	if !ok {
		return errs.New(errs.CodeSightingNotFound, "sighting %s was never filed", id)
	}
	sighting.Reviewed = true
	if note != "" {
		sighting.Note = note
	}
	s.sightings[id] = sighting
	return nil
}

// NextPatientID hands out the next rescue room identifier.
func (s *Store) NextPatientID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextCase++
	return sequence("R", s.nextCase, 3)
}

// PutPatient puts one animal's file on the books.
func (s *Store) PutPatient(patient *model.Patient) error {
	if patient == nil || patient.ID == "" {
		return errs.New(errs.CodeBadRequest, "a patient needs an identifier")
	}
	if !model.KnownPatientState(patient.State) {
		return errs.New(errs.CodeBadRequest, "patient %s: unknown state %q", patient.ID, patient.State)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.species[patient.SpeciesCode]; !ok {
		return errs.New(errs.CodeSpeciesNotFound, "patient %s is a %s, which is not on the list",
			patient.ID, patient.SpeciesCode)
	}
	s.patients[patient.ID] = patient.Clone()
	return nil
}

// Patient returns one animal's file.
func (s *Store) Patient(id string) (*model.Patient, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	patient, ok := s.patients[id]
	if !ok {
		return nil, errs.New(errs.CodePatientNotFound, "patient %s was never taken in", id)
	}
	return patient.Clone(), nil
}

// PatientFilter narrows a rescue room listing.
type PatientFilter struct {
	SpeciesCode string
	State       model.PatientState
	// Open keeps only the files that are still open.
	Open bool
}

// ListPatients returns the rescue room's files, by identifier.
func (s *Store) ListPatients(filter PatientFilter) []*model.Patient {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*model.Patient, 0, len(s.patients))
	for _, patient := range s.patients {
		if filter.SpeciesCode != "" && patient.SpeciesCode != filter.SpeciesCode {
			continue
		}
		if filter.State != "" && patient.State != filter.State {
			continue
		}
		if filter.Open && !patient.Open() {
			continue
		}
		out = append(out, patient.Clone())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// NextThreatID hands out the next threat identifier.
func (s *Store) NextThreatID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextTip++
	return sequence("T", s.nextTip, 3)
}

// PutThreat puts one thing a warden found on the books.
func (s *Store) PutThreat(threat model.Threat) error {
	if threat.ID == "" {
		return errs.New(errs.CodeBadRequest, "a threat needs an identifier")
	}
	if !model.KnownThreat(threat.Kind) {
		return errs.New(errs.CodeBadRequest, "threat %s: unknown kind %q", threat.ID, threat.Kind)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cells[threat.CellID]; !ok {
		return errs.New(errs.CodeCellNotFound, "threat %s is in cell %s, which is not in the reserve",
			threat.ID, threat.CellID)
	}
	s.threats[threat.ID] = threat
	return nil
}

// Threat returns one thing a warden found.
func (s *Store) Threat(id string) (model.Threat, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	threat, ok := s.threats[id]
	if !ok {
		return model.Threat{}, errs.New(errs.CodeBadRequest, "threat %s was never logged", id)
	}
	return threat, nil
}

// ThreatFilter narrows a threat listing.
type ThreatFilter struct {
	CellID string
	Kind   model.ThreatKind
	// Standing keeps only the ones nobody has dealt with.
	Standing bool
}

// ListThreats returns the things the wardens found, by identifier.
func (s *Store) ListThreats(filter ThreatFilter) []model.Threat {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Threat, 0, len(s.threats))
	for _, threat := range s.threats {
		if filter.CellID != "" && threat.CellID != filter.CellID {
			continue
		}
		if filter.Kind != "" && threat.Kind != filter.Kind {
			continue
		}
		if filter.Standing && threat.Cleared {
			continue
		}
		out = append(out, threat)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ClearThreat marks a thing a warden found as dealt with.
func (s *Store) ClearThreat(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	threat, ok := s.threats[id]
	if !ok {
		return errs.New(errs.CodeBadRequest, "threat %s was never logged", id)
	}
	threat.Cleared = true
	s.threats[id] = threat
	return nil
}

// sequence renders a running number the way the books print it.
func sequence(prefix string, n, width int) string {
	digits := make([]byte, 0, width)
	for value := n; value > 0; value /= 10 {
		digits = append(digits, byte('0'+value%10))
	}
	for len(digits) < width {
		digits = append(digits, '0')
	}
	out := make([]byte, 0, len(prefix)+1+len(digits))
	out = append(out, prefix...)
	out = append(out, '-')
	for i := len(digits) - 1; i >= 0; i-- {
		out = append(out, digits[i])
	}
	return string(out)
}

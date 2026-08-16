// Package census counts what the camera posts have seen.
package census

import (
	"sort"

	"shouhu/internal/model"
	"shouhu/internal/store"
)

// Service counts the frames up.
type Service struct {
	store *store.Store
}

// New builds a census service.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// SpeciesRow is how often one species turned up.
type SpeciesRow struct {
	SpeciesCode string `json:"species_code"`
	// Name is what the list calls it.
	Name string `json:"name"`
	// Grade is how strictly it is protected.
	Grade model.Grade `json:"grade"`
	// GradeLabel is what the log calls that grade.
	GradeLabel string `json:"grade_label"`
	// Frames is how many frames name it.
	Frames int `json:"frames"`
	// Head is how many animals those frames add up to.
	Head int `json:"head"`
	// Cameras is how many posts caught it.
	Cameras int `json:"cameras"`
	// Cells is how many grid cells it turned up in.
	Cells int `json:"cells"`
	// FirstDay is the earliest day of the season it turned up, 0 when it has not.
	FirstDay int `json:"first_day"`
	// NightFrames is how many of its frames were filed after dark.
	NightFrames int `json:"night_frames"`
}

// Watched reports whether the species is one the station has to report on.
func (r SpeciesRow) Watched() bool {
	return r.Grade == model.GradeFirst || r.Grade == model.GradeSecond
}

// BySpecies counts the frames up per species, most strictly protected first then
// by code.
func (s *Service) BySpecies() []SpeciesRow {
	rows := map[string]*SpeciesRow{}
	cameras := map[string]map[string]bool{}
	cells := map[string]map[string]bool{}

	for _, species := range s.store.ListSpecies(store.SpeciesFilter{}) {
		rows[species.Code] = &SpeciesRow{
			SpeciesCode: species.Code,
			Name:        species.Name,
			Grade:       species.Grade,
			GradeLabel:  model.GradeLabel(species.Grade),
		}
		cameras[species.Code] = map[string]bool{}
		cells[species.Code] = map[string]bool{}
	}

	for _, sighting := range s.store.ListSightings(store.SightingFilter{}) {
		row, ok := rows[sighting.SpeciesCode]
		if !ok {
			continue
		}
		row.Frames++
		row.Head += sighting.Head
		if sighting.AtNight() {
			row.NightFrames++
		}
		if row.FirstDay == 0 || sighting.Day < row.FirstDay {
			row.FirstDay = sighting.Day
		}
		cameras[sighting.SpeciesCode][sighting.CameraID] = true
		if camera, err := s.store.Camera(sighting.CameraID); err == nil {
			cells[sighting.SpeciesCode][camera.CellID] = true
		}
	}

	out := make([]SpeciesRow, 0, len(rows))
	for code, row := range rows {
		row.Cameras = len(cameras[code])
		row.Cells = len(cells[code])
		out = append(out, *row)
	}
	sort.Slice(out, func(i, j int) bool {
		left, right := model.GradeRank(out[i].Grade), model.GradeRank(out[j].Grade)
		if left != right {
			return left > right
		}
		return out[i].SpeciesCode < out[j].SpeciesCode
	})
	return out
}

// GradeRow is how much of the census sits at one protection grade.
type GradeRow struct {
	Grade model.Grade `json:"grade"`
	// Label is what the log calls the grade.
	Label string `json:"label"`
	// Species is how many species of that grade turned up at least once.
	Species int `json:"species"`
	// Frames is how many frames name one of them.
	Frames int `json:"frames"`
	// Head is how many animals those frames add up to.
	Head int `json:"head"`
}

// ByGrade counts the census up per protection grade, most strictly protected
// first.
func (s *Service) ByGrade() []GradeRow {
	counts := map[model.Grade]*GradeRow{}
	for _, grade := range model.Grades() {
		counts[grade] = &GradeRow{Grade: grade, Label: model.GradeLabel(grade)}
	}
	for _, row := range s.BySpecies() {
		into, ok := counts[row.Grade]
		if !ok {
			continue
		}
		if row.Frames > 0 {
			into.Species++
		}
		into.Frames += row.Frames
		into.Head += row.Head
	}

	out := make([]GradeRow, 0, len(counts))
	for _, grade := range model.Grades() {
		out = append(out, *counts[grade])
	}
	return out
}

// CellRow is how much one grid cell has to show.
type CellRow struct {
	CellID string `json:"cell_id"`
	// Name is what the wardens call the cell.
	Name string `json:"name"`
	// HabitatLabel is what the log calls its habitat.
	HabitatLabel string `json:"habitat_label"`
	// Cameras is how many posts hang in it.
	Cameras int `json:"cameras"`
	// LiveCameras is how many of those are still filing frames.
	LiveCameras int `json:"live_cameras"`
	// Frames is how many frames came off them.
	Frames int `json:"frames"`
	// Species is how many species those frames name.
	Species int `json:"species"`
	// WatchedSpecies is how many of those are ones the station reports on.
	WatchedSpecies int `json:"watched_species"`
}

// ByCell counts the census up per grid cell, by identifier.
func (s *Service) ByCell() []CellRow {
	cells := s.store.ListCells()
	out := make([]CellRow, 0, len(cells))
	for _, cell := range cells {
		row := CellRow{
			CellID:       cell.ID,
			Name:         cell.Name,
			HabitatLabel: model.HabitatLabel(cell.Habitat),
		}
		seen := map[string]bool{}
		for _, camera := range s.store.ListCameras(store.CameraFilter{CellID: cell.ID}) {
			row.Cameras++
			if camera.Live() {
				row.LiveCameras++
			}
			for _, sighting := range s.store.ListSightings(store.SightingFilter{CameraID: camera.ID}) {
				row.Frames++
				if !sighting.Named() {
					continue
				}
				if seen[sighting.SpeciesCode] {
					continue
				}
				seen[sighting.SpeciesCode] = true
				row.Species++
				if species, err := s.store.Species(sighting.SpeciesCode); err == nil && species.Watched() {
					row.WatchedSpecies++
				}
			}
		}
		out = append(out, row)
	}
	return out
}

// HourRow is how many frames were filed in one hour of the day.
type HourRow struct {
	Hour int `json:"hour"`
	// Frames is how many frames were filed in that hour.
	Frames int `json:"frames"`
	// Head is how many animals those frames add up to.
	Head int `json:"head"`
	// Night reports whether that hour counts as after dark.
	Night bool `json:"night"`
}

// ByHour counts the frames up per hour of the day, hour 0 first.
func (s *Service) ByHour() []HourRow {
	rows := make([]HourRow, 24)
	for hour := range rows {
		rows[hour] = HourRow{Hour: hour, Night: hour >= 20 || hour < 5}
	}
	for _, sighting := range s.store.ListSightings(store.SightingFilter{}) {
		if sighting.Hour < 0 || sighting.Hour > 23 {
			continue
		}
		rows[sighting.Hour].Frames++
		rows[sighting.Hour].Head += sighting.Head
	}
	return rows
}

// Totals is the whole census in one line.
type Totals struct {
	// Species is how many species are on the list.
	Species int `json:"species"`
	// SeenSpecies is how many of them turned up at least once.
	SeenSpecies int `json:"seen_species"`
	// WatchedSeen is how many of the ones we report on turned up.
	WatchedSeen int `json:"watched_seen"`
	// Frames is how many frames are on the books.
	Frames int `json:"frames"`
	// NamedFrames is how many of them name a species.
	NamedFrames int `json:"named_frames"`
	// ReviewedFrames is how many of them a warden has gone through.
	ReviewedFrames int `json:"reviewed_frames"`
	// Head is how many animals the named frames add up to.
	Head int `json:"head"`
	// NightFrames is how many frames were filed after dark.
	NightFrames int `json:"night_frames"`
}

// NamedPercent returns how much of the census has been named, in whole percent.
func (t Totals) NamedPercent() int {
	if t.Frames == 0 {
		return 0
	}
	return t.NamedFrames * 100 / t.Frames
}

// ReviewedPercent returns how much of the census has been gone through, in whole
// percent.
func (t Totals) ReviewedPercent() int {
	if t.Frames == 0 {
		return 0
	}
	return t.ReviewedFrames * 100 / t.Frames
}

// Totals adds the whole census up.
func (s *Service) Totals() Totals {
	totals := Totals{Species: len(s.store.ListSpecies(store.SpeciesFilter{}))}
	for _, sighting := range s.store.ListSightings(store.SightingFilter{}) {
		totals.Frames++
		if sighting.Reviewed {
			totals.ReviewedFrames++
		}
		if sighting.AtNight() {
			totals.NightFrames++
		}
		if sighting.Named() {
			totals.NamedFrames++
			totals.Head += sighting.Head
		}
	}
	for _, row := range s.BySpecies() {
		if row.Frames == 0 {
			continue
		}
		totals.SeenSpecies++
		if row.Watched() {
			totals.WatchedSeen++
		}
	}
	return totals
}

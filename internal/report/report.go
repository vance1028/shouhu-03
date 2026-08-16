// Package report pulls the guard station's season together.
package report

import (
	"sort"

	"shouhu/internal/census"
	"shouhu/internal/grid"
	"shouhu/internal/model"
	"shouhu/internal/rescue"
	"shouhu/internal/store"
	"shouhu/internal/worklist"
)

// Service pulls the season together.
type Service struct {
	store    *store.Store
	grid     *grid.Service
	census   *census.Service
	rescue   *rescue.Service
	worklist *worklist.Service
}

// New builds a report service.
func New(st *store.Store, grids *grid.Service, censuses *census.Service,
	rescues *rescue.Service, worklists *worklist.Service) *Service {
	return &Service{store: st, grid: grids, census: censuses, rescue: rescues, worklist: worklists}
}

// Overview is the whole season in one line.
type Overview struct {
	// Day is the day of the season the station is on.
	Day int `json:"day"`
	// Cells is how many grid cells the reserve has.
	Cells int `json:"cells"`
	// ClosedCells is how many of them are shut to releases.
	ClosedCells int `json:"closed_cells"`
	// AreaHa is how large the reserve is, in hectares.
	AreaHa int `json:"area_ha"`
	// Cameras is how many camera posts were hung.
	Cameras int `json:"cameras"`
	// LiveCameras is how many are still filing frames.
	LiveCameras int `json:"live_cameras"`
	// UsableCameras is how many can be counted on for more frames.
	UsableCameras int `json:"usable_cameras"`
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
	// ReviewedFrames is how many a warden has gone through.
	ReviewedFrames int `json:"reviewed_frames"`
	// PendingFrames is how many are still waiting.
	PendingFrames int `json:"pending_frames"`
	// Head is how many animals the named frames add up to.
	Head int `json:"head"`
	// NightFrames is how many frames were filed after dark.
	NightFrames int `json:"night_frames"`
	// Patients is how many files the rescue room has.
	Patients int `json:"patients"`
	// InCare is how many are still open.
	InCare int `json:"in_care"`
	// Released is how many animals went back out.
	Released int `json:"released"`
	// Threats is how many things the wardens logged.
	Threats int `json:"threats"`
	// StandingThreats is how many nobody has dealt with.
	StandingThreats int `json:"standing_threats"`
	// ThreatWeight is what the standing ones add up to.
	ThreatWeight int `json:"threat_weight"`
}

// ReviewedPercent returns how much of the census has been gone through, in whole
// percent.
func (o Overview) ReviewedPercent() int {
	if o.Frames == 0 {
		return 0
	}
	return o.ReviewedFrames * 100 / o.Frames
}

// Overview pulls the whole season together.
func (s *Service) Overview() Overview {
	overview := Overview{Day: s.store.Today()}

	for _, cell := range s.store.ListCells() {
		overview.Cells++
		overview.AreaHa += cell.AreaHa
		if cell.Closed {
			overview.ClosedCells++
		}
	}
	for _, camera := range s.store.ListCameras(store.CameraFilter{}) {
		overview.Cameras++
		if camera.Live() {
			overview.LiveCameras++
		}
		if camera.Usable() {
			overview.UsableCameras++
		}
	}

	totals := s.census.Totals()
	overview.Species = totals.Species
	overview.SeenSpecies = totals.SeenSpecies
	overview.WatchedSeen = totals.WatchedSeen
	overview.Frames = totals.Frames
	overview.NamedFrames = totals.NamedFrames
	overview.ReviewedFrames = totals.ReviewedFrames
	overview.PendingFrames = totals.Frames - totals.ReviewedFrames
	overview.Head = totals.Head
	overview.NightFrames = totals.NightFrames

	room := s.rescue.Totals()
	overview.Patients = room.Patients
	overview.InCare = room.InCare
	overview.Released = room.Released

	for _, threat := range s.store.ListThreats(store.ThreatFilter{}) {
		overview.Threats++
		if threat.Cleared {
			continue
		}
		overview.StandingThreats++
		overview.ThreatWeight += model.ThreatWeight(threat.Kind)
	}
	return overview
}

// ThreatRow is how much pressure one grid cell is under.
type ThreatRow struct {
	CellID string `json:"cell_id"`
	// Name is what the wardens call the cell.
	Name string `json:"name"`
	// HabitatLabel is what the log calls its habitat.
	HabitatLabel string `json:"habitat_label"`
	// Threats is how many things were logged in it.
	Threats int `json:"threats"`
	// Standing is how many nobody has dealt with.
	Standing int `json:"standing"`
	// Weight is what the standing ones add up to.
	Weight int `json:"weight"`
	// WorstKind is the heaviest standing threat, empty when there is none.
	WorstKind model.ThreatKind `json:"worst_kind,omitempty"`
	// WorstLabel is what the log calls that threat.
	WorstLabel string `json:"worst_label,omitempty"`
}

// Threats works out the pressure on every grid cell, heaviest first then by
// identifier.
func (s *Service) Threats() []ThreatRow {
	rows := map[string]*ThreatRow{}
	for _, cell := range s.store.ListCells() {
		rows[cell.ID] = &ThreatRow{
			CellID:       cell.ID,
			Name:         cell.Name,
			HabitatLabel: model.HabitatLabel(cell.Habitat),
		}
	}
	for _, threat := range s.store.ListThreats(store.ThreatFilter{}) {
		row, ok := rows[threat.CellID]
		if !ok {
			continue
		}
		row.Threats++
		if threat.Cleared {
			continue
		}
		row.Standing++
		weight := model.ThreatWeight(threat.Kind)
		row.Weight += weight
		if row.WorstKind == "" || weight > model.ThreatWeight(row.WorstKind) {
			row.WorstKind = threat.Kind
			row.WorstLabel = model.ThreatLabel(threat.Kind)
		}
	}

	out := make([]ThreatRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, *row)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Weight != out[j].Weight {
			return out[i].Weight > out[j].Weight
		}
		return out[i].CellID < out[j].CellID
	})
	return out
}

// ThreatKindRow is how often one kind of threat was logged.
type ThreatKindRow struct {
	Kind model.ThreatKind `json:"kind"`
	// Label is what the log calls it.
	Label string `json:"label"`
	// Logged is how many were logged.
	Logged int `json:"logged"`
	// Standing is how many nobody has dealt with.
	Standing int `json:"standing"`
	// Weight is what the standing ones add up to.
	Weight int `json:"weight"`
}

// ThreatKinds counts the threats up per kind, heaviest kind first.
func (s *Service) ThreatKinds() []ThreatKindRow {
	kinds := []model.ThreatKind{
		model.ThreatSnare, model.ThreatLogging, model.ThreatGrazing,
		model.ThreatInvasive, model.ThreatRubbish,
	}
	rows := make([]ThreatKindRow, 0, len(kinds))
	for _, kind := range kinds {
		row := ThreatKindRow{Kind: kind, Label: model.ThreatLabel(kind)}
		for _, threat := range s.store.ListThreats(store.ThreatFilter{Kind: kind}) {
			row.Logged++
			if threat.Cleared {
				continue
			}
			row.Standing++
			row.Weight += model.ThreatWeight(kind)
		}
		rows = append(rows, row)
	}
	return rows
}

// Species hands on the census per species.
func (s *Service) Species() []census.SpeciesRow {
	return s.census.BySpecies()
}

// Grades hands on the census per protection grade.
func (s *Service) Grades() []census.GradeRow {
	return s.census.ByGrade()
}

// Cells hands on the census per grid cell.
func (s *Service) Cells() []census.CellRow {
	return s.census.ByCell()
}

// Hours hands on the census per hour of the day.
func (s *Service) Hours() []census.HourRow {
	return s.census.ByHour()
}

// Bands hands on the reserve per band of the map legend.
func (s *Service) Bands() []grid.BandRow {
	return s.grid.Bands()
}

// Placements hands on where every grid cell sits.
func (s *Service) Placements() []grid.Placement {
	return s.grid.All()
}

// Ledger hands on the rescue room's ledger.
func (s *Service) Ledger() []rescue.Line {
	return s.rescue.Ledger(store.PatientFilter{})
}

// Rings hands on the rings the station has put out.
func (s *Service) Rings() []rescue.RingRow {
	return s.rescue.Rings()
}

// Room hands on the rescue room's totals.
func (s *Service) Room() rescue.Totals {
	return s.rescue.Totals()
}

// Pending hands on the frames a warden still has to go through.
func (s *Service) Pending() []worklist.Item {
	return s.worklist.Pending()
}

// PendingByCell hands on the worklist per grid cell.
func (s *Service) PendingByCell() []worklist.CellRow {
	return s.worklist.ByCell()
}

// Watch is one species the station has to report on.
type Watch struct {
	SpeciesCode string `json:"species_code"`
	// Name is what the list calls it.
	Name string `json:"name"`
	// GradeLabel is what the log calls how strictly it is protected.
	GradeLabel string `json:"grade_label"`
	// Frames is how many frames name it.
	Frames int `json:"frames"`
	// Cells is how many grid cells it turned up in.
	Cells int `json:"cells"`
	// FirstDay is the earliest day of the season it turned up.
	FirstDay int `json:"first_day"`
	// Patients is how many of them the rescue room took in.
	Patients int `json:"patients"`
	// Released is how many of those went back out.
	Released int `json:"released"`
}

// Watchlist pulls together what the station has to report on, most strictly
// protected first then by code.
func (s *Service) Watchlist() []Watch {
	out := make([]Watch, 0, 4)
	for _, row := range s.census.BySpecies() {
		if !row.Watched() {
			continue
		}
		watch := Watch{
			SpeciesCode: row.SpeciesCode,
			Name:        row.Name,
			GradeLabel:  row.GradeLabel,
			Frames:      row.Frames,
			Cells:       row.Cells,
			FirstDay:    row.FirstDay,
		}
		for _, line := range s.rescue.Ledger(store.PatientFilter{SpeciesCode: row.SpeciesCode}) {
			watch.Patients++
			if line.State == model.PatientReleased {
				watch.Released++
			}
		}
		out = append(out, watch)
	}
	return out
}

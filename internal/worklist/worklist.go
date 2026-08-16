// Package worklist walks the frames a warden still has to go through.
//
// Going through one frame can put more frames on the list: naming a strictly
// protected animal calls for a cross check of the neighbouring posts in the same
// hour. The walk therefore has to keep going while the list is still growing,
// which a range over the list cannot do — range settles on the length it started
// with and never looks at anything appended after that.
package worklist

import (
	"sort"

	"shouhu/internal/errs"
	"shouhu/internal/grid"
	"shouhu/internal/model"
	"shouhu/internal/store"
)

// Service walks the list.
type Service struct {
	store *store.Store
	grid  *grid.Service
}

// New builds a worklist service.
func New(st *store.Store, grids *grid.Service) *Service {
	return &Service{store: st, grid: grids}
}

// Item is one frame on the list.
type Item struct {
	SightingID string `json:"sighting_id"`
	// CameraID is the post the frame came off.
	CameraID string `json:"camera_id"`
	// CellID is the grid cell that post hangs in.
	CellID string `json:"cell_id"`
	// SpeciesCode is what is named on it, empty while nobody has named it.
	SpeciesCode string `json:"species_code,omitempty"`
	// Day is the day of the season it was filed.
	Day int `json:"day"`
	// Hour is the hour of that day.
	Hour int `json:"hour"`
	// Reason says why the frame is on the list.
	Reason string `json:"reason"`
}

// Pending builds the list of frames a warden still has to go through, by frame
// identifier.
func (s *Service) Pending() []Item {
	sightings := s.store.ListSightings(store.SightingFilter{Unreviewed: true})
	out := make([]Item, 0, len(sightings))
	for _, sighting := range sightings {
		reason := "待复核"
		if !sighting.Named() {
			reason = "待鉴定"
		}
		out = append(out, s.itemOf(sighting, reason))
	}
	return out
}

// Ready builds the list a walk starts from: the frames that are waiting and
// already carry a species, because those are the ones a warden can sign off.
//
// The frames nobody has named yet are not on it. They are brought in by the cross
// checks the walk itself puts on the list.
func (s *Service) Ready() []Item {
	sightings := s.store.ListSightings(store.SightingFilter{Unreviewed: true})
	out := make([]Item, 0, len(sightings))
	for _, sighting := range sightings {
		if !sighting.Named() {
			continue
		}
		out = append(out, s.itemOf(sighting, "待复核"))
	}
	return out
}

// itemOf builds one item off a frame.
func (s *Service) itemOf(sighting model.Sighting, reason string) Item {
	item := Item{
		SightingID:  sighting.ID,
		CameraID:    sighting.CameraID,
		SpeciesCode: sighting.SpeciesCode,
		Day:         sighting.Day,
		Hour:        sighting.Hour,
		Reason:      reason,
	}
	if camera, err := s.store.Camera(sighting.CameraID); err == nil {
		item.CellID = camera.CellID
	}
	return item
}

// Walked is one frame the walk went through.
type Walked struct {
	SightingID string `json:"sighting_id"`
	// Reason says why the frame was on the list.
	Reason string `json:"reason"`
	// SpeciesCode is what was named on it.
	SpeciesCode string `json:"species_code,omitempty"`
	// AddedFollowUps is how many cross checks going through it put on the list.
	AddedFollowUps int `json:"added_follow_ups"`
}

// Round is what one walk of the list did.
type Round struct {
	// Warden is who walked it.
	Warden string `json:"warden"`
	// Walked lists the frames the walk went through, in the order it did.
	Walked []Walked `json:"walked"`
	// Started is how many frames were on the list when the walk began.
	Started int `json:"started"`
	// Reviewed is how many frames the walk marked as gone through.
	Reviewed int `json:"reviewed"`
	// FollowUps is how many cross checks the walk put on the list.
	FollowUps int `json:"follow_ups"`
	// Left is how many frames are still waiting when the walk is over.
	Left int `json:"left"`
}

// Complete reports whether the walk left nothing behind.
func (r Round) Complete() bool {
	return r.Left == 0
}

// Walk goes through every frame on the list, including the cross checks that going
// through the earlier ones put there.
//
// The list is walked by index rather than by range, because the body appends to
// the very list it is walking and those additions have to be walked too.
func (s *Service) Walk(warden string) (Round, error) {
	if warden == "" {
		return Round{}, errs.New(errs.CodeNoWarden, "walk: nobody signed for it")
	}

	list := s.Ready()
	round := Round{
		Warden:  warden,
		Walked:  make([]Walked, 0, len(list)),
		Started: len(list),
	}
	queued := map[string]bool{}
	for _, item := range list {
		queued[item.SightingID] = true
	}

	for i := 0; i < len(list); i++ {
		item := list[i]
		if err := s.store.ReviewSighting(item.SightingID, item.Reason); err != nil {
			return round, err
		}
		round.Reviewed++

		extra := s.followUps(item, queued)
		list = append(list, extra...)
		round.FollowUps += len(extra)
		round.Walked = append(round.Walked, Walked{
			SightingID:     item.SightingID,
			Reason:         item.Reason,
			SpeciesCode:    item.SpeciesCode,
			AddedFollowUps: len(extra),
		})
	}

	round.Left = len(s.store.ListSightings(store.SightingFilter{Unreviewed: true}))
	return round, nil
}

// followUps works out the cross checks that going through one frame calls for.
//
// A frame that names a strictly protected animal calls for the frames of its own
// cell and of the cells that touch it, filed on the same day and in the same hour
// and still unnamed, to be brought in and named. Anything already on the list is
// left alone, so the walk cannot go round in circles.
func (s *Service) followUps(item Item, queued map[string]bool) []Item {
	if item.SpeciesCode == "" || item.CellID == "" {
		return nil
	}
	species, err := s.store.Species(item.SpeciesCode)
	if err != nil || !species.Watched() {
		return nil
	}
	neighbours, err := s.grid.Neighbours(item.CellID)
	if err != nil {
		return nil
	}

	out := make([]Item, 0, 4)
	for _, cellID := range append([]string{item.CellID}, neighbours...) {
		for _, camera := range s.store.ListCameras(store.CameraFilter{CellID: cellID}) {
			for _, sighting := range s.store.ListSightings(store.SightingFilter{
				CameraID:   camera.ID,
				Unnamed:    true,
				Unreviewed: true,
			}) {
				if sighting.Hour != item.Hour || sighting.Day != item.Day {
					continue
				}
				if queued[sighting.ID] {
					continue
				}
				queued[sighting.ID] = true
				out = append(out, s.itemOf(sighting, "邻格交叉核对"))
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SightingID < out[j].SightingID })
	return out
}

// CellRow is how much of the list belongs to one grid cell.
type CellRow struct {
	CellID string `json:"cell_id"`
	// Items is how many frames of that cell are waiting.
	Items int `json:"items"`
	// Unnamed is how many of them nobody has named.
	Unnamed int `json:"unnamed"`
}

// ByCell counts the list up per grid cell, by identifier.
func (s *Service) ByCell() []CellRow {
	counts := map[string]*CellRow{}
	for _, item := range s.Pending() {
		row, ok := counts[item.CellID]
		if !ok {
			row = &CellRow{CellID: item.CellID}
			counts[item.CellID] = row
		}
		row.Items++
		if item.SpeciesCode == "" {
			row.Unnamed++
		}
	}
	out := make([]CellRow, 0, len(counts))
	for _, row := range counts {
		out = append(out, *row)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CellID < out[j].CellID })
	return out
}

package api

import (
	"fmt"

	"shouhu/internal/model"
)

// CellView is one grid cell the way the API hands it out.
type CellView struct {
	ID string `json:"id"`
	// Name is what the wardens call the cell.
	Name string `json:"name"`
	// EastingM is how far east of the centre stake it sits.
	EastingM int `json:"easting_m"`
	// NorthingM is how far north of the stake it sits.
	NorthingM int `json:"northing_m"`
	// OffsetLabel is the offset the way the log prints it.
	OffsetLabel string `json:"offset_label"`
	// Habitat is what the cell mostly is.
	Habitat model.Habitat `json:"habitat"`
	// HabitatLabel is what the log calls that habitat.
	HabitatLabel string `json:"habitat_label"`
	// AreaHa is how large the cell is.
	AreaHa int `json:"area_ha"`
	// Closed reports whether it is shut to releases.
	Closed bool `json:"closed"`
}

// cellView renders one grid cell.
func cellView(cell model.Cell) CellView {
	return CellView{
		ID:           cell.ID,
		Name:         cell.Name,
		EastingM:     cell.EastingM,
		NorthingM:    cell.NorthingM,
		OffsetLabel:  cell.OffsetLabel(),
		Habitat:      cell.Habitat,
		HabitatLabel: model.HabitatLabel(cell.Habitat),
		AreaHa:       cell.AreaHa,
		Closed:       cell.Closed,
	}
}

// SpeciesView is one species the way the API hands it out.
type SpeciesView struct {
	Code string `json:"code"`
	// Name is what the list calls it.
	Name string `json:"name"`
	// Grade is how strictly it is protected.
	Grade model.Grade `json:"grade"`
	// GradeLabel is what the log calls that grade.
	GradeLabel string `json:"grade_label"`
	// Nocturnal reports whether it moves mostly at night.
	Nocturnal bool `json:"nocturnal"`
	// Watched reports whether the station has to report on it.
	Watched bool `json:"watched"`
}

// speciesView renders one species.
func speciesView(species model.Species) SpeciesView {
	return SpeciesView{
		Code:       species.Code,
		Name:       species.Name,
		Grade:      species.Grade,
		GradeLabel: model.GradeLabel(species.Grade),
		Nocturnal:  species.Nocturnal,
		Watched:    species.Watched(),
	}
}

// CameraView is one camera post the way the API hands it out.
type CameraView struct {
	ID string `json:"id"`
	// Name is what the wardens call the post.
	Name string `json:"name"`
	// CellID is the grid cell it hangs in.
	CellID string `json:"cell_id"`
	// Kind is the make of the post.
	Kind string `json:"kind"`
	// BatteryPercent is how much charge is left.
	BatteryPercent int `json:"battery_percent"`
	// CardPercent is how full the card is.
	CardPercent int `json:"card_percent"`
	// State is where the post stands.
	State model.CameraState `json:"state"`
	// StateLabel is what the log calls that state.
	StateLabel string `json:"state_label"`
	// LastCheckDay is the day it was last visited.
	LastCheckDay int `json:"last_check_day"`
	// Live reports whether it is out there filing frames.
	Live bool `json:"live"`
	// BatteryLow reports whether the charge has run below the floor.
	BatteryLow bool `json:"battery_low"`
	// CardFull reports whether the card has run past its ceiling.
	CardFull bool `json:"card_full"`
	// Usable reports whether it can be counted on for more frames.
	Usable bool `json:"usable"`
	// Health is the post the way the log prints it.
	Health string `json:"health"`
}

// cameraView renders one camera post.
func cameraView(camera model.Camera) CameraView {
	return CameraView{
		ID:             camera.ID,
		Name:           camera.Name,
		CellID:         camera.CellID,
		Kind:           camera.Kind,
		BatteryPercent: camera.BatteryPercent,
		CardPercent:    camera.CardPercent,
		State:          camera.State,
		StateLabel:     model.CameraStateLabel(camera.State),
		LastCheckDay:   camera.LastCheckDay,
		Live:           camera.Live(),
		BatteryLow:     camera.BatteryLow(),
		CardFull:       camera.CardFull(),
		Usable:         camera.Usable(),
		Health: fmt.Sprintf("电%d%% 卡%d%% %s",
			camera.BatteryPercent, camera.CardPercent, model.CameraStateLabel(camera.State)),
	}
}

// SightingView is one frame the way the API hands it out.
type SightingView struct {
	ID string `json:"id"`
	// CameraID is the post that filed it.
	CameraID string `json:"camera_id"`
	// CellID is the grid cell that post hangs in.
	CellID string `json:"cell_id"`
	// SpeciesCode is what is named on it, empty while nobody has named it.
	SpeciesCode string `json:"species_code,omitempty"`
	// SpeciesName is what the list calls that species.
	SpeciesName string `json:"species_name,omitempty"`
	// GradeLabel is what the log calls how strictly it is protected.
	GradeLabel string `json:"grade_label,omitempty"`
	// Day is the day of the season it was filed.
	Day int `json:"day"`
	// Hour is the hour of that day.
	Hour int `json:"hour"`
	// Head is how many animals are on it.
	Head int `json:"head"`
	// Reviewed reports whether a warden has gone through it.
	Reviewed bool `json:"reviewed"`
	// Named reports whether somebody has said what is on it.
	Named bool `json:"named"`
	// AtNight reports whether it was filed after dark.
	AtNight bool `json:"at_night"`
	// Note is whatever the warden wrote on it.
	Note string `json:"note,omitempty"`
	// Stamp is the frame the way the log prints it.
	Stamp string `json:"stamp"`
}

// sightingView renders one frame.
func (s *Server) sightingView(sighting model.Sighting) SightingView {
	view := SightingView{
		ID:          sighting.ID,
		CameraID:    sighting.CameraID,
		SpeciesCode: sighting.SpeciesCode,
		Day:         sighting.Day,
		Hour:        sighting.Hour,
		Head:        sighting.Head,
		Reviewed:    sighting.Reviewed,
		Named:       sighting.Named(),
		AtNight:     sighting.AtNight(),
		Note:        sighting.Note,
		Stamp:       fmt.Sprintf("第%d天 %02d:00", sighting.Day, sighting.Hour),
	}
	if camera, err := s.deps.Store.Camera(sighting.CameraID); err == nil {
		view.CellID = camera.CellID
	}
	if sighting.Named() {
		if species, err := s.deps.Store.Species(sighting.SpeciesCode); err == nil {
			view.SpeciesName = species.Name
			view.GradeLabel = model.GradeLabel(species.Grade)
		}
	}
	return view
}

// ThreatView is one thing a warden found the way the API hands it out.
type ThreatView struct {
	ID string `json:"id"`
	// CellID is the grid cell it was found in.
	CellID string `json:"cell_id"`
	// Kind is what it is.
	Kind model.ThreatKind `json:"kind"`
	// KindLabel is what the log calls it.
	KindLabel string `json:"kind_label"`
	// Day is the day of the season it was found.
	Day int `json:"day"`
	// Cleared reports whether it has been dealt with.
	Cleared bool `json:"cleared"`
	// Weight is how heavily it counts against the cell.
	Weight int `json:"weight"`
	// Warden is who found it.
	Warden string `json:"warden"`
}

// threatView renders one thing a warden found.
func threatView(threat model.Threat) ThreatView {
	return ThreatView{
		ID:        threat.ID,
		CellID:    threat.CellID,
		Kind:      threat.Kind,
		KindLabel: model.ThreatLabel(threat.Kind),
		Day:       threat.Day,
		Cleared:   threat.Cleared,
		Weight:    model.ThreatWeight(threat.Kind),
		Warden:    threat.Warden,
	}
}

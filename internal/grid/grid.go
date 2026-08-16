// Package grid puts the reserve's grid cells onto the bands of the map legend.
//
// Offsets are measured from the centre stake, so a cell west of the stake or
// south of it has a negative offset. Go's % keeps the sign of its left operand,
// which means the remainder of a negative offset is negative too; a remainder
// used as an index into the legend therefore has to be brought back into range
// first.
package grid

import (
	"fmt"
	"sort"

	"shouhu/internal/errs"
	"shouhu/internal/model"
	"shouhu/internal/store"
)

// bandNames is what the legend calls each band, one per band of the legend.
var bandNames = []string{
	"核心区",
	"缓冲一带",
	"缓冲二带",
	"缓冲三带",
	"外围一带",
	"外围二带",
	"外围三带",
	"边界带",
}

// BandNames returns what the legend calls each band, in order.
func BandNames() []string {
	out := make([]string, len(bandNames))
	copy(out, bandNames)
	return out
}

// BandOf works out which band of the legend an offset falls in.
//
// The offset is divided by the width of a band and the remainder taken over the
// number of bands. A negative offset gives a negative remainder, so the result is
// brought back into 0..BandCount-1 before it is handed out: it is used straight
// away as an index into the legend.
func BandOf(offsetM int) int {
	band := (offsetM / model.BandStep) % model.BandCount
	if band < 0 {
		band += model.BandCount
	}
	return band
}

// BandName returns what the legend calls the band an offset falls in.
func BandName(offsetM int) string {
	return bandNames[BandOf(offsetM)]
}

// Ring works out how far out from the stake an offset sits, counted in bands and
// never negative.
func Ring(offsetM int) int {
	if offsetM < 0 {
		offsetM = -offsetM
	}
	return offsetM / model.BandStep
}

// Service works out where things sit on the map.
type Service struct {
	store *store.Store
}

// New builds a grid service.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// Placement is where one grid cell sits on the map.
type Placement struct {
	CellID string `json:"cell_id"`
	// Name is what the wardens call the cell.
	Name string `json:"name"`
	// EastingM is how far east of the stake it sits.
	EastingM int `json:"easting_m"`
	// NorthingM is how far north of the stake it sits.
	NorthingM int `json:"northing_m"`
	// EastBand is the band of the legend its easting falls in.
	EastBand int `json:"east_band"`
	// EastBandName is what the legend calls that band.
	EastBandName string `json:"east_band_name"`
	// NorthBand is the band its northing falls in.
	NorthBand int `json:"north_band"`
	// NorthBandName is what the legend calls that band.
	NorthBandName string `json:"north_band_name"`
	// Ring is how far out from the stake the cell sits, in bands.
	Ring int `json:"ring"`
	// HabitatLabel is what the log calls the cell's habitat.
	HabitatLabel string `json:"habitat_label"`
}

// Of works out where one grid cell sits.
func (s *Service) Of(cellID string) (Placement, error) {
	cell, err := s.store.Cell(cellID)
	if err != nil {
		return Placement{}, err
	}
	return placementOf(cell), nil
}

// placementOf works out where a cell sits.
func placementOf(cell model.Cell) Placement {
	east := BandOf(cell.EastingM)
	north := BandOf(cell.NorthingM)
	ring := Ring(cell.EastingM)
	if other := Ring(cell.NorthingM); other > ring {
		ring = other
	}
	return Placement{
		CellID:        cell.ID,
		Name:          cell.Name,
		EastingM:      cell.EastingM,
		NorthingM:     cell.NorthingM,
		EastBand:      east,
		EastBandName:  bandNames[east],
		NorthBand:     north,
		NorthBandName: bandNames[north],
		Ring:          ring,
		HabitatLabel:  model.HabitatLabel(cell.Habitat),
	}
}

// All works out where every grid cell sits, by identifier.
func (s *Service) All() []Placement {
	cells := s.store.ListCells()
	out := make([]Placement, 0, len(cells))
	for _, cell := range cells {
		out = append(out, placementOf(cell))
	}
	return out
}

// BandRow is how much of the reserve sits in one band of the legend.
type BandRow struct {
	Band int `json:"band"`
	// Name is what the legend calls the band.
	Name string `json:"name"`
	// Cells is how many cells fall in it by easting.
	Cells int `json:"cells"`
	// AreaHa is how large those cells are together, in hectares.
	AreaHa int `json:"area_ha"`
	// Cameras is how many camera posts hang in them.
	Cameras int `json:"cameras"`
}

// Bands counts the reserve up per band of the legend, in legend order.
func (s *Service) Bands() []BandRow {
	rows := make([]BandRow, len(bandNames))
	for i, name := range bandNames {
		rows[i] = BandRow{Band: i, Name: name}
	}
	for _, cell := range s.store.ListCells() {
		band := BandOf(cell.EastingM)
		rows[band].Cells++
		rows[band].AreaHa += cell.AreaHa
		rows[band].Cameras += len(s.store.ListCameras(store.CameraFilter{CellID: cell.ID}))
	}
	return rows
}

// Reach is how far apart two cells may sit and still count as touching, in
// metres.
const Reach = 2 * model.BandStep

// Neighbours returns the cells that touch a cell, by identifier.
//
// Two cells touch when both their offsets are within Reach of each other and they
// are not the same cell.
func (s *Service) Neighbours(cellID string) ([]string, error) {
	cell, err := s.store.Cell(cellID)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, 4)
	for _, other := range s.store.ListCells() {
		if other.ID == cell.ID {
			continue
		}
		if abs(other.EastingM-cell.EastingM) > Reach {
			continue
		}
		if abs(other.NorthingM-cell.NorthingM) > Reach {
			continue
		}
		out = append(out, other.ID)
	}
	sort.Strings(out)
	return out, nil
}

// Label renders a cell's place on the map the way the log prints it.
func (s *Service) Label(cellID string) (string, error) {
	placement, err := s.Of(cellID)
	if err != nil {
		return "", errs.Wrap(errs.CodeOf(err), err, "label of cell %s", cellID)
	}
	return fmt.Sprintf("%s %s（东%s 北%s 第%d环）",
		placement.CellID, placement.Name,
		placement.EastBandName, placement.NorthBandName, placement.Ring), nil
}

// abs returns the size of n without its sign.
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

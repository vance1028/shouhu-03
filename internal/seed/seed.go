// Package seed loads the demo data set of one season at the guard station.
package seed

import (
	"shouhu/internal/errs"
	"shouhu/internal/model"
	"shouhu/internal/store"
)

// Today is the day of the season the demo data set stands on.
const Today = 30

// Warden is the warden the demo data set is signed to.
const Warden = "护林员甲"

// The parts of the demo data set the tests name.
const (
	// CentreCellID is the cell the centre stake stands in.
	CentreCellID = "G-01"
	// WestCellID is a cell west of the stake, so its easting is negative.
	WestCellID = "G-05"
	// SouthCellID is a cell south of the stake, so its northing is negative.
	SouthCellID = "G-06"
	// ClosedCellID is a cell shut to releases.
	ClosedCellID = "G-07"
	// FlatCameraID is a post whose batteries have run down.
	FlatCameraID = "C-04"
	// StolenCameraID is a post that was taken off its tree.
	StolenCameraID = "C-06"
	// FullCameraID is a post whose card has no room left.
	FullCameraID = "C-07"
	// PulledCameraID is a post the wardens took in on purpose.
	PulledCameraID = "C-08"
	// FirstGradeSpecies is a species protected at the first national grade.
	FirstGradeSpecies = "SP-001"
	// SecondGradeSpecies is one protected at the second grade.
	SecondGradeSpecies = "SP-003"
	// CommonSpecies is one that is not specially protected.
	CommonSpecies = "SP-006"
	// InCarePatientID is an animal still being looked after.
	InCarePatientID = "R-001"
	// ReleasedPatientID is one that went back out.
	ReleasedPatientID = "R-002"
	// DiedPatientID is one that did not make it.
	DiedPatientID = "R-003"
)

// cells is the reserve's grid.
//
// The offsets are measured from the centre stake, so the cells west of it and
// south of it carry negative offsets.
func cells() []model.Cell {
	return []model.Cell{
		{ID: CentreCellID, Name: "核心林窗", EastingM: 0, NorthingM: 0,
			Habitat: model.HabitatForest, AreaHa: 240},
		{ID: "G-02", Name: "东坡云杉", EastingM: 700, NorthingM: 300,
			Habitat: model.HabitatForest, AreaHa: 180},
		{ID: "G-03", Name: "北岸苇滩", EastingM: 400, NorthingM: 1600,
			Habitat: model.HabitatWetland, AreaHa: 320},
		{ID: "G-04", Name: "东北草甸", EastingM: 1200, NorthingM: 2100,
			Habitat: model.HabitatMeadow, AreaHa: 260},
		{ID: WestCellID, Name: "西沟冷杉", EastingM: -600, NorthingM: 200,
			Habitat: model.HabitatForest, AreaHa: 210},
		{ID: SouthCellID, Name: "南麓灌丛", EastingM: 300, NorthingM: -900,
			Habitat: model.HabitatMeadow, AreaHa: 150},
		{ID: ClosedCellID, Name: "西南裸岩", EastingM: -1400, NorthingM: -1800,
			Habitat: model.HabitatScree, AreaHa: 90, Closed: true},
	}
}

// species is the reserve's list.
func species() []model.Species {
	return []model.Species{
		{Code: FirstGradeSpecies, Name: "雪豹", Grade: model.GradeFirst, Nocturnal: true},
		{Code: "SP-002", Name: "黑颈鹤", Grade: model.GradeFirst},
		{Code: SecondGradeSpecies, Name: "马麝", Grade: model.GradeSecond, Nocturnal: true},
		{Code: "SP-004", Name: "藏雪鸡", Grade: model.GradeSecond},
		{Code: "SP-005", Name: "赤狐", Grade: model.GradeLocal, Nocturnal: true},
		{Code: CommonSpecies, Name: "岩羊", Grade: model.GradeCommon},
		{Code: "SP-007", Name: "喜鹊", Grade: model.GradeCommon},
	}
}

// cameras is the posts the wardens hung.
func cameras() []model.Camera {
	return []model.Camera{
		{ID: "C-01", Name: "核心一号", CellID: CentreCellID, Kind: "夜视甲型",
			BatteryPercent: 82, CardPercent: 41, State: model.CameraWorking, LastCheckDay: 22},
		{ID: "C-02", Name: "核心二号", CellID: CentreCellID, Kind: "夜视甲型",
			BatteryPercent: 64, CardPercent: 58, State: model.CameraWorking, LastCheckDay: 22},
		{ID: "C-03", Name: "东坡一号", CellID: "G-02", Kind: "夜视乙型",
			BatteryPercent: 47, CardPercent: 33, State: model.CameraWorking, LastCheckDay: 19},
		{ID: FlatCameraID, Name: "北岸一号", CellID: "G-03", Kind: "夜视乙型",
			BatteryPercent: 8, CardPercent: 62, State: model.CameraWorking, LastCheckDay: 11},
		{ID: "C-05", Name: "东北一号", CellID: "G-04", Kind: "夜视乙型",
			BatteryPercent: 55, CardPercent: 27, State: model.CameraWorking, LastCheckDay: 17},
		{ID: StolenCameraID, Name: "西沟一号", CellID: WestCellID, Kind: "夜视甲型",
			BatteryPercent: 71, CardPercent: 19, State: model.CameraStolen, LastCheckDay: 14},
		{ID: FullCameraID, Name: "南麓一号", CellID: SouthCellID, Kind: "夜视乙型",
			BatteryPercent: 66, CardPercent: 98, State: model.CameraWorking, LastCheckDay: 15},
		{ID: PulledCameraID, Name: "西南一号", CellID: ClosedCellID, Kind: "夜视甲型",
			BatteryPercent: 90, CardPercent: 4, State: model.CameraPulled, LastCheckDay: 26},
	}
}

// sightingRow is one frame of the demo data set.
type sightingRow struct {
	camera   string
	species  string
	day      int
	hour     int
	head     int
	reviewed bool
	note     string
}

// sightings is the frames the posts filed.
//
// Frames S-0001..S-0006 have been gone through already. S-0007..S-0012 are waiting
// and already carry a species, so a walk of the worklist starts from them.
// S-0013..S-0017 are waiting and carry no species yet; four of them sit in the
// same hour as one of the strictly protected frames above, in the same cell or one
// that touches it, so a walk brings them in as cross checks. S-0017 matches
// nothing and stays behind.
func sightings() []sightingRow {
	return []sightingRow{
		{camera: "C-01", species: FirstGradeSpecies, day: 4, hour: 22, head: 1, reviewed: true, note: "核心区首次"},
		{camera: "C-01", species: CommonSpecies, day: 6, hour: 9, head: 6, reviewed: true},
		{camera: "C-02", species: "SP-005", day: 7, hour: 2, head: 1, reviewed: true},
		{camera: "C-03", species: SecondGradeSpecies, day: 9, hour: 21, head: 2, reviewed: true},
		{camera: "C-05", species: "SP-004", day: 11, hour: 8, head: 4, reviewed: true},
		{camera: FullCameraID, species: CommonSpecies, day: 12, hour: 16, head: 9, reviewed: true},

		// Waiting, and already named.
		{camera: "C-01", species: FirstGradeSpecies, day: 18, hour: 23, head: 1},
		{camera: "C-02", species: CommonSpecies, day: 18, hour: 23, head: 3},
		{camera: "C-03", species: SecondGradeSpecies, day: 19, hour: 3, head: 2},
		{camera: "C-05", species: "SP-002", day: 20, hour: 7, head: 5},
		{camera: FullCameraID, species: "SP-004", day: 21, hour: 14, head: 4},
		{camera: "C-03", species: "SP-007", day: 24, hour: 11, head: 2},

		// Waiting, and nobody has named them yet.
		{camera: "C-02", species: "", day: 18, hour: 23, head: 1},
		{camera: "C-01", species: "", day: 19, hour: 3, head: 1},
		{camera: FlatCameraID, species: "", day: 20, hour: 7, head: 2},
		{camera: "C-01", species: "", day: 21, hour: 14, head: 1},
		{camera: "C-05", species: "", day: 26, hour: 12, head: 3},
	}
}

// patientRow is one file of the demo data set.
type patientRow struct {
	species   string
	cell      string
	intake    int
	condition string
	state     model.PatientState
	release   *model.Release
	necropsy  *model.Necropsy
}

// patients is the files the rescue room holds.
func patients() []patientRow {
	return []patientRow{
		{species: SecondGradeSpecies, cell: "G-02", intake: 21, condition: "左前肢骨折",
			state: model.PatientInCare},
		{species: CommonSpecies, cell: SouthCellID, intake: 12, condition: "脱水",
			state:   model.PatientReleased,
			release: &model.Release{Day: 19, CellID: SouthCellID, RingNo: "B-0142", Warden: Warden}},
		{species: "SP-005", cell: WestCellID, intake: 15, condition: "猎套致伤",
			state:    model.PatientDied,
			necropsy: &model.Necropsy{Day: 17, Cause: "失血", Warden: "护林员乙"}},
		{species: "SP-004", cell: "G-04", intake: 24, condition: "撞网",
			state:   model.PatientReleased,
			release: &model.Release{Day: 26, CellID: "G-04", Warden: "护林员乙"}},
		{species: FirstGradeSpecies, cell: CentreCellID, intake: 27, condition: "幼体离群",
			state: model.PatientMoved},
	}
}

// threatRow is one thing a warden found.
type threatRow struct {
	cell    string
	kind    model.ThreatKind
	day     int
	cleared bool
	warden  string
}

// threats is what the wardens found this season.
func threats() []threatRow {
	return []threatRow{
		{cell: WestCellID, kind: model.ThreatSnare, day: 15, warden: "护林员乙"},
		{cell: WestCellID, kind: model.ThreatSnare, day: 16, cleared: true, warden: Warden},
		{cell: SouthCellID, kind: model.ThreatGrazing, day: 18, warden: Warden},
		{cell: "G-02", kind: model.ThreatLogging, day: 20, warden: "护林员乙"},
		{cell: "G-03", kind: model.ThreatInvasive, day: 23, cleared: true, warden: Warden},
		{cell: SouthCellID, kind: model.ThreatRubbish, day: 25, warden: Warden},
	}
}

// Load puts the demo data set on the books.
func Load(st *store.Store) error {
	if st == nil {
		return errs.New(errs.CodeBadRequest, "seed: no store")
	}
	if err := st.SetToday(Today); err != nil {
		return err
	}

	for _, cell := range cells() {
		if err := st.PutCell(cell); err != nil {
			return errs.Wrap(errs.CodeBadRequest, err, "seed cell %s", cell.ID)
		}
	}
	for _, one := range species() {
		if err := st.PutSpecies(one); err != nil {
			return errs.Wrap(errs.CodeBadRequest, err, "seed species %s", one.Code)
		}
	}
	for _, camera := range cameras() {
		if err := st.PutCamera(camera); err != nil {
			return errs.Wrap(errs.CodeBadRequest, err, "seed camera %s", camera.ID)
		}
	}
	for _, row := range sightings() {
		sighting := model.Sighting{
			ID:          st.NextSightingID(),
			CameraID:    row.camera,
			SpeciesCode: row.species,
			Day:         row.day,
			Hour:        row.hour,
			Head:        row.head,
			Reviewed:    row.reviewed,
			Note:        row.note,
		}
		if err := st.PutSighting(sighting); err != nil {
			return errs.Wrap(errs.CodeBadRequest, err, "seed sighting %s", sighting.ID)
		}
	}
	for _, row := range patients() {
		patient := &model.Patient{
			ID:          st.NextPatientID(),
			SpeciesCode: row.species,
			FoundCellID: row.cell,
			IntakeDay:   row.intake,
			Condition:   row.condition,
			State:       row.state,
			Release:     row.release,
			Necropsy:    row.necropsy,
		}
		if err := st.PutPatient(patient); err != nil {
			return errs.Wrap(errs.CodeBadRequest, err, "seed patient %s", patient.ID)
		}
	}
	for _, row := range threats() {
		threat := model.Threat{
			ID:      st.NextThreatID(),
			CellID:  row.cell,
			Kind:    row.kind,
			Day:     row.day,
			Cleared: row.cleared,
			Warden:  row.warden,
		}
		if err := st.PutThreat(threat); err != nil {
			return errs.Wrap(errs.CodeBadRequest, err, "seed threat %s", threat.ID)
		}
	}
	return nil
}

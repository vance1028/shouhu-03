// Package model holds the things a nature reserve guard station keeps track of.
//
// The reserve is laid out as a grid of cells around a centre stake; camera posts
// hang on trees inside those cells and file frames of whatever walked past. The
// rescue room takes in hurt animals, and the wardens log the threats they find.
package model

import "fmt"

// The offsets of the grid are measured from the centre stake, in metres. West of
// the stake and south of it are negative.
const (
	// BandStep is how wide one band of the map legend is, in metres.
	BandStep = 500
	// BandCount is how many bands the legend has.
	BandCount = 8
)

// Grade is how strictly a species is protected.
type Grade string

// The protection grades, most strictly protected first.
const (
	// GradeFirst is protected at the first national grade.
	GradeFirst Grade = "first"
	// GradeSecond is protected at the second national grade.
	GradeSecond Grade = "second"
	// GradeLocal is protected by the province.
	GradeLocal Grade = "local"
	// GradeCommon is not specially protected.
	GradeCommon Grade = "common"
)

// grades lists the protection grades, most strictly protected first.
var grades = []Grade{GradeFirst, GradeSecond, GradeLocal, GradeCommon}

// Grades returns the protection grades, most strictly protected first.
func Grades() []Grade {
	out := make([]Grade, len(grades))
	copy(out, grades)
	return out
}

// gradeLabels is what the log calls each grade.
var gradeLabels = map[Grade]string{
	GradeFirst:  "国家一级",
	GradeSecond: "国家二级",
	GradeLocal:  "省级",
	GradeCommon: "一般",
}

// GradeLabel returns what the log calls a grade.
func GradeLabel(grade Grade) string {
	if label, ok := gradeLabels[grade]; ok {
		return label
	}
	return string(grade)
}

// KnownGrade reports whether a grade is one of ours.
func KnownGrade(grade Grade) bool {
	_, ok := gradeLabels[grade]
	return ok
}

// GradeRank returns how strictly a grade is protected, higher being stricter.
func GradeRank(grade Grade) int {
	switch grade {
	case GradeFirst:
		return 4
	case GradeSecond:
		return 3
	case GradeLocal:
		return 2
	case GradeCommon:
		return 1
	default:
		return 0
	}
}

// Habitat is what a grid cell mostly is.
type Habitat string

// The habitats the reserve is made of.
const (
	// HabitatForest is closed forest.
	HabitatForest Habitat = "forest"
	// HabitatWetland is marsh and open water.
	HabitatWetland Habitat = "wetland"
	// HabitatMeadow is alpine meadow.
	HabitatMeadow Habitat = "meadow"
	// HabitatScree is bare rock and scree.
	HabitatScree Habitat = "scree"
)

// habitatLabels is what the log calls each habitat.
var habitatLabels = map[Habitat]string{
	HabitatForest:  "林地",
	HabitatWetland: "湿地",
	HabitatMeadow:  "草甸",
	HabitatScree:   "裸岩",
}

// HabitatLabel returns what the log calls a habitat.
func HabitatLabel(habitat Habitat) string {
	if label, ok := habitatLabels[habitat]; ok {
		return label
	}
	return string(habitat)
}

// KnownHabitat reports whether a habitat is one of ours.
func KnownHabitat(habitat Habitat) bool {
	_, ok := habitatLabels[habitat]
	return ok
}

// CameraState is where a camera post stands.
type CameraState string

// The states a camera post can be in.
const (
	// CameraWorking is a post that is filing frames.
	CameraWorking CameraState = "working"
	// CameraFlat is a post whose batteries have run down.
	CameraFlat CameraState = "flat"
	// CameraStolen is a post that was taken off its tree.
	CameraStolen CameraState = "stolen"
	// CameraPulled is a post the wardens took in on purpose.
	CameraPulled CameraState = "pulled"
)

// cameraLabels is what the log calls each camera state.
var cameraLabels = map[CameraState]string{
	CameraWorking: "在拍",
	CameraFlat:    "电量耗尽",
	CameraStolen:  "被盗",
	CameraPulled:  "已撤收",
}

// CameraStateLabel returns what the log calls a camera state.
func CameraStateLabel(state CameraState) string {
	if label, ok := cameraLabels[state]; ok {
		return label
	}
	return string(state)
}

// KnownCameraState reports whether a camera state is one of ours.
func KnownCameraState(state CameraState) bool {
	_, ok := cameraLabels[state]
	return ok
}

// The thresholds a camera post has to stay above.
const (
	// BatteryFloor is the charge below which a post cannot be counted on, in
	// whole percent.
	BatteryFloor = 15
	// CardCeiling is the card usage above which a post cannot file more frames,
	// in whole percent.
	CardCeiling = 95
)

// Cell is one grid cell of the reserve.
type Cell struct {
	ID string `json:"id"`
	// Name is what the wardens call the cell.
	Name string `json:"name"`
	// EastingM is how far east of the centre stake the cell sits, in metres.
	// West of the stake is negative.
	EastingM int `json:"easting_m"`
	// NorthingM is how far north of the stake it sits. South is negative.
	NorthingM int `json:"northing_m"`
	// Habitat is what the cell mostly is.
	Habitat Habitat `json:"habitat"`
	// AreaHa is how large the cell is, in hectares.
	AreaHa int `json:"area_ha"`
	// Closed reports whether the cell is shut to releases.
	Closed bool `json:"closed"`
}

// Label returns the cell the way the log prints it.
func (c Cell) Label() string {
	return fmt.Sprintf("%s %s", c.ID, c.Name)
}

// OffsetLabel returns the offset of the cell the way the log prints it.
func (c Cell) OffsetLabel() string {
	return fmt.Sprintf("东%dm 北%dm", c.EastingM, c.NorthingM)
}

// Species is one animal on the reserve's list.
type Species struct {
	Code string `json:"code"`
	// Name is what the list calls it.
	Name string `json:"name"`
	// Grade is how strictly it is protected.
	Grade Grade `json:"grade"`
	// Nocturnal reports whether it moves mostly at night.
	Nocturnal bool `json:"nocturnal"`
}

// Watched reports whether a species is one the station has to report on.
func (s Species) Watched() bool {
	return s.Grade == GradeFirst || s.Grade == GradeSecond
}

// Camera is one camera post.
type Camera struct {
	ID string `json:"id"`
	// Name is what the wardens call the post.
	Name string `json:"name"`
	// CellID is the grid cell the post hangs in.
	CellID string `json:"cell_id"`
	// Kind is the make of the post.
	Kind string `json:"kind"`
	// BatteryPercent is how much charge is left.
	BatteryPercent int `json:"battery_percent"`
	// CardPercent is how full the card is.
	CardPercent int `json:"card_percent"`
	// State is where the post stands.
	State CameraState `json:"state"`
	// LastCheckDay is the day of the season the post was last visited.
	LastCheckDay int `json:"last_check_day"`
}

// Live reports whether the post is out there filing frames.
func (c Camera) Live() bool {
	return c.State == CameraWorking
}

// BatteryLow reports whether the charge has run below the floor.
func (c Camera) BatteryLow() bool {
	return c.BatteryPercent < BatteryFloor
}

// CardFull reports whether the card has run past its ceiling.
func (c Camera) CardFull() bool {
	return c.CardPercent > CardCeiling
}

// Usable reports whether the post can be counted on to file more frames.
func (c Camera) Usable() bool {
	return c.Live() && !c.BatteryLow() && !c.CardFull()
}

// Sighting is one frame a camera post filed.
type Sighting struct {
	ID string `json:"id"`
	// CameraID is the post that filed it.
	CameraID string `json:"camera_id"`
	// SpeciesCode is what was named on it, empty while nobody has named it.
	SpeciesCode string `json:"species_code,omitempty"`
	// Day is the day of the season the frame was filed.
	Day int `json:"day"`
	// Hour is the hour of that day, 0..23.
	Hour int `json:"hour"`
	// Head is how many animals are on the frame.
	Head int `json:"head"`
	// Reviewed reports whether a warden has gone through it.
	Reviewed bool `json:"reviewed"`
	// Note is whatever the warden wrote on it.
	Note string `json:"note,omitempty"`
}

// Named reports whether somebody has said what is on the frame.
func (s Sighting) Named() bool {
	return s.SpeciesCode != ""
}

// AtNight reports whether the frame was filed between dusk and dawn.
func (s Sighting) AtNight() bool {
	return s.Hour >= 20 || s.Hour < 5
}

// Clone hands back a copy of the frame.
func (s Sighting) Clone() Sighting {
	return s
}

// PatientState is where an animal in the rescue room stands.
type PatientState string

// The states an animal in the rescue room can be in.
const (
	// PatientInCare is an animal still being looked after.
	PatientInCare PatientState = "in_care"
	// PatientReleased is an animal that went back out.
	PatientReleased PatientState = "released"
	// PatientDied is an animal that did not make it.
	PatientDied PatientState = "died"
	// PatientMoved is an animal handed on to a bigger centre.
	PatientMoved PatientState = "moved"
)

// patientLabels is what the log calls each patient state.
var patientLabels = map[PatientState]string{
	PatientInCare:   "在治",
	PatientReleased: "已放归",
	PatientDied:     "死亡",
	PatientMoved:    "转运",
}

// PatientStateLabel returns what the log calls a patient state.
func PatientStateLabel(state PatientState) string {
	if label, ok := patientLabels[state]; ok {
		return label
	}
	return string(state)
}

// KnownPatientState reports whether a patient state is one of ours.
func KnownPatientState(state PatientState) bool {
	_, ok := patientLabels[state]
	return ok
}

// Release is what happened when an animal went back out.
//
// It only exists for an animal that really was released, so a patient carries it
// as a pointer that is nil the rest of the time.
type Release struct {
	// Day is the day of the season the animal went out.
	Day int `json:"day"`
	// CellID is the grid cell it went out into.
	CellID string `json:"cell_id"`
	// RingNo is the ring the animal was marked with, empty when it was not
	// marked.
	RingNo string `json:"ring_no,omitempty"`
	// Warden is who let it go.
	Warden string `json:"warden"`
}

// Necropsy is what the post mortem found.
//
// It only exists for an animal that died, so a patient carries it as a pointer
// that is nil the rest of the time.
type Necropsy struct {
	// Day is the day of the season the post mortem was done.
	Day int `json:"day"`
	// Cause is what it found.
	Cause string `json:"cause"`
	// Warden is who did it.
	Warden string `json:"warden"`
}

// Patient is one animal the rescue room took in.
type Patient struct {
	ID string `json:"id"`
	// SpeciesCode is what it is.
	SpeciesCode string `json:"species_code"`
	// FoundCellID is the grid cell it was found in.
	FoundCellID string `json:"found_cell_id"`
	// IntakeDay is the day of the season it came in.
	IntakeDay int `json:"intake_day"`
	// Condition is what was wrong with it.
	Condition string `json:"condition"`
	// State is where it stands now.
	State PatientState `json:"state"`
	// Release is filled in once the animal went back out, nil until then.
	Release *Release `json:"release,omitempty"`
	// Necropsy is filled in once a post mortem was done, nil otherwise.
	Necropsy *Necropsy `json:"necropsy,omitempty"`
}

// Open reports whether the animal's file is still open.
func (p Patient) Open() bool {
	return p.State == PatientInCare
}

// Clone hands back a deep copy of the file, pointers and all.
func (p *Patient) Clone() *Patient {
	if p == nil {
		return nil
	}
	out := *p
	if p.Release != nil {
		release := *p.Release
		out.Release = &release
	}
	if p.Necropsy != nil {
		necropsy := *p.Necropsy
		out.Necropsy = &necropsy
	}
	return &out
}

// ThreatKind is what a warden found.
type ThreatKind string

// The threats the wardens log.
const (
	// ThreatSnare is a wire snare or a leg trap.
	ThreatSnare ThreatKind = "snare"
	// ThreatGrazing is stock grazing where it may not.
	ThreatGrazing ThreatKind = "grazing"
	// ThreatLogging is trees taken without leave.
	ThreatLogging ThreatKind = "logging"
	// ThreatInvasive is a plant or animal that does not belong.
	ThreatInvasive ThreatKind = "invasive"
	// ThreatRubbish is rubbish left behind.
	ThreatRubbish ThreatKind = "rubbish"
)

// threatLabels is what the log calls each threat.
var threatLabels = map[ThreatKind]string{
	ThreatSnare:    "猎套",
	ThreatGrazing:  "违规放牧",
	ThreatLogging:  "盗伐",
	ThreatInvasive: "外来入侵",
	ThreatRubbish:  "遗留垃圾",
}

// ThreatLabel returns what the log calls a threat.
func ThreatLabel(kind ThreatKind) string {
	if label, ok := threatLabels[kind]; ok {
		return label
	}
	return string(kind)
}

// KnownThreat reports whether a threat is one of ours.
func KnownThreat(kind ThreatKind) bool {
	_, ok := threatLabels[kind]
	return ok
}

// ThreatWeight returns how heavily a threat counts against a cell.
func ThreatWeight(kind ThreatKind) int {
	switch kind {
	case ThreatSnare:
		return 8
	case ThreatLogging:
		return 6
	case ThreatGrazing:
		return 3
	case ThreatInvasive:
		return 2
	case ThreatRubbish:
		return 1
	default:
		return 0
	}
}

// Threat is one thing a warden found and logged.
type Threat struct {
	ID string `json:"id"`
	// CellID is the grid cell it was found in.
	CellID string `json:"cell_id"`
	// Kind is what it is.
	Kind ThreatKind `json:"kind"`
	// Day is the day of the season it was found.
	Day int `json:"day"`
	// Cleared reports whether it has been dealt with.
	Cleared bool `json:"cleared"`
	// Warden is who found it.
	Warden string `json:"warden"`
}

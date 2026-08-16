package model_test

import (
	"encoding/json"
	"testing"

	"shouhu/internal/model"
)

func TestGradesAndLabels(t *testing.T) {
	grades := model.Grades()
	if len(grades) != 4 {
		t.Fatalf("%d grade(s), want 4", len(grades))
	}
	want := []struct {
		grade model.Grade
		label string
		rank  int
	}{
		{model.GradeFirst, "国家一级", 4},
		{model.GradeSecond, "国家二级", 3},
		{model.GradeLocal, "省级", 2},
		{model.GradeCommon, "一般", 1},
	}
	for i, tc := range want {
		if grades[i] != tc.grade {
			t.Errorf("grade %d is %q, want %q", i, grades[i], tc.grade)
		}
		if got := model.GradeLabel(tc.grade); got != tc.label {
			t.Errorf("GradeLabel(%q) = %q, want %q", tc.grade, got, tc.label)
		}
		if got := model.GradeRank(tc.grade); got != tc.rank {
			t.Errorf("GradeRank(%q) = %d, want %d", tc.grade, got, tc.rank)
		}
		if !model.KnownGrade(tc.grade) {
			t.Errorf("%q is not a known grade", tc.grade)
		}
	}
	if model.KnownGrade("nonsense") {
		t.Error("nonsense passed as a grade")
	}
	if got := model.GradeLabel("nonsense"); got != "nonsense" {
		t.Errorf("GradeLabel of something unknown = %q", got)
	}
	if got := model.GradeRank("nonsense"); got != 0 {
		t.Errorf("GradeRank of something unknown = %d", got)
	}
}

func TestGradesAreACopy(t *testing.T) {
	first := model.Grades()
	first[0] = "meddled"
	if model.Grades()[0] != model.GradeFirst {
		t.Error("meddling with the returned slice changed the grades")
	}
}

func TestHabitatsAndLabels(t *testing.T) {
	want := map[model.Habitat]string{
		model.HabitatForest:  "林地",
		model.HabitatWetland: "湿地",
		model.HabitatMeadow:  "草甸",
		model.HabitatScree:   "裸岩",
	}
	for habitat, label := range want {
		if got := model.HabitatLabel(habitat); got != label {
			t.Errorf("HabitatLabel(%q) = %q, want %q", habitat, got, label)
		}
		if !model.KnownHabitat(habitat) {
			t.Errorf("%q is not a known habitat", habitat)
		}
	}
	if model.KnownHabitat("swamp") {
		t.Error("swamp passed as a habitat")
	}
}

func TestCameraStatesAndLabels(t *testing.T) {
	want := map[model.CameraState]string{
		model.CameraWorking: "在拍",
		model.CameraFlat:    "电量耗尽",
		model.CameraStolen:  "被盗",
		model.CameraPulled:  "已撤收",
	}
	for state, label := range want {
		if got := model.CameraStateLabel(state); got != label {
			t.Errorf("CameraStateLabel(%q) = %q, want %q", state, got, label)
		}
		if !model.KnownCameraState(state) {
			t.Errorf("%q is not a known camera state", state)
		}
	}
	if model.KnownCameraState("hanging") {
		t.Error("hanging passed as a camera state")
	}
}

func TestPatientStatesAndLabels(t *testing.T) {
	want := map[model.PatientState]string{
		model.PatientInCare:   "在治",
		model.PatientReleased: "已放归",
		model.PatientDied:     "死亡",
		model.PatientMoved:    "转运",
	}
	for state, label := range want {
		if got := model.PatientStateLabel(state); got != label {
			t.Errorf("PatientStateLabel(%q) = %q, want %q", state, got, label)
		}
		if !model.KnownPatientState(state) {
			t.Errorf("%q is not a known patient state", state)
		}
	}
	if model.KnownPatientState("mending") {
		t.Error("mending passed as a patient state")
	}
}

func TestThreatsAndWeights(t *testing.T) {
	want := []struct {
		kind   model.ThreatKind
		label  string
		weight int
	}{
		{model.ThreatSnare, "猎套", 8},
		{model.ThreatLogging, "盗伐", 6},
		{model.ThreatGrazing, "违规放牧", 3},
		{model.ThreatInvasive, "外来入侵", 2},
		{model.ThreatRubbish, "遗留垃圾", 1},
	}
	for _, tc := range want {
		if got := model.ThreatLabel(tc.kind); got != tc.label {
			t.Errorf("ThreatLabel(%q) = %q, want %q", tc.kind, got, tc.label)
		}
		if got := model.ThreatWeight(tc.kind); got != tc.weight {
			t.Errorf("ThreatWeight(%q) = %d, want %d", tc.kind, got, tc.weight)
		}
		if !model.KnownThreat(tc.kind) {
			t.Errorf("%q is not a known threat", tc.kind)
		}
	}
	if model.KnownThreat("noise") {
		t.Error("noise passed as a threat")
	}
	if got := model.ThreatWeight("noise"); got != 0 {
		t.Errorf("ThreatWeight of something unknown = %d", got)
	}
}

func TestCellLabels(t *testing.T) {
	cell := model.Cell{ID: "G-05", Name: "西沟冷杉", EastingM: -600, NorthingM: 200}
	if got, want := cell.Label(), "G-05 西沟冷杉"; got != want {
		t.Errorf("Label = %q, want %q", got, want)
	}
	if got, want := cell.OffsetLabel(), "东-600m 北200m"; got != want {
		t.Errorf("OffsetLabel = %q, want %q", got, want)
	}
}

func TestSpeciesWatched(t *testing.T) {
	cases := []struct {
		grade model.Grade
		want  bool
	}{
		{model.GradeFirst, true},
		{model.GradeSecond, true},
		{model.GradeLocal, false},
		{model.GradeCommon, false},
	}
	for _, tc := range cases {
		species := model.Species{Code: "SP-001", Grade: tc.grade}
		if got := species.Watched(); got != tc.want {
			t.Errorf("a %q species Watched = %v, want %v", tc.grade, got, tc.want)
		}
	}
}

func TestCameraThresholds(t *testing.T) {
	cases := []struct {
		name    string
		camera  model.Camera
		live    bool
		lowBatt bool
		full    bool
		usable  bool
	}{
		{"a post in order",
			model.Camera{BatteryPercent: 80, CardPercent: 30, State: model.CameraWorking},
			true, false, false, true},
		{"a post right on the battery floor",
			model.Camera{BatteryPercent: model.BatteryFloor, CardPercent: 30, State: model.CameraWorking},
			true, false, false, true},
		{"a post one below the battery floor",
			model.Camera{BatteryPercent: model.BatteryFloor - 1, CardPercent: 30, State: model.CameraWorking},
			true, true, false, false},
		{"a post right on the card ceiling",
			model.Camera{BatteryPercent: 80, CardPercent: model.CardCeiling, State: model.CameraWorking},
			true, false, false, true},
		{"a post one over the card ceiling",
			model.Camera{BatteryPercent: 80, CardPercent: model.CardCeiling + 1, State: model.CameraWorking},
			true, false, true, false},
		{"a post off its tree",
			model.Camera{BatteryPercent: 80, CardPercent: 30, State: model.CameraStolen},
			false, false, false, false},
		{"a post taken in on purpose",
			model.Camera{BatteryPercent: 80, CardPercent: 30, State: model.CameraPulled},
			false, false, false, false},
	}
	for _, tc := range cases {
		if got := tc.camera.Live(); got != tc.live {
			t.Errorf("%s: Live = %v, want %v", tc.name, got, tc.live)
		}
		if got := tc.camera.BatteryLow(); got != tc.lowBatt {
			t.Errorf("%s: BatteryLow = %v, want %v", tc.name, got, tc.lowBatt)
		}
		if got := tc.camera.CardFull(); got != tc.full {
			t.Errorf("%s: CardFull = %v, want %v", tc.name, got, tc.full)
		}
		if got := tc.camera.Usable(); got != tc.usable {
			t.Errorf("%s: Usable = %v, want %v", tc.name, got, tc.usable)
		}
	}
}

func TestSightingNamedAndNight(t *testing.T) {
	named := model.Sighting{ID: "S-0001", SpeciesCode: "SP-001"}
	if !named.Named() {
		t.Error("a frame with a species on it counts as unnamed")
	}
	if (model.Sighting{ID: "S-0002"}).Named() {
		t.Error("a frame with no species on it counts as named")
	}

	for hour := 0; hour < 24; hour++ {
		want := hour >= 20 || hour < 5
		if got := (model.Sighting{Hour: hour}).AtNight(); got != want {
			t.Errorf("hour %d AtNight = %v, want %v", hour, got, want)
		}
	}
}

func TestSightingClone(t *testing.T) {
	original := model.Sighting{ID: "S-0001", SpeciesCode: "SP-001", Head: 3}
	copied := original.Clone()
	copied.Head = 9
	if original.Head != 3 {
		t.Error("changing the copy changed the original")
	}
}

func TestPatientOpenAndClone(t *testing.T) {
	patient := &model.Patient{
		ID:          "R-001",
		SpeciesCode: "SP-003",
		IntakeDay:   21,
		State:       model.PatientInCare,
	}
	if !patient.Open() {
		t.Error("an animal being looked after has a closed file")
	}
	if patient.Release != nil || patient.Necropsy != nil {
		t.Error("a fresh file already carries a release or a post mortem")
	}

	patient.State = model.PatientReleased
	patient.Release = &model.Release{Day: 30, CellID: "G-01", RingNo: "B-0001", Warden: "甲"}
	if patient.Open() {
		t.Error("an animal that went out still has an open file")
	}

	copied := patient.Clone()
	copied.Release.CellID = "G-09"
	if patient.Release.CellID != "G-01" {
		t.Error("the copy shares its release with the original")
	}

	patient.Necropsy = &model.Necropsy{Day: 31, Cause: "失血", Warden: "乙"}
	second := patient.Clone()
	second.Necropsy.Cause = "meddled"
	if patient.Necropsy.Cause != "失血" {
		t.Error("the copy shares its post mortem with the original")
	}

	var none *model.Patient
	if none.Clone() != nil {
		t.Error("cloning nothing made something")
	}
}

func TestOptionalHalvesAreLeftOutOfJSON(t *testing.T) {
	open := &model.Patient{ID: "R-001", SpeciesCode: "SP-003", State: model.PatientInCare}
	raw, err := json.Marshal(open)
	if err != nil {
		t.Fatalf("marshal the open file: %v", err)
	}
	body := string(raw)
	for _, key := range []string{"release", "necropsy"} {
		if contains(body, `"`+key+`"`) {
			t.Errorf("an open file rendered a %q of its own: %s", key, body)
		}
	}

	closed := &model.Patient{
		ID: "R-002", SpeciesCode: "SP-006", State: model.PatientReleased,
		Release: &model.Release{Day: 19, CellID: "G-06", Warden: "甲"},
	}
	raw, err = json.Marshal(closed)
	if err != nil {
		t.Fatalf("marshal the closed file: %v", err)
	}
	if !contains(string(raw), `"release"`) {
		t.Errorf("a released animal rendered no release: %s", raw)
	}
	if contains(string(raw), `"ring_no"`) {
		t.Errorf("an unmarked animal rendered a ring: %s", raw)
	}
}

func TestBandConstants(t *testing.T) {
	if model.BandStep != 500 {
		t.Errorf("BandStep = %d, want 500", model.BandStep)
	}
	if model.BandCount != 8 {
		t.Errorf("BandCount = %d, want 8", model.BandCount)
	}
}

// contains reports whether text holds want.
func contains(text, want string) bool {
	for i := 0; i+len(want) <= len(text); i++ {
		if text[i:i+len(want)] == want {
			return true
		}
	}
	return false
}

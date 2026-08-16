package api_test

import (
	"net/http"
	"testing"

	"shouhu/internal/api"
	"shouhu/internal/errs"
	"shouhu/internal/model"
	"shouhu/internal/seed"
	"shouhu/internal/triage"
)

func TestHealthz(t *testing.T) {
	server, _ := newServer(t)

	var body map[string]any
	rec := getJSON(t, server, "/healthz", &body)
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if body["status"] != "ok" {
		t.Errorf("status = %v", body["status"])
	}
	if day, ok := body["day"].(float64); !ok || int(day) != seed.Today {
		t.Errorf("day = %v, want %d", body["day"], seed.Today)
	}
}

func TestReadRoutesNeedNoWarden(t *testing.T) {
	server, _ := newServer(t)

	cases := []struct {
		path string
		want int
	}{
		{"/api/cells", 7},
		{"/api/species", 7},
		{"/api/species?grade=first", 2},
		{"/api/species?grade=second", 2},
		{"/api/species?grade=local", 1},
		{"/api/species?grade=common", 2},
		{"/api/cameras", 8},
		{"/api/cameras?cell_id=G-01", 2},
		{"/api/cameras?state=working", 6},
		{"/api/cameras?state=stolen", 1},
		{"/api/sightings", 17},
		{"/api/sightings?unreviewed=1", 11},
		{"/api/sightings?unnamed=1", 5},
		{"/api/sightings?camera_id=C-01", 5},
		{"/api/sightings?day=18", 3},
		{"/api/sightings?species_code=" + seed.CommonSpecies, 3},
		{"/api/patients", 5},
		{"/api/patients?open=1", 1},
		{"/api/patients?state=released", 2},
		{"/api/threats", 6},
		{"/api/threats?standing=1", 4},
		{"/api/threats?kind=snare", 2},
		{"/api/worklist", 11},
		{"/api/cells/G-01/neighbours", 3},
		{"/api/cells/G-07/neighbours", 0},
		{"/api/report/species", 7},
		{"/api/report/grades", 4},
		{"/api/report/cells", 7},
		{"/api/report/hours", 24},
		{"/api/report/bands", 8},
		{"/api/report/placements", 7},
		{"/api/report/ledger", 5},
		{"/api/report/rings", 1},
		{"/api/report/threats", 7},
		{"/api/report/threat-kinds", 5},
		{"/api/report/watchlist", 4},
		{"/api/report/worklist", 5},
	}
	for _, tc := range cases {
		var body listBody
		getJSON(t, server, tc.path, &body)
		if body.Count != tc.want {
			t.Errorf("GET %s count = %d, want %d", tc.path, body.Count, tc.want)
		}
	}
}

func TestGetCell(t *testing.T) {
	server, _ := newServer(t)

	var view struct {
		ID           string `json:"id"`
		Name         string `json:"name"`
		EastingM     int    `json:"easting_m"`
		NorthingM    int    `json:"northing_m"`
		OffsetLabel  string `json:"offset_label"`
		HabitatLabel string `json:"habitat_label"`
		AreaHa       int    `json:"area_ha"`
		Closed       bool   `json:"closed"`
	}
	getJSON(t, server, "/api/cells/"+seed.WestCellID, &view)
	if view.ID != seed.WestCellID || view.Name != "西沟冷杉" {
		t.Fatalf("the cell = %+v", view)
	}
	if view.EastingM != -600 || view.NorthingM != 200 {
		t.Errorf("the cell sits at %d / %d", view.EastingM, view.NorthingM)
	}
	if view.OffsetLabel != "东-600m 北200m" {
		t.Errorf("the offset prints as %q", view.OffsetLabel)
	}
	if view.HabitatLabel != "林地" || view.AreaHa != 210 || view.Closed {
		t.Errorf("the cell = %+v", view)
	}

	rec := do(t, server, http.MethodGet, "/api/cells/G-99", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("a cell that does not exist answered %d", rec.Code)
	}
	if got := decodeError(t, rec).Code; got != string(errs.CodeCellNotFound) {
		t.Errorf("code = %q", got)
	}
}

func TestPlacementRoute(t *testing.T) {
	server, _ := newServer(t)

	var placement struct {
		CellID        string `json:"cell_id"`
		EastBand      int    `json:"east_band"`
		EastBandName  string `json:"east_band_name"`
		NorthBand     int    `json:"north_band"`
		NorthBandName string `json:"north_band_name"`
		Ring          int    `json:"ring"`
	}
	getJSON(t, server, "/api/cells/"+seed.WestCellID+"/placement", &placement)
	if placement.EastBand != 7 || placement.EastBandName != "边界带" {
		t.Errorf("%s falls in east band %d (%q), want 7 (边界带)",
			placement.CellID, placement.EastBand, placement.EastBandName)
	}
	if placement.Ring != 1 {
		t.Errorf("%s sits on ring %d, want 1", placement.CellID, placement.Ring)
	}

	getJSON(t, server, "/api/cells/"+seed.ClosedCellID+"/placement", &placement)
	if placement.EastBand != 6 || placement.NorthBand != 5 {
		t.Errorf("%s falls in bands %d / %d, want 6 / 5",
			placement.CellID, placement.EastBand, placement.NorthBand)
	}

	if rec := do(t, server, http.MethodGet, "/api/cells/G-99/placement", ""); rec.Code != http.StatusNotFound {
		t.Errorf("the placement of a cell that does not exist answered %d", rec.Code)
	}
}

func TestGetCameraAndSpecies(t *testing.T) {
	server, _ := newServer(t)

	var camera struct {
		ID         string `json:"id"`
		StateLabel string `json:"state_label"`
		BatteryLow bool   `json:"battery_low"`
		CardFull   bool   `json:"card_full"`
		Usable     bool   `json:"usable"`
		Health     string `json:"health"`
	}
	getJSON(t, server, "/api/cameras/"+seed.FlatCameraID, &camera)
	if camera.StateLabel != "在拍" || !camera.BatteryLow || camera.Usable {
		t.Errorf("the flat post = %+v", camera)
	}
	if camera.Health != "电8% 卡62% 在拍" {
		t.Errorf("the post prints as %q", camera.Health)
	}

	getJSON(t, server, "/api/cameras/"+seed.FullCameraID, &camera)
	if !camera.CardFull || camera.Usable {
		t.Errorf("the full post = %+v", camera)
	}

	var species struct {
		Code       string `json:"code"`
		Name       string `json:"name"`
		GradeLabel string `json:"grade_label"`
		Watched    bool   `json:"watched"`
		Nocturnal  bool   `json:"nocturnal"`
	}
	getJSON(t, server, "/api/species/"+seed.FirstGradeSpecies, &species)
	if species.Name != "雪豹" || species.GradeLabel != "国家一级" {
		t.Fatalf("the species = %+v", species)
	}
	if !species.Watched || !species.Nocturnal {
		t.Errorf("the species = %+v", species)
	}

	for _, path := range []string{"/api/cameras/C-99", "/api/species/SP-999"} {
		if rec := do(t, server, http.MethodGet, path, ""); rec.Code != http.StatusNotFound {
			t.Errorf("GET %s answered %d, want 404", path, rec.Code)
		}
	}
}

func TestGetSighting(t *testing.T) {
	server, _ := newServer(t)

	var view struct {
		ID          string `json:"id"`
		CellID      string `json:"cell_id"`
		SpeciesName string `json:"species_name"`
		GradeLabel  string `json:"grade_label"`
		Named       bool   `json:"named"`
		AtNight     bool   `json:"at_night"`
		Reviewed    bool   `json:"reviewed"`
		Stamp       string `json:"stamp"`
	}
	getJSON(t, server, "/api/sightings/S-0007", &view)
	if view.CellID != "G-01" || view.SpeciesName != "雪豹" {
		t.Fatalf("the frame = %+v", view)
	}
	if view.GradeLabel != "国家一级" || !view.Named || !view.AtNight || view.Reviewed {
		t.Errorf("the frame = %+v", view)
	}
	if view.Stamp != "第18天 23:00" {
		t.Errorf("the frame prints as %q", view.Stamp)
	}

	var unnamed struct {
		CellID      string `json:"cell_id"`
		SpeciesName string `json:"species_name"`
		GradeLabel  string `json:"grade_label"`
		Named       bool   `json:"named"`
	}
	getJSON(t, server, "/api/sightings/S-0015", &unnamed)
	if unnamed.Named || unnamed.SpeciesName != "" || unnamed.GradeLabel != "" {
		t.Errorf("an unnamed frame = %+v", unnamed)
	}
	if unnamed.CellID != "G-03" {
		t.Errorf("the unnamed frame sits in %q, want G-03", unnamed.CellID)
	}

	if rec := do(t, server, http.MethodGet, "/api/sightings/S-9999", ""); rec.Code != http.StatusNotFound {
		t.Errorf("a frame that was never filed answered %d", rec.Code)
	}
	if rec := do(t, server, http.MethodGet, "/api/sightings?day=abc", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("a day that is not a number answered %d", rec.Code)
	}
}

func TestOverviewRoute(t *testing.T) {
	server, _ := newServer(t)

	var body struct {
		Day             int `json:"day"`
		Cells           int `json:"cells"`
		AreaHa          int `json:"area_ha"`
		Cameras         int `json:"cameras"`
		LiveCameras     int `json:"live_cameras"`
		UsableCameras   int `json:"usable_cameras"`
		Species         int `json:"species"`
		SeenSpecies     int `json:"seen_species"`
		WatchedSeen     int `json:"watched_seen"`
		Frames          int `json:"frames"`
		NamedFrames     int `json:"named_frames"`
		ReviewedFrames  int `json:"reviewed_frames"`
		PendingFrames   int `json:"pending_frames"`
		ReviewedPercent int `json:"reviewed_percent"`
		Head            int `json:"head"`
		NightFrames     int `json:"night_frames"`
		Patients        int `json:"patients"`
		InCare          int `json:"in_care"`
		Released        int `json:"released"`
		Threats         int `json:"threats"`
		Standing        int `json:"standing_threats"`
		ThreatWeight    int `json:"threat_weight"`
	}
	getJSON(t, server, "/api/report/overview", &body)

	want := map[string][2]int{
		"day":              {body.Day, seed.Today},
		"cells":            {body.Cells, 7},
		"area_ha":          {body.AreaHa, 1450},
		"cameras":          {body.Cameras, 8},
		"live_cameras":     {body.LiveCameras, 6},
		"usable_cameras":   {body.UsableCameras, 4},
		"species":          {body.Species, 7},
		"seen_species":     {body.SeenSpecies, 7},
		"watched_seen":     {body.WatchedSeen, 4},
		"frames":           {body.Frames, 17},
		"named_frames":     {body.NamedFrames, 12},
		"reviewed_frames":  {body.ReviewedFrames, 6},
		"pending_frames":   {body.PendingFrames, 11},
		"reviewed_percent": {body.ReviewedPercent, 35},
		"head":             {body.Head, 40},
		"night_frames":     {body.NightFrames, 8},
		"patients":         {body.Patients, 5},
		"in_care":          {body.InCare, 1},
		"released":         {body.Released, 2},
		"threats":          {body.Threats, 6},
		"standing_threats": {body.Standing, 4},
		"threat_weight":    {body.ThreatWeight, 18},
	}
	for name, pair := range want {
		if pair[0] != pair[1] {
			t.Errorf("%s = %d, want %d", name, pair[0], pair[1])
		}
	}
}

func TestWriteRoutesNeedAWarden(t *testing.T) {
	server, _ := newServer(t)

	cases := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/cells/G-01/closed", `{"closed":true}`},
		{http.MethodPost, "/api/cameras/C-01/state", `{"state":"pulled"}`},
		{http.MethodPost, "/api/cameras/C-01/service", `{"battery_percent":90,"card_percent":10}`},
		{http.MethodPost, "/api/sightings/S-0013/species", `{"species_code":"SP-006"}`},
		{http.MethodPost, "/api/patients", `{"species_code":"SP-006","found_cell_id":"G-01","condition":"脱水"}`},
		{http.MethodPost, "/api/patients/R-001/release", `{"cell_id":"G-01"}`},
		{http.MethodPost, "/api/patients/R-001/death", `{"cause":"失血"}`},
		{http.MethodPost, "/api/threats/T-001/cleared", ""},
		{http.MethodPost, "/api/worklist/walk", ""},
		{http.MethodPost, "/api/sweep", ""},
	}
	for _, tc := range cases {
		rec := do(t, server, tc.method, tc.path, tc.body)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without a warden answered %d, want 401: %s",
				tc.method, tc.path, rec.Code, rec.Body.String())
			continue
		}
		if got := decodeError(t, rec).Code; got != string(errs.CodeNoWarden) {
			t.Errorf("%s %s reported %q", tc.method, tc.path, got)
		}
	}
}

func TestCloseACellOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var view struct {
		ID     string `json:"id"`
		Closed bool   `json:"closed"`
	}
	postJSON(t, server, "/api/cells/G-01/closed", `{"closed":true}`,
		seed.Warden, http.StatusOK, &view)
	if !view.Closed {
		t.Fatalf("G-01 is still open: %+v", view)
	}

	// And a release into it is refused straight away.
	rec := asWarden(t, server, http.MethodPost, "/api/patients/"+seed.InCarePatientID+"/release",
		`{"cell_id":"G-01"}`, seed.Warden)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("a release into a shut cell answered %d: %s", rec.Code, rec.Body.String())
	}
	if got := decodeError(t, rec).Code; got != string(errs.CodeHabitatClosed) {
		t.Errorf("code = %q, want %q", got, errs.CodeHabitatClosed)
	}

	postJSON(t, server, "/api/cells/G-01/closed", `{"closed":false}`,
		seed.Warden, http.StatusOK, &view)
	if view.Closed {
		t.Errorf("G-01 is still shut: %+v", view)
	}

	for _, tc := range []struct {
		path string
		body string
		want int
	}{
		{"/api/cells/G-99/closed", `{"closed":true}`, http.StatusNotFound},
		{"/api/cells/G-01/closed", `{"shut":true}`, http.StatusBadRequest},
		{"/api/cells/G-01/closed", `nope`, http.StatusBadRequest},
	} {
		rec := asWarden(t, server, http.MethodPost, tc.path, tc.body, seed.Warden)
		if rec.Code != tc.want {
			t.Errorf("POST %s %s answered %d, want %d", tc.path, tc.body, rec.Code, tc.want)
		}
	}
}

func TestServiceACameraOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var view struct {
		BatteryPercent int  `json:"battery_percent"`
		CardPercent    int  `json:"card_percent"`
		LastCheckDay   int  `json:"last_check_day"`
		Usable         bool `json:"usable"`
	}
	postJSON(t, server, "/api/cameras/"+seed.FlatCameraID+"/service",
		`{"battery_percent":100,"card_percent":5}`, seed.Warden, http.StatusOK, &view)
	if view.BatteryPercent != 100 || view.CardPercent != 5 {
		t.Fatalf("the post = %+v after the visit", view)
	}
	if view.LastCheckDay != seed.Today || !view.Usable {
		t.Errorf("the post = %+v after the visit", view)
	}

	var body struct {
		UsableCameras int `json:"usable_cameras"`
	}
	getJSON(t, server, "/api/report/overview", &body)
	if body.UsableCameras != 5 {
		t.Errorf("%d usable post(s) after the visit, want 5", body.UsableCameras)
	}

	for _, tc := range []struct {
		path string
		body string
		want int
	}{
		{"/api/cameras/C-99/service", `{"battery_percent":50,"card_percent":50}`, http.StatusNotFound},
		{"/api/cameras/C-01/service", `{"battery_percent":101,"card_percent":50}`, http.StatusBadRequest},
		{"/api/cameras/C-01/service", `{"battery_percent":-1,"card_percent":50}`, http.StatusBadRequest},
		{"/api/cameras/C-01/service", `{"battery_percent":50,"card_percent":101}`, http.StatusBadRequest},
		{"/api/cameras/C-01/service", `{"charge":50}`, http.StatusBadRequest},
	} {
		rec := asWarden(t, server, http.MethodPost, tc.path, tc.body, seed.Warden)
		if rec.Code != tc.want {
			t.Errorf("POST %s %s answered %d, want %d", tc.path, tc.body, rec.Code, tc.want)
		}
	}
}

func TestSetCameraStateOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var view struct {
		State      string `json:"state"`
		StateLabel string `json:"state_label"`
		Live       bool   `json:"live"`
	}
	postJSON(t, server, "/api/cameras/C-01/state", `{"state":"pulled"}`,
		seed.Warden, http.StatusOK, &view)
	if view.State != string(model.CameraPulled) || view.StateLabel != "已撤收" || view.Live {
		t.Fatalf("the post = %+v", view)
	}

	for _, tc := range []struct {
		path string
		body string
		want int
	}{
		{"/api/cameras/C-99/state", `{"state":"working"}`, http.StatusNotFound},
		{"/api/cameras/C-01/state", `{"state":"hanging"}`, http.StatusBadRequest},
		{"/api/cameras/C-01/state", `{"where":"working"}`, http.StatusBadRequest},
	} {
		rec := asWarden(t, server, http.MethodPost, tc.path, tc.body, seed.Warden)
		if rec.Code != tc.want {
			t.Errorf("POST %s %s answered %d, want %d", tc.path, tc.body, rec.Code, tc.want)
		}
	}
}

func TestNameASightingOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var view struct {
		SpeciesCode string `json:"species_code"`
		SpeciesName string `json:"species_name"`
		Named       bool   `json:"named"`
	}
	postJSON(t, server, "/api/sightings/S-0015/species",
		`{"species_code":"`+seed.CommonSpecies+`"}`, seed.Warden, http.StatusOK, &view)
	if !view.Named || view.SpeciesCode != seed.CommonSpecies || view.SpeciesName != "岩羊" {
		t.Fatalf("the frame = %+v", view)
	}

	var body struct {
		NamedFrames int `json:"named_frames"`
	}
	getJSON(t, server, "/api/report/overview", &body)
	if body.NamedFrames != 13 {
		t.Errorf("%d named frame(s) after naming one, want 13", body.NamedFrames)
	}

	for _, tc := range []struct {
		path string
		body string
		want int
	}{
		{"/api/sightings/S-9999/species", `{"species_code":"SP-006"}`, http.StatusNotFound},
		{"/api/sightings/S-0015/species", `{"species_code":"SP-999"}`, http.StatusNotFound},
		{"/api/sightings/S-0015/species", `{"code":"SP-006"}`, http.StatusBadRequest},
	} {
		rec := asWarden(t, server, http.MethodPost, tc.path, tc.body, seed.Warden)
		if rec.Code != tc.want {
			t.Errorf("POST %s %s answered %d, want %d", tc.path, tc.body, rec.Code, tc.want)
		}
	}
}

func TestTakeInOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var line struct {
		PatientID   string `json:"patient_id"`
		SpeciesName string `json:"species_name"`
		State       string `json:"state"`
		StateLabel  string `json:"state_label"`
		IntakeDay   int    `json:"intake_day"`
		OutcomeDay  int    `json:"outcome_day"`
		DaysInCare  int    `json:"days_in_care"`
	}
	postJSON(t, server, "/api/patients",
		`{"species_code":"`+seed.FirstGradeSpecies+`","found_cell_id":"G-01","condition":"后肢受伤"}`,
		seed.Warden, http.StatusCreated, &line)
	if line.PatientID != "R-006" || line.SpeciesName != "雪豹" {
		t.Fatalf("the new file = %+v", line)
	}
	if line.State != string(model.PatientInCare) || line.StateLabel != "在治" {
		t.Errorf("the new file = %+v", line)
	}
	if line.IntakeDay != seed.Today || line.OutcomeDay != 0 || line.DaysInCare != 0 {
		t.Errorf("the new file = %+v", line)
	}

	for _, tc := range []struct {
		body string
		want int
	}{
		{`{"species_code":"SP-999","found_cell_id":"G-01","condition":"脱水"}`, http.StatusNotFound},
		{`{"species_code":"SP-006","found_cell_id":"G-99","condition":"脱水"}`, http.StatusNotFound},
		{`{"species_code":"SP-006","found_cell_id":"G-01"}`, http.StatusBadRequest},
		{`{"species":"SP-006"}`, http.StatusBadRequest},
		{`nope`, http.StatusBadRequest},
	} {
		rec := asWarden(t, server, http.MethodPost, "/api/patients", tc.body, seed.Warden)
		if rec.Code != tc.want {
			t.Errorf("POST /api/patients %s answered %d, want %d", tc.body, rec.Code, tc.want)
		}
	}
}

func TestReleaseOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var line struct {
		State         string `json:"state"`
		OutcomeDay    int    `json:"outcome_day"`
		OutcomeCellID string `json:"outcome_cell_id"`
		RingNo        string `json:"ring_no"`
		Warden        string `json:"warden"`
		Cause         string `json:"cause"`
	}
	postJSON(t, server, "/api/patients/"+seed.InCarePatientID+"/release",
		`{"cell_id":"G-02","ring_no":"B-0207"}`, seed.Warden, http.StatusOK, &line)
	if line.State != string(model.PatientReleased) {
		t.Fatalf("the file = %+v", line)
	}
	if line.OutcomeDay != seed.Today || line.OutcomeCellID != "G-02" || line.RingNo != "B-0207" {
		t.Errorf("the file = %+v", line)
	}
	if line.Warden != seed.Warden || line.Cause != "" {
		t.Errorf("the file = %+v", line)
	}

	var body listBody
	getJSON(t, server, "/api/report/rings", &body)
	if body.Count != 2 {
		t.Errorf("%d ring(s) out there after the release, want 2", body.Count)
	}

	// A fresh file to try the refusals that need one that is still open.
	var fresh struct {
		PatientID string `json:"patient_id"`
	}
	postJSON(t, server, "/api/patients",
		`{"species_code":"`+seed.CommonSpecies+`","found_cell_id":"G-01","condition":"脱水"}`,
		seed.Warden, http.StatusCreated, &fresh)

	for _, tc := range []struct {
		path string
		body string
		want int
	}{
		{"/api/patients/R-999/release", `{"cell_id":"G-01"}`, http.StatusNotFound},
		{"/api/patients/" + seed.ReleasedPatientID + "/release", `{"cell_id":"G-01"}`, http.StatusUnprocessableEntity},
		{"/api/patients/" + fresh.PatientID + "/release", `{"cell_id":"G-99"}`, http.StatusNotFound},
		{"/api/patients/" + fresh.PatientID + "/release", `{"cell_id":"` + seed.ClosedCellID + `"}`, http.StatusUnprocessableEntity},
		{"/api/patients/" + seed.DiedPatientID + "/release", `{"cell_id":"G-01"}`, http.StatusUnprocessableEntity},
	} {
		rec := asWarden(t, server, http.MethodPost, tc.path, tc.body, seed.Warden)
		if rec.Code != tc.want {
			t.Errorf("POST %s answered %d, want %d: %s", tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}
}

func TestRecordDeathOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var line struct {
		State         string `json:"state"`
		OutcomeDay    int    `json:"outcome_day"`
		Cause         string `json:"cause"`
		OutcomeCellID string `json:"outcome_cell_id"`
		RingNo        string `json:"ring_no"`
	}
	postJSON(t, server, "/api/patients/"+seed.InCarePatientID+"/death",
		`{"cause":"继发感染"}`, seed.Warden, http.StatusOK, &line)
	if line.State != string(model.PatientDied) || line.Cause != "继发感染" {
		t.Fatalf("the file = %+v", line)
	}
	if line.OutcomeDay != seed.Today {
		t.Errorf("the file closed on day %d, want %d", line.OutcomeDay, seed.Today)
	}
	if line.OutcomeCellID != "" || line.RingNo != "" {
		t.Errorf("the file = %+v", line)
	}

	for _, tc := range []struct {
		path string
		body string
		want int
	}{
		{"/api/patients/R-999/death", `{"cause":"失血"}`, http.StatusNotFound},
		{"/api/patients/" + seed.DiedPatientID + "/death", `{"cause":"失血"}`, http.StatusUnprocessableEntity},
		{"/api/patients/" + seed.InCarePatientID + "/death", `{}`, http.StatusBadRequest},
	} {
		rec := asWarden(t, server, http.MethodPost, tc.path, tc.body, seed.Warden)
		if rec.Code != tc.want {
			t.Errorf("POST %s answered %d, want %d", tc.path, rec.Code, tc.want)
		}
	}
}

func TestClearAThreatOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var view struct {
		ID        string `json:"id"`
		KindLabel string `json:"kind_label"`
		Cleared   bool   `json:"cleared"`
		Weight    int    `json:"weight"`
	}
	postJSON(t, server, "/api/threats/T-001/cleared", "", seed.Warden, http.StatusOK, &view)
	if !view.Cleared || view.KindLabel != "猎套" || view.Weight != 8 {
		t.Fatalf("the threat = %+v", view)
	}

	var body struct {
		Standing     int `json:"standing_threats"`
		ThreatWeight int `json:"threat_weight"`
	}
	getJSON(t, server, "/api/report/overview", &body)
	if body.Standing != 3 || body.ThreatWeight != 10 {
		t.Errorf("%d standing threat(s) at weight %d, want 3 at 10",
			body.Standing, body.ThreatWeight)
	}

	if rec := asWarden(t, server, http.MethodPost, "/api/threats/T-999/cleared", "", seed.Warden); rec.Code == http.StatusOK {
		t.Error("a threat that was never logged was cleared")
	}
}

func TestWalkOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var round struct {
		Warden    string `json:"warden"`
		Started   int    `json:"started"`
		Reviewed  int    `json:"reviewed"`
		FollowUps int    `json:"follow_ups"`
		Left      int    `json:"left"`
		Walked    []struct {
			SightingID     string `json:"sighting_id"`
			AddedFollowUps int    `json:"added_follow_ups"`
		} `json:"walked"`
	}
	postJSON(t, server, "/api/worklist/walk", "", seed.Warden, http.StatusOK, &round)

	if round.Warden != seed.Warden {
		t.Errorf("the walk was signed to %q", round.Warden)
	}
	if round.Started != 6 || round.FollowUps != 4 {
		t.Fatalf("the walk started from %d and added %d, want 6 and 4",
			round.Started, round.FollowUps)
	}
	if round.Reviewed != 10 {
		t.Errorf("the walk went through %d frame(s), want 10", round.Reviewed)
	}
	if len(round.Walked) != 10 {
		t.Errorf("the walk logged %d frame(s), want 10", len(round.Walked))
	}
	if round.Left != 1 {
		t.Errorf("%d frame(s) left waiting, want 1", round.Left)
	}

	var body listBody
	getJSON(t, server, "/api/worklist", &body)
	if body.Count != 1 {
		t.Errorf("%d frame(s) on the worklist after the walk, want 1", body.Count)
	}
}

func TestSweepOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var body struct {
		Round struct {
			Posts      int `json:"posts"`
			Ok         int `json:"ok"`
			Faulty     int `json:"faulty"`
			NeedAVisit int `json:"need_a_visit"`
			Frames     int `json:"frames"`
		} `json:"round"`
		ByCell []struct {
			CellID string `json:"cell_id"`
		} `json:"by_cell"`
		Notes []struct {
			Code     string `json:"code"`
			Reaction string `json:"reaction"`
		} `json:"notes"`
		Worst string `json:"worst"`
	}
	postJSON(t, server, "/api/sweep", "", seed.Warden, http.StatusOK, &body)

	if body.Round.Posts != 7 || body.Round.Ok != 4 || body.Round.Faulty != 3 {
		t.Fatalf("the round = %+v", body.Round)
	}
	if body.Round.NeedAVisit != 3 || body.Round.Frames != 17 {
		t.Errorf("the round = %+v", body.Round)
	}
	if len(body.ByCell) != 6 {
		t.Errorf("%d cell row(s), want 6", len(body.ByCell))
	}
	if len(body.Notes) != 3 {
		t.Fatalf("%d note(s), want 3", len(body.Notes))
	}
	for _, note := range body.Notes {
		if note.Reaction != string(triage.ReactionVisit) {
			t.Errorf("%s got %q, want %q", note.Code, note.Reaction, triage.ReactionVisit)
		}
	}
	if body.Worst != string(triage.ReactionVisit) {
		t.Errorf("the worst reaction is %q, want %q", body.Worst, triage.ReactionVisit)
	}
}

func TestStatusFor(t *testing.T) {
	cases := []struct {
		code errs.Code
		want int
	}{
		{errs.CodeCameraNotFound, http.StatusNotFound},
		{errs.CodeCellNotFound, http.StatusNotFound},
		{errs.CodeSpeciesNotFound, http.StatusNotFound},
		{errs.CodeSightingNotFound, http.StatusNotFound},
		{errs.CodePatientNotFound, http.StatusNotFound},
		{errs.CodeNoWarden, http.StatusUnauthorized},
		{errs.CodePatientClosed, http.StatusUnprocessableEntity},
		{errs.CodeAlreadyReviewed, http.StatusUnprocessableEntity},
		{errs.CodeHabitatClosed, http.StatusUnprocessableEntity},
		{errs.CodeCameraFlat, http.StatusUnprocessableEntity},
		{errs.CodeCameraStolen, http.StatusUnprocessableEntity},
		{errs.CodeCardFull, http.StatusUnprocessableEntity},
		{errs.CodeWeatherClosed, http.StatusUnprocessableEntity},
		{errs.CodeBadRequest, http.StatusBadRequest},
		{errs.CodeCancelled, http.StatusRequestTimeout},
		{errs.CodeStationBusy, http.StatusServiceUnavailable},
	}
	for _, tc := range cases {
		if got := api.StatusFor(errs.New(tc.code, "raised")); got != tc.want {
			t.Errorf("StatusFor(%s) = %d, want %d", tc.code, got, tc.want)
		}
		wrapped := errs.Wrap(tc.code, errs.New(tc.code, "inner"), "outer")
		if got := api.StatusFor(wrapped); got != tc.want {
			t.Errorf("StatusFor(a wrapped %s) = %d, want %d", tc.code, got, tc.want)
		}
	}
	if got := api.StatusFor(nil); got != http.StatusOK {
		t.Errorf("StatusFor(nil) = %d", got)
	}
}

func TestUnknownRouteAndWrongMethod(t *testing.T) {
	server, _ := newServer(t)

	if rec := do(t, server, http.MethodGet, "/api/nothing", ""); rec.Code != http.StatusNotFound {
		t.Errorf("an unknown route answered %d", rec.Code)
	}
	if rec := do(t, server, http.MethodPost, "/api/cells", `{}`); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST on a listing answered %d", rec.Code)
	}
}

func TestListShapesAreAlwaysArrays(t *testing.T) {
	server, _ := newServer(t)

	// G-07 touches nothing, and an empty listing still has to render as an array.
	rec := do(t, server, http.MethodGet, "/api/cells/G-07/neighbours", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET the neighbours answered %d", rec.Code)
	}
	if body := rec.Body.String(); !holds(body, `"items":[]`) {
		t.Errorf("an empty neighbour list rendered as %s", body)
	}

	second := do(t, server, http.MethodGet, "/api/sightings?camera_id=C-06", "")
	if body := second.Body.String(); !holds(body, `"items":[]`) {
		t.Errorf("a post with no frames rendered as %s", body)
	}
}

func TestOpenFileLeavesTheOptionalHalvesOut(t *testing.T) {
	server, _ := newServer(t)

	rec := do(t, server, http.MethodGet, "/api/patients/"+seed.InCarePatientID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET the open file answered %d", rec.Code)
	}
	body := rec.Body.String()
	for _, key := range []string{"outcome_cell_id", "ring_no", "cause", "warden"} {
		if holds(body, `"`+key+`"`) {
			t.Errorf("an open file rendered a %q: %s", key, body)
		}
	}
	if !holds(body, `"outcome_day":0`) {
		t.Errorf("an open file rendered no zero outcome day: %s", body)
	}
}

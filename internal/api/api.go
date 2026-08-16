// Package api exposes the guard station's use cases over HTTP.
//
// The warden of a request is read off the X-Warden header. A request that changes
// something without one is refused rather than signed to nobody.
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"shouhu/internal/census"
	"shouhu/internal/errs"
	"shouhu/internal/grid"
	"shouhu/internal/model"
	"shouhu/internal/report"
	"shouhu/internal/rescue"
	"shouhu/internal/store"
	"shouhu/internal/sweep"
	"shouhu/internal/triage"
	"shouhu/internal/worklist"
)

// WardenHeader is the header the warden of a request rides in on.
const WardenHeader = "X-Warden"

// Deps are the services the HTTP layer talks to.
type Deps struct {
	Store    *store.Store
	Grid     *grid.Service
	Census   *census.Service
	Rescue   *rescue.Service
	Worklist *worklist.Service
	Sweep    *sweep.Service
	Report   *report.Service
	Logger   *log.Logger
}

// Server is the shouhu HTTP handler.
type Server struct {
	deps Deps
	mux  *http.ServeMux
}

// NewServer wires the routes.
func NewServer(deps Deps) *Server {
	s := &Server{deps: deps, mux: http.NewServeMux()}
	s.routes()
	return s
}

// ServeHTTP implements http.Handler and turns panics into 500 responses.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			if s.deps.Logger != nil {
				s.deps.Logger.Printf("panic serving %s %s: %v", r.Method, r.URL.Path, rec)
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"code":   string(errs.CodeStationBusy),
				"detail": "internal error",
			})
		}
	}()
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.healthz)

	s.mux.HandleFunc("GET /api/cells", s.listCells)
	s.mux.HandleFunc("GET /api/cells/{id}", s.getCell)
	s.mux.HandleFunc("GET /api/cells/{id}/placement", s.placement)
	s.mux.HandleFunc("GET /api/cells/{id}/neighbours", s.neighbours)
	s.mux.HandleFunc("POST /api/cells/{id}/closed", s.closeCell)

	s.mux.HandleFunc("GET /api/species", s.listSpecies)
	s.mux.HandleFunc("GET /api/species/{code}", s.getSpecies)

	s.mux.HandleFunc("GET /api/cameras", s.listCameras)
	s.mux.HandleFunc("GET /api/cameras/{id}", s.getCamera)
	s.mux.HandleFunc("POST /api/cameras/{id}/state", s.setCameraState)
	s.mux.HandleFunc("POST /api/cameras/{id}/service", s.serviceCamera)

	s.mux.HandleFunc("GET /api/sightings", s.listSightings)
	s.mux.HandleFunc("GET /api/sightings/{id}", s.getSighting)
	s.mux.HandleFunc("POST /api/sightings/{id}/species", s.nameSighting)

	s.mux.HandleFunc("GET /api/patients", s.listPatients)
	s.mux.HandleFunc("GET /api/patients/{id}", s.getPatient)
	s.mux.HandleFunc("POST /api/patients", s.takeIn)
	s.mux.HandleFunc("POST /api/patients/{id}/release", s.release)
	s.mux.HandleFunc("POST /api/patients/{id}/death", s.recordDeath)

	s.mux.HandleFunc("GET /api/threats", s.listThreats)
	s.mux.HandleFunc("POST /api/threats/{id}/cleared", s.clearThreat)

	s.mux.HandleFunc("GET /api/worklist", s.pending)
	s.mux.HandleFunc("POST /api/worklist/walk", s.walk)
	s.mux.HandleFunc("POST /api/sweep", s.runSweep)

	s.mux.HandleFunc("GET /api/report/overview", s.overview)
	s.mux.HandleFunc("GET /api/report/species", s.reportSpecies)
	s.mux.HandleFunc("GET /api/report/grades", s.grades)
	s.mux.HandleFunc("GET /api/report/cells", s.reportCells)
	s.mux.HandleFunc("GET /api/report/hours", s.hours)
	s.mux.HandleFunc("GET /api/report/bands", s.bands)
	s.mux.HandleFunc("GET /api/report/placements", s.placements)
	s.mux.HandleFunc("GET /api/report/ledger", s.ledger)
	s.mux.HandleFunc("GET /api/report/rings", s.rings)
	s.mux.HandleFunc("GET /api/report/room", s.room)
	s.mux.HandleFunc("GET /api/report/threats", s.reportThreats)
	s.mux.HandleFunc("GET /api/report/threat-kinds", s.threatKinds)
	s.mux.HandleFunc("GET /api/report/watchlist", s.watchlist)
	s.mux.HandleFunc("GET /api/report/worklist", s.worklistByCell)
}

// warden reads who is behind a request, refusing one that carries nobody.
func (s *Server) warden(r *http.Request) (string, error) {
	warden := r.Header.Get(WardenHeader)
	if warden == "" {
		return "", errs.New(errs.CodeNoWarden,
			"the request carries no %s header", WardenHeader)
	}
	return warden, nil
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "day": s.deps.Store.Today()})
}

func (s *Server) listCells(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Store.ListCells()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) getCell(w http.ResponseWriter, r *http.Request) {
	cell, err := s.deps.Store.Cell(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cellView(cell))
}

func (s *Server) placement(w http.ResponseWriter, r *http.Request) {
	placement, err := s.deps.Grid.Of(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, placement)
}

func (s *Server) neighbours(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Grid.Neighbours(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) closeCell(w http.ResponseWriter, r *http.Request) {
	if _, err := s.warden(r); err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		Closed bool `json:"closed"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := s.deps.Store.CloseCell(r.PathValue("id"), req.Closed); err != nil {
		writeError(w, err)
		return
	}
	cell, err := s.deps.Store.Cell(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cellView(cell))
}

func (s *Server) listSpecies(w http.ResponseWriter, r *http.Request) {
	items := s.deps.Store.ListSpecies(store.SpeciesFilter{
		Grade: model.Grade(r.URL.Query().Get("grade")),
	})
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) getSpecies(w http.ResponseWriter, r *http.Request) {
	species, err := s.deps.Store.Species(r.PathValue("code"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, speciesView(species))
}

func (s *Server) listCameras(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items := s.deps.Store.ListCameras(store.CameraFilter{
		CellID: q.Get("cell_id"),
		State:  model.CameraState(q.Get("state")),
	})
	views := make([]CameraView, 0, len(items))
	for _, camera := range items {
		views = append(views, cameraView(camera))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": views, "count": len(views)})
}

func (s *Server) getCamera(w http.ResponseWriter, r *http.Request) {
	camera, err := s.deps.Store.Camera(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cameraView(camera))
}

func (s *Server) setCameraState(w http.ResponseWriter, r *http.Request) {
	if _, err := s.warden(r); err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		State string `json:"state"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := s.deps.Store.SetCameraState(r.PathValue("id"), model.CameraState(req.State)); err != nil {
		writeError(w, err)
		return
	}
	camera, err := s.deps.Store.Camera(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cameraView(camera))
}

func (s *Server) serviceCamera(w http.ResponseWriter, r *http.Request) {
	if _, err := s.warden(r); err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		BatteryPercent int `json:"battery_percent"`
		CardPercent    int `json:"card_percent"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if req.BatteryPercent < 0 || req.BatteryPercent > 100 ||
		req.CardPercent < 0 || req.CardPercent > 100 {
		writeError(w, errs.New(errs.CodeBadRequest, "service: percentages run 0..100"))
		return
	}
	if err := s.deps.Store.ServiceCamera(r.PathValue("id"),
		req.BatteryPercent, req.CardPercent, s.deps.Store.Today()); err != nil {
		writeError(w, err)
		return
	}
	camera, err := s.deps.Store.Camera(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cameraView(camera))
}

func (s *Server) listSightings(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := store.SightingFilter{
		CameraID:    q.Get("camera_id"),
		SpeciesCode: q.Get("species_code"),
		Unnamed:     q.Get("unnamed") == "1",
		Unreviewed:  q.Get("unreviewed") == "1",
	}
	if raw := q.Get("day"); raw != "" {
		day, err := strconv.Atoi(raw)
		if err != nil {
			writeError(w, errs.New(errs.CodeBadRequest, "day: %q is not a number", raw))
			return
		}
		filter.Day = day
	}
	items := s.deps.Store.ListSightings(filter)
	views := make([]SightingView, 0, len(items))
	for _, sighting := range items {
		views = append(views, s.sightingView(sighting))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": views, "count": len(views)})
}

func (s *Server) getSighting(w http.ResponseWriter, r *http.Request) {
	sighting, err := s.deps.Store.Sighting(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.sightingView(sighting))
}

func (s *Server) nameSighting(w http.ResponseWriter, r *http.Request) {
	if _, err := s.warden(r); err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		SpeciesCode string `json:"species_code"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := s.deps.Store.NameSighting(r.PathValue("id"), req.SpeciesCode); err != nil {
		writeError(w, err)
		return
	}
	sighting, err := s.deps.Store.Sighting(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.sightingView(sighting))
}

func (s *Server) listPatients(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items := s.deps.Rescue.Ledger(store.PatientFilter{
		SpeciesCode: q.Get("species_code"),
		State:       model.PatientState(q.Get("state")),
		Open:        q.Get("open") == "1",
	})
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) getPatient(w http.ResponseWriter, r *http.Request) {
	line, err := s.deps.Rescue.Of(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, line)
}

func (s *Server) takeIn(w http.ResponseWriter, r *http.Request) {
	if _, err := s.warden(r); err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		SpeciesCode string `json:"species_code"`
		FoundCellID string `json:"found_cell_id"`
		Condition   string `json:"condition"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	patient, err := s.deps.Rescue.TakeIn(rescue.Intake{
		SpeciesCode: req.SpeciesCode,
		FoundCellID: req.FoundCellID,
		Condition:   req.Condition,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	line, err := s.deps.Rescue.Of(patient.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, line)
}

func (s *Server) release(w http.ResponseWriter, r *http.Request) {
	warden, err := s.warden(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		CellID string `json:"cell_id"`
		RingNo string `json:"ring_no"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	patient, err := s.deps.Rescue.Release(r.PathValue("id"), req.CellID, req.RingNo, warden)
	if err != nil {
		writeError(w, err)
		return
	}
	line, err := s.deps.Rescue.Of(patient.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, line)
}

func (s *Server) recordDeath(w http.ResponseWriter, r *http.Request) {
	warden, err := s.warden(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		Cause string `json:"cause"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	patient, err := s.deps.Rescue.RecordDeath(r.PathValue("id"), req.Cause, warden)
	if err != nil {
		writeError(w, err)
		return
	}
	line, err := s.deps.Rescue.Of(patient.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, line)
}

func (s *Server) listThreats(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items := s.deps.Store.ListThreats(store.ThreatFilter{
		CellID:   q.Get("cell_id"),
		Kind:     model.ThreatKind(q.Get("kind")),
		Standing: q.Get("standing") == "1",
	})
	views := make([]ThreatView, 0, len(items))
	for _, threat := range items {
		views = append(views, threatView(threat))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": views, "count": len(views)})
}

func (s *Server) clearThreat(w http.ResponseWriter, r *http.Request) {
	if _, err := s.warden(r); err != nil {
		writeError(w, err)
		return
	}
	if err := s.deps.Store.ClearThreat(r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	threat, err := s.deps.Store.Threat(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, threatView(threat))
}

func (s *Server) pending(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Worklist.Pending()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) walk(w http.ResponseWriter, r *http.Request) {
	warden, err := s.warden(r)
	if err != nil {
		writeError(w, err)
		return
	}
	round, err := s.deps.Worklist.Walk(warden)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, round)
}

func (s *Server) runSweep(w http.ResponseWriter, r *http.Request) {
	warden, err := s.warden(r)
	if err != nil {
		writeError(w, err)
		return
	}
	round, err := s.deps.Sweep.Run(warden)
	if err != nil {
		writeError(w, err)
		return
	}
	notes := make([]triage.Note, 0, 4)
	for _, fault := range sweep.Faults(round) {
		notes = append(notes, triage.NoteOf(fault))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"round":   round,
		"by_cell": sweep.ByCell(round),
		"notes":   notes,
		"worst":   triage.Worst(sweep.Faults(round)),
	})
}

func (s *Server) overview(w http.ResponseWriter, _ *http.Request) {
	overview := s.deps.Report.Overview()
	writeJSON(w, http.StatusOK, map[string]any{
		"day":              overview.Day,
		"cells":            overview.Cells,
		"closed_cells":     overview.ClosedCells,
		"area_ha":          overview.AreaHa,
		"cameras":          overview.Cameras,
		"live_cameras":     overview.LiveCameras,
		"usable_cameras":   overview.UsableCameras,
		"species":          overview.Species,
		"seen_species":     overview.SeenSpecies,
		"watched_seen":     overview.WatchedSeen,
		"frames":           overview.Frames,
		"named_frames":     overview.NamedFrames,
		"reviewed_frames":  overview.ReviewedFrames,
		"pending_frames":   overview.PendingFrames,
		"reviewed_percent": overview.ReviewedPercent(),
		"head":             overview.Head,
		"night_frames":     overview.NightFrames,
		"patients":         overview.Patients,
		"in_care":          overview.InCare,
		"released":         overview.Released,
		"threats":          overview.Threats,
		"standing_threats": overview.StandingThreats,
		"threat_weight":    overview.ThreatWeight,
	})
}

func (s *Server) reportSpecies(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Species()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) grades(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Grades()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) reportCells(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Cells()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) hours(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Hours()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) bands(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Bands()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) placements(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Placements()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) ledger(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Ledger()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) rings(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Rings()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) room(w http.ResponseWriter, _ *http.Request) {
	totals := s.deps.Report.Room()
	writeJSON(w, http.StatusOK, map[string]any{
		"patients":         totals.Patients,
		"in_care":          totals.InCare,
		"released":         totals.Released,
		"died":             totals.Died,
		"moved":            totals.Moved,
		"ringed":           totals.Ringed,
		"care_days":        totals.CareDays,
		"watched":          totals.WatchedPatients,
		"release_percent":  totals.ReleasePercent(),
		"closed_this_year": totals.Released + totals.Died + totals.Moved,
	})
}

func (s *Server) reportThreats(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Threats()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) threatKinds(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.ThreatKinds()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) watchlist(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Watchlist()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) worklistByCell(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.PendingByCell()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func decode(r *http.Request, target any) error {
	if r.Body == nil {
		return errs.New(errs.CodeBadRequest, "decode body: empty body")
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return errs.New(errs.CodeBadRequest, "decode body: %v", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, err error) {
	writeJSON(w, StatusFor(err), map[string]string{
		"code":   string(errs.CodeOf(err)),
		"detail": err.Error(),
	})
}

// StatusFor maps a failure onto an HTTP status code.
func StatusFor(err error) int {
	switch {
	case err == nil:
		return http.StatusOK

	case errs.Missing(err):
		return http.StatusNotFound

	case errors.Is(err, errs.NoWarden):
		return http.StatusUnauthorized

	case errors.Is(err, errs.PatientClosed),
		errors.Is(err, errs.AlreadyReviewed),
		errors.Is(err, errs.HabitatClosed),
		errors.Is(err, errs.CameraFlat),
		errors.Is(err, errs.CameraStolen),
		errors.Is(err, errs.CardFull),
		errors.Is(err, errs.WeatherClosed):
		return http.StatusUnprocessableEntity

	case errors.Is(err, errs.BadRequest):
		return http.StatusBadRequest
	case errors.Is(err, errs.Cancelled):
		return http.StatusRequestTimeout
	case errors.Is(err, errs.StationBusy):
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

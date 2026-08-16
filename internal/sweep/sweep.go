// Package sweep checks every camera post of the reserve at once.
//
// One goroutine goes out to each post and the round waits on a sync.WaitGroup.
// The counter of a WaitGroup has to come down exactly once per goroutine: taking
// it down a second time on any path drives it below zero, which panics with
// "sync: negative WaitGroup counter" and takes the whole process with it. The way
// to be sure of that is one deferred Done at the top of the goroutine and nowhere
// else.
package sweep

import (
	"sort"
	"sync"

	"shouhu/internal/errs"
	"shouhu/internal/model"
	"shouhu/internal/store"
	"shouhu/internal/triage"
)

// Service runs the rounds.
type Service struct {
	store *store.Store
}

// New builds a sweep service.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// Check is what one goroutine found at one post.
type Check struct {
	CameraID string `json:"camera_id"`
	// CellID is the grid cell the post hangs in.
	CellID string `json:"cell_id"`
	// BatteryPercent is how much charge was left.
	BatteryPercent int `json:"battery_percent"`
	// CardPercent is how full the card was.
	CardPercent int `json:"card_percent"`
	// Frames is how many frames the post had waiting.
	Frames int `json:"frames"`
	// Ok reports whether the post was in order.
	Ok bool `json:"ok"`
	// Code is the code of what was wrong, empty when nothing was.
	Code errs.Code `json:"code,omitempty"`
	// Detail is the sentence a warden reads.
	Detail string `json:"detail,omitempty"`
	// Reaction is what the station does about it.
	Reaction triage.Reaction `json:"reaction"`
}

// Round is what one whole sweep found.
type Round struct {
	// Warden is who ran it.
	Warden string `json:"warden"`
	// Checks lists what was found at each post, by post identifier.
	Checks []Check `json:"checks"`
	// Posts is how many posts were gone out to.
	Posts int `json:"posts"`
	// Ok is how many were in order.
	Ok int `json:"ok"`
	// Faulty is how many were not.
	Faulty int `json:"faulty"`
	// NeedAVisit is how many need somebody to walk out there.
	NeedAVisit int `json:"need_a_visit"`
	// Frames is how many frames the round found waiting altogether.
	Frames int `json:"frames"`
}

// Clean reports whether the round found nothing wrong.
func (r Round) Clean() bool {
	return r.Faulty == 0
}

// check works out what is wrong at one post, or nil when nothing is.
func (s *Service) check(camera model.Camera) error {
	switch {
	case camera.State == model.CameraStolen:
		return errs.New(errs.CodeCameraStolen, "camera %s is off its tree", camera.ID)
	case camera.BatteryLow():
		return errs.New(errs.CodeCameraFlat, "camera %s is down to %d%%",
			camera.ID, camera.BatteryPercent)
	case camera.CardFull():
		return errs.New(errs.CodeCardFull, "camera %s has a card %d%% full",
			camera.ID, camera.CardPercent)
	default:
		return nil
	}
}

// checkOf goes out to one post and hands back what it found.
func (s *Service) checkOf(camera model.Camera) Check {
	found := Check{
		CameraID:       camera.ID,
		CellID:         camera.CellID,
		BatteryPercent: camera.BatteryPercent,
		CardPercent:    camera.CardPercent,
		Frames:         len(s.store.ListSightings(store.SightingFilter{CameraID: camera.ID})),
	}
	err := s.check(camera)
	found.Ok = err == nil
	found.Code = errs.CodeOf(err)
	found.Detail = errs.DetailOf(err)
	found.Reaction = triage.Of(err)
	return found
}

// Run goes out to every camera post at once and hands back what the round found.
//
// Each goroutine takes the WaitGroup counter down exactly once, through the
// deferred Done registered as it starts. A post the round has nothing to do at
// leaves through the same defer as any other.
func (s *Service) Run(warden string) (Round, error) {
	if warden == "" {
		return Round{}, errs.New(errs.CodeNoWarden, "sweep: nobody signed for it")
	}

	cameras := s.store.ListCameras(store.CameraFilter{})
	round := Round{Warden: warden, Checks: make([]Check, 0, len(cameras))}

	var mu sync.Mutex
	var wg sync.WaitGroup
	found := make([]Check, 0, len(cameras))

	for _, camera := range cameras {
		wg.Add(1)
		go func(camera model.Camera) {
			defer wg.Done()

			if camera.State == model.CameraPulled {
				// A post the wardens took in on purpose is not gone out to, but it
				// still leaves through the deferred Done above.
				return
			}

			check := s.checkOf(camera)
			mu.Lock()
			found = append(found, check)
			mu.Unlock()
		}(camera)
	}
	wg.Wait()

	sort.Slice(found, func(i, j int) bool { return found[i].CameraID < found[j].CameraID })
	for _, check := range found {
		round.Posts++
		round.Frames += check.Frames
		if check.Ok {
			round.Ok++
		} else {
			round.Faulty++
		}
		if check.Reaction == triage.ReactionVisit {
			round.NeedAVisit++
		}
		round.Checks = append(round.Checks, check)
	}
	return round, nil
}

// Faults returns what a round found wrong, as failures the station can decide on.
func Faults(round Round) []error {
	out := make([]error, 0, len(round.Checks))
	for _, check := range round.Checks {
		if check.Ok {
			continue
		}
		out = append(out, errs.New(check.Code, "%s", check.Detail))
	}
	return out
}

// CellRow is how one grid cell's posts came out of a round.
type CellRow struct {
	CellID string `json:"cell_id"`
	// Posts is how many posts of that cell were gone out to.
	Posts int `json:"posts"`
	// Ok is how many were in order.
	Ok int `json:"ok"`
	// Faulty is how many were not.
	Faulty int `json:"faulty"`
	// Frames is how many frames they had waiting.
	Frames int `json:"frames"`
}

// ByCell sorts a round's findings into grid cells, by identifier.
func ByCell(round Round) []CellRow {
	counts := map[string]*CellRow{}
	for _, check := range round.Checks {
		row, ok := counts[check.CellID]
		if !ok {
			row = &CellRow{CellID: check.CellID}
			counts[check.CellID] = row
		}
		row.Posts++
		row.Frames += check.Frames
		if check.Ok {
			row.Ok++
		} else {
			row.Faulty++
		}
	}
	out := make([]CellRow, 0, len(counts))
	for _, row := range counts {
		out = append(out, *row)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CellID < out[j].CellID })
	return out
}

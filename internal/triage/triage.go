// Package triage decides what the station does about a failure.
//
// A failure carries a code and, often, another failure underneath it. The station
// decides on the code, so the deciding is done with errors.Is, which walks the
// chain of err looking for the sentinel: the failure goes first and the sentinel
// second. Handing those two the other way round asks whether the sentinel is the
// failure, and a bare sentinel has nothing under it to walk, so only an unwrapped
// failure would ever match.
package triage

import (
	"errors"
	"sort"

	"shouhu/internal/errs"
)

// Reaction is what the station does about a failure.
type Reaction string

// The reactions the station has.
const (
	// ReactionRetry is worth another go later on.
	ReactionRetry Reaction = "retry"
	// ReactionVisit needs somebody to walk out there.
	ReactionVisit Reaction = "visit"
	// ReactionHandOff needs a person to look at it.
	ReactionHandOff Reaction = "hand_off"
	// ReactionRefuse is not going to work however often it is tried.
	ReactionRefuse Reaction = "refuse"
	// ReactionNone is what a success gets.
	ReactionNone Reaction = "none"
)

// reactionLabels is what the log calls each reaction.
var reactionLabels = map[Reaction]string{
	ReactionRetry:   "稍后重试",
	ReactionVisit:   "派人巡查",
	ReactionHandOff: "转人工",
	ReactionRefuse:  "驳回",
	ReactionNone:    "无需处置",
}

// ReactionLabel returns what the log calls a reaction.
func ReactionLabel(reaction Reaction) string {
	if label, ok := reactionLabels[reaction]; ok {
		return label
	}
	return string(reaction)
}

// Reactions returns the reactions the station has, least work first.
func Reactions() []Reaction {
	return []Reaction{ReactionNone, ReactionRetry, ReactionVisit, ReactionHandOff, ReactionRefuse}
}

// Of decides what the station does about one failure.
//
// Every test below puts the failure first and the sentinel second, so a failure
// that was wrapped on the way up is still matched by the code of the failure
// underneath it.
func Of(err error) Reaction {
	switch {
	case err == nil:
		return ReactionNone

	// Something the station can only fix by walking out to the post.
	case errors.Is(err, errs.CameraFlat),
		errors.Is(err, errs.CardFull),
		errors.Is(err, errs.CameraStolen):
		return ReactionVisit

	// Something that may well work later on.
	case errors.Is(err, errs.StationBusy),
		errors.Is(err, errs.WeatherClosed),
		errors.Is(err, errs.Cancelled):
		return ReactionRetry

	// Something a person has to look at.
	case errors.Is(err, errs.HabitatClosed),
		errors.Is(err, errs.PatientClosed),
		errors.Is(err, errs.NoWarden):
		return ReactionHandOff

	default:
		return ReactionRefuse
	}
}

// Retryable reports whether a failure is worth another go.
func Retryable(err error) bool {
	return Of(err) == ReactionRetry
}

// NeedsAVisit reports whether a failure means somebody has to walk out there.
func NeedsAVisit(err error) bool {
	return Of(err) == ReactionVisit
}

// Note is one line of the triage log.
type Note struct {
	// Code is the code of the outermost failure.
	Code errs.Code `json:"code"`
	// DeepestCode is the code of the innermost failure.
	DeepestCode errs.Code `json:"deepest_code"`
	// Detail is the sentence a warden reads.
	Detail string `json:"detail"`
	// Reaction is what the station does about it.
	Reaction Reaction `json:"reaction"`
	// ReactionLabel is what the log calls that reaction.
	ReactionLabel string `json:"reaction_label"`
	// Missing reports whether the failure says something was not there.
	Missing bool `json:"missing"`
}

// NoteOf builds one line of the triage log out of a failure.
func NoteOf(err error) Note {
	reaction := Of(err)
	return Note{
		Code:          errs.CodeOf(err),
		DeepestCode:   errs.Deepest(err),
		Detail:        errs.DetailOf(err),
		Reaction:      reaction,
		ReactionLabel: ReactionLabel(reaction),
		Missing:       errs.Missing(err),
	}
}

// Tally is how many failures got one reaction.
type Tally struct {
	Reaction Reaction `json:"reaction"`
	// Label is what the log calls the reaction.
	Label string `json:"label"`
	// Failures is how many failures got it.
	Failures int `json:"failures"`
}

// Tallies counts a batch of failures up per reaction, least work first.
func Tallies(failures []error) []Tally {
	counts := map[Reaction]int{}
	for _, err := range failures {
		counts[Of(err)]++
	}
	out := make([]Tally, 0, len(reactionLabels))
	for _, reaction := range Reactions() {
		out = append(out, Tally{
			Reaction: reaction,
			Label:    ReactionLabel(reaction),
			Failures: counts[reaction],
		})
	}
	return out
}

// Worst returns the reaction that needs the most work of a batch of failures, or
// ReactionNone for a batch that holds none.
func Worst(failures []error) Reaction {
	order := Reactions()
	rank := map[Reaction]int{}
	for i, reaction := range order {
		rank[reaction] = i
	}
	worst := ReactionNone
	for _, err := range failures {
		if reaction := Of(err); rank[reaction] > rank[worst] {
			worst = reaction
		}
	}
	return worst
}

// Codes returns the codes of a batch of failures, once each, sorted.
func Codes(failures []error) []errs.Code {
	seen := map[errs.Code]bool{}
	out := make([]errs.Code, 0, len(failures))
	for _, err := range failures {
		code := errs.CodeOf(err)
		if code == "" || seen[code] {
			continue
		}
		seen[code] = true
		out = append(out, code)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

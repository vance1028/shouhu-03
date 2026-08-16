package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"shouhu/internal/api"
	"shouhu/internal/census"
	"shouhu/internal/grid"
	"shouhu/internal/report"
	"shouhu/internal/rescue"
	"shouhu/internal/seed"
	"shouhu/internal/store"
	"shouhu/internal/sweep"
	"shouhu/internal/worklist"
)

// newServer builds a server on the demo data set.
func newServer(t *testing.T) (*api.Server, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	grids := grid.New(st)
	censuses := census.New(st)
	rescues := rescue.New(st)
	worklists := worklist.New(st, grids)
	sweeps := sweep.New(st)

	return api.NewServer(api.Deps{
		Store:    st,
		Grid:     grids,
		Census:   censuses,
		Rescue:   rescues,
		Worklist: worklists,
		Sweep:    sweeps,
		Report:   report.New(st, grids, censuses, rescues, worklists),
	}), st
}

// do runs one request without a warden header.
func do(t *testing.T, server *api.Server, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, server, method, target, body, "")
}

// asWarden runs one request as a named warden.
func asWarden(t *testing.T, server *api.Server, method, target, body, warden string) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, server, method, target, body, warden)
}

// send runs one request, putting a warden header on it when one is given.
func send(t *testing.T, server *api.Server, method, target, body, warden string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if warden != "" {
		req.Header.Set(api.WardenHeader, warden)
	}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	return rec
}

// getJSON runs a GET and decodes the response into target.
func getJSON(t *testing.T, server *api.Server, path string, target any) *httptest.ResponseRecorder {
	t.Helper()
	rec := do(t, server, http.MethodGet, path, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s answered %d: %s", path, rec.Code, rec.Body.String())
	}
	if target != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), target); err != nil {
			t.Fatalf("GET %s: decode %s: %v", path, rec.Body.String(), err)
		}
	}
	return rec
}

// postJSON runs a POST as a warden and insists on a status code.
func postJSON(t *testing.T, server *api.Server, path, body, warden string, want int, target any) *httptest.ResponseRecorder {
	t.Helper()
	rec := asWarden(t, server, http.MethodPost, path, body, warden)
	if rec.Code != want {
		t.Fatalf("POST %s answered %d, want %d: %s", path, rec.Code, want, rec.Body.String())
	}
	if target != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), target); err != nil {
			t.Fatalf("POST %s: decode %s: %v", path, rec.Body.String(), err)
		}
	}
	return rec
}

// errorBody is the shape the server writes for a failure.
type errorBody struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

// decodeError decodes a failure response.
func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorBody {
	t.Helper()
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode the failure %s: %v", rec.Body.String(), err)
	}
	return body
}

// listBody is the shape the server writes for a listing.
type listBody struct {
	Count int             `json:"count"`
	Items json.RawMessage `json:"items"`
}

// holds reports whether text carries want.
func holds(text, want string) bool {
	return strings.Contains(text, want)
}

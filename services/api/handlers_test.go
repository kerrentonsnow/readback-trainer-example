package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeStore struct{ saved []Attempt }

func (f *fakeStore) Ping(context.Context) error { return nil }
func (f *fakeStore) Scenarios(context.Context) ([]Scenario, error) {
	return []Scenario{{ID: "s1"}}, nil
}
func (f *fakeStore) Attempts(context.Context) ([]Attempt, error) { return f.saved, nil }
func (f *fakeStore) Scenario(_ context.Context, id string) (Scenario, error) {
	if id != "s1" {
		return Scenario{}, errNotFound
	}
	return Scenario{ID: "s1", Clearance: "climb"}, nil
}
func (f *fakeStore) SaveAttempt(_ context.Context, a *Attempt) error {
	a.ID = 1
	f.saved = append(f.saved, *a)
	return nil
}

type fakeServices struct {
	heard string
	err   error
}

func (f *fakeServices) Synthesize(context.Context, string) ([]byte, error) {
	return []byte("RIFF"), f.err
}
func (f *fakeServices) Transcribe(context.Context, []byte) (string, error) { return f.heard, f.err }
func (f *fakeServices) Evaluate(_ context.Context, _ Scenario, t string) (Evaluation, error) {
	return Evaluation{Passed: true, Score: 100, Results: json.RawMessage("[]")}, f.err
}

func TestCreateAttempt(t *testing.T) {
	tests := []struct {
		name, id, contentType, body, heard string
		svcErr                             error
		status, saved                      int
	}{
		{"spoken", "s1", "audio/wav", "RIFF", "climbing five thousand", nil, http.StatusCreated, 1},
		{"typed", "s1", "application/json", `{"text":"climbing"}`, "", nil, http.StatusCreated, 1},
		{"unknown scenario", "nope", "audio/wav", "RIFF", "x", nil, http.StatusNotFound, 0},
		{"silence", "s1", "audio/wav", "RIFF", "  ", nil, http.StatusUnprocessableEntity, 0},
		{"bad JSON", "s1", "application/json", "{", "", nil, http.StatusBadRequest, 0},
		{"speech down", "s1", "audio/wav", "RIFF", "", errors.New("down"), http.StatusBadGateway, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			h := newHandler(store, &fakeServices{tc.heard, tc.svcErr})
			req := httptest.NewRequest("POST", "/api/scenarios/"+tc.id+"/attempts", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", tc.contentType)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Errorf("status = %d, want %d: %s", rec.Code, tc.status, rec.Body)
			}
			if len(store.saved) != tc.saved {
				t.Errorf("saved %d attempts, want %d", len(store.saved), tc.saved)
			}
			if rec.Header().Get("X-Request-ID") == "" {
				t.Error("missing request ID")
			}
		})
	}
}

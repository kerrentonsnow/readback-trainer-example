package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const maxAudioBytes = 5 << 20 // 5 MB, about two minutes of 16 kHz speech

// Store and Services are interfaces so tests can swap in fakes.
type Store interface {
	Scenarios(ctx context.Context) ([]Scenario, error)
	Scenario(ctx context.Context, id string) (Scenario, error)
	SaveAttempt(ctx context.Context, a *Attempt) error
	Attempts(ctx context.Context) ([]Attempt, error)
	Ping(ctx context.Context) error
}

type Services interface {
	Synthesize(ctx context.Context, text string) ([]byte, error)
	Transcribe(ctx context.Context, wav []byte) (string, error)
	Evaluate(ctx context.Context, s Scenario, transcript string) (Evaluation, error)
}

type server struct {
	store Store
	svc   Services
}

func newHandler(store Store, svc Services) http.Handler {
	s := &server{store, svc}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /api/scenarios", s.listScenarios)
	mux.HandleFunc("GET /api/scenarios/{id}/audio", s.scenarioAudio)
	mux.HandleFunc("POST /api/scenarios/{id}/attempts", s.createAttempt)
	mux.HandleFunc("GET /api/attempts", s.listAttempts)
	return withLogging(mux)
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Ping(r.Context()); err != nil {
		fail(w, r, http.StatusServiceUnavailable, "database unavailable", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) listScenarios(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.Scenarios(r.Context())
	if err != nil {
		fail(w, r, http.StatusInternalServerError, "could not load scenarios", err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *server) scenarioAudio(w http.ResponseWriter, r *http.Request) {
	sc, ok := s.findScenario(w, r)
	if !ok {
		return
	}
	wav, err := s.svc.Synthesize(r.Context(), sc.Clearance)
	if err != nil {
		fail(w, r, http.StatusBadGateway, "speech service unavailable", err)
		return
	}
	w.Header().Set("Content-Type", "audio/wav")
	_, _ = w.Write(wav)
}

// createAttempt is the main flow: audio in, transcript, evaluation, save, result out.
func (s *server) createAttempt(w http.ResponseWriter, r *http.Request) {
	sc, ok := s.findScenario(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAudioBytes))
	if err != nil {
		fail(w, r, http.StatusRequestEntityTooLarge, "recording is too long", err)
		return
	}

	var transcript string
	if strings.HasPrefix(r.Header.Get("Content-Type"), "audio/wav") {
		transcript, err = s.svc.Transcribe(r.Context(), body)
		if err != nil {
			fail(w, r, http.StatusBadGateway, "speech service unavailable", err)
			return
		}
	} else {
		var in struct{ Text string }
		if err := json.Unmarshal(body, &in); err != nil {
			fail(w, r, http.StatusBadRequest, "send audio/wav or JSON with a text field", err)
			return
		}
		transcript = in.Text
	}
	transcript = strings.TrimSpace(transcript)
	if transcript == "" {
		fail(w, r, http.StatusUnprocessableEntity, "no speech was heard", nil)
		return
	}

	eval, err := s.svc.Evaluate(r.Context(), sc, transcript)
	if err != nil {
		fail(w, r, http.StatusBadGateway, "coach service unavailable", err)
		return
	}
	a := Attempt{ScenarioID: sc.ID, Transcript: transcript, Evaluation: eval}
	if err := s.store.SaveAttempt(r.Context(), &a); err != nil {
		fail(w, r, http.StatusInternalServerError, "could not save the attempt", err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (s *server) listAttempts(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.Attempts(r.Context())
	if err != nil {
		fail(w, r, http.StatusInternalServerError, "could not load attempts", err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *server) findScenario(w http.ResponseWriter, r *http.Request) (Scenario, bool) {
	sc, err := s.store.Scenario(r.Context(), r.PathValue("id"))
	if errors.Is(err, errNotFound) {
		fail(w, r, http.StatusNotFound, "no such scenario", nil)
		return sc, false
	}
	if err != nil {
		fail(w, r, http.StatusInternalServerError, "could not load the scenario", err)
		return sc, false
	}
	return sc, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// fail logs the detail for us and sends the user a safe message.
func fail(w http.ResponseWriter, r *http.Request, status int, msg string, err error) {
	if err != nil {
		slog.Error(msg, "request_id", requestID(r.Context()), "error", err)
	}
	writeJSON(w, status, map[string]string{"error": msg})
}

type ctxKey struct{}

func requestID(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(s int) { r.status = s; r.ResponseWriter.WriteHeader(s) }

// withLogging gives each request an ID that follows it into every service.
func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := rand.Text()[:12]
		w.Header().Set("X-Request-ID", id)
		rec := &statusRecorder{w, http.StatusOK}
		start := time.Now()
		next.ServeHTTP(rec, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
		if r.URL.Path != "/healthz" {
			slog.Info("request", "request_id", id, "method", r.Method, "path", r.URL.Path,
				"status", rec.status, "ms", time.Since(start).Milliseconds())
		}
	})
}

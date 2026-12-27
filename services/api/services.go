package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// httpServices calls the speech and coach services over HTTP.
type httpServices struct {
	speechURL, coachURL string
	client              *http.Client
}

func (h *httpServices) post(ctx context.Context, url, contentType string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Request-ID", requestID(ctx))
	resp, err := h.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned %d: %.200s", url, resp.StatusCode, out)
	}
	return out, nil
}

func (h *httpServices) Synthesize(ctx context.Context, text string) ([]byte, error) {
	body, _ := json.Marshal(map[string]string{"text": text})
	return h.post(ctx, h.speechURL+"/synthesize", "application/json", body)
}

func (h *httpServices) Transcribe(ctx context.Context, wav []byte) (string, error) {
	out, err := h.post(ctx, h.speechURL+"/transcribe", "audio/wav", wav)
	if err != nil {
		return "", err
	}
	var r struct{ Text string }
	err = json.Unmarshal(out, &r)
	return r.Text, err
}

func (h *httpServices) Evaluate(ctx context.Context, s Scenario, transcript string) (Evaluation, error) {
	var e Evaluation
	body, _ := json.Marshal(map[string]any{
		"clearance": s.Clearance, "transcript": transcript, "elements": s.Elements,
	})
	out, err := h.post(ctx, h.coachURL+"/evaluate", "application/json", body)
	if err != nil {
		return e, err
	}
	err = json.Unmarshal(out, &e)
	return e, err
}

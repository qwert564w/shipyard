package webhook

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

type fakeSink struct {
	events []Event
	err    error
}

func (f *fakeSink) Submit(_ context.Context, ev Event) error {
	if f.err != nil {
		return f.err
	}
	f.events = append(f.events, ev)
	return nil
}

func pullRequestBody(action string, number int, repo, sha string) []byte {
	return fmt.Appendf(nil,
		`{"action":%q,"number":%d,"pull_request":{"head":{"sha":%q}},"repository":{"full_name":%q}}`,
		action, number, sha, repo)
}

func TestHandler(t *testing.T) {
	secret := []byte("s3cret")
	deploy := Event{DeliveryID: "delivery-1", Action: ActionDeploy, Repo: "acme/shop", PRNumber: 42, HeadSHA: "abc123"}
	teardown := Event{DeliveryID: "delivery-1", Action: ActionTeardown, Repo: "acme/shop", PRNumber: 42, HeadSHA: "abc123"}

	tests := []struct {
		name       string
		method     string
		event      string
		body       []byte
		signature  string
		sinkErr    error
		wantStatus int
		wantEvents []Event
	}{
		{name: "opened deploys", event: "pull_request", body: pullRequestBody("opened", 42, "acme/shop", "abc123"), wantStatus: http.StatusAccepted, wantEvents: []Event{deploy}},
		{name: "reopened deploys", event: "pull_request", body: pullRequestBody("reopened", 42, "acme/shop", "abc123"), wantStatus: http.StatusAccepted, wantEvents: []Event{deploy}},
		{name: "synchronize deploys", event: "pull_request", body: pullRequestBody("synchronize", 42, "acme/shop", "abc123"), wantStatus: http.StatusAccepted, wantEvents: []Event{deploy}},
		{name: "closed tears down", event: "pull_request", body: pullRequestBody("closed", 42, "acme/shop", "abc123"), wantStatus: http.StatusAccepted, wantEvents: []Event{teardown}},
		{name: "closed without sha still tears down", event: "pull_request", body: pullRequestBody("closed", 42, "acme/shop", ""), wantStatus: http.StatusAccepted, wantEvents: []Event{{DeliveryID: "delivery-1", Action: ActionTeardown, Repo: "acme/shop", PRNumber: 42}}},
		{name: "irrelevant action ignored", event: "pull_request", body: pullRequestBody("labeled", 42, "acme/shop", "abc123"), wantStatus: http.StatusAccepted},
		{name: "ping", event: "ping", body: []byte(`{"zen":"x"}`), wantStatus: http.StatusOK},
		{name: "unsupported event ignored", event: "issues", body: []byte(`{}`), wantStatus: http.StatusAccepted},
		{name: "bad signature", event: "pull_request", body: pullRequestBody("opened", 42, "acme/shop", "abc123"), signature: "sha256=deadbeef", wantStatus: http.StatusUnauthorized},
		{name: "wrong method", method: http.MethodGet, event: "pull_request", body: nil, wantStatus: http.StatusMethodNotAllowed},
		{name: "malformed json", event: "pull_request", body: []byte(`{`), wantStatus: http.StatusBadRequest},
		{name: "zero pr number", event: "pull_request", body: pullRequestBody("opened", 0, "acme/shop", "abc123"), wantStatus: http.StatusBadRequest},
		{name: "path traversal repo", event: "pull_request", body: pullRequestBody("opened", 42, "../etc/passwd", "abc123"), wantStatus: http.StatusBadRequest},
		{name: "repo without owner", event: "pull_request", body: pullRequestBody("opened", 42, "shop", "abc123"), wantStatus: http.StatusBadRequest},
		{name: "deploy without sha", event: "pull_request", body: pullRequestBody("opened", 42, "acme/shop", ""), wantStatus: http.StatusBadRequest},
		{name: "sink failure", event: "pull_request", body: pullRequestBody("opened", 42, "acme/shop", "abc123"), sinkErr: errors.New("queue full"), wantStatus: http.StatusServiceUnavailable},
		{name: "oversized body", event: "pull_request", body: bytes.Repeat([]byte("a"), maxBodyBytes+1), wantStatus: http.StatusRequestEntityTooLarge},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sink := &fakeSink{err: tc.sinkErr}
			h := NewHandler(secret, sink, slog.New(slog.NewJSONHandler(io.Discard, nil)))

			method := tc.method
			if method == "" {
				method = http.MethodPost
			}
			req := httptest.NewRequest(method, "/webhook", bytes.NewReader(tc.body))
			req.Header.Set("X-GitHub-Event", tc.event)
			req.Header.Set("X-GitHub-Delivery", "delivery-1")
			signature := tc.signature
			if signature == "" {
				signature = Sign(secret, tc.body)
			}
			req.Header.Set("X-Hub-Signature-256", signature)

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if !slices.Equal(sink.events, tc.wantEvents) {
				t.Fatalf("events = %+v, want %+v", sink.events, tc.wantEvents)
			}
		})
	}
}

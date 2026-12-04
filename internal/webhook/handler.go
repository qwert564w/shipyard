package webhook

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

const maxBodyBytes = 5 << 20

type Sink interface {
	Submit(ctx context.Context, ev Event) error
}

type Handler struct {
	secret []byte
	sink   Sink
	log    *slog.Logger
}

func NewHandler(secret []byte, sink Sink, log *slog.Logger) *Handler {
	return &Handler{secret: secret, sink: sink, log: log}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	deliveryID := r.Header.Get("X-GitHub-Delivery")

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "cannot read body", http.StatusBadRequest)
		return
	}

	if err := VerifySignature(h.secret, body, r.Header.Get("X-Hub-Signature-256")); err != nil {
		h.log.WarnContext(ctx, "webhook signature rejected", "delivery_id", deliveryID)
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}

	switch r.Header.Get("X-GitHub-Event") {
	case "ping":
		w.WriteHeader(http.StatusOK)
	case "pull_request":
		h.handlePullRequest(ctx, w, deliveryID, body)
	default:
		w.WriteHeader(http.StatusAccepted)
	}
}

func (h *Handler) handlePullRequest(ctx context.Context, w http.ResponseWriter, deliveryID string, body []byte) {
	ev, relevant, err := parsePullRequest(deliveryID, body)
	if err != nil {
		h.log.WarnContext(ctx, "webhook payload rejected", "delivery_id", deliveryID, "error", err)
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	if !relevant {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	if err := h.sink.Submit(ctx, ev); err != nil {
		h.log.ErrorContext(ctx, "webhook submit failed", "delivery_id", deliveryID, "error", err)
		http.Error(w, "temporarily unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

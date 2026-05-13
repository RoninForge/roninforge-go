// Correct sample. Use as a starting template.
//
// Demonstrates:
// - context-first signature, ctx threaded from r.Context()
// - errors.Is on the chained error
// - structured slog with context
// - http.ServeMux path values (1.22+)
// - response body close via the client
// - no panic, no init, no ioutil, no interface{}
package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"example.com/good/internal/fetcher"
)

// Fetcher is the minimum surface the handler needs.
// Accepting an interface keeps tests free of HTTP stubs.
type Fetcher interface {
	Get(ctx context.Context, id string) ([]byte, error)
}

type Handler struct {
	client Fetcher
}

func New(c Fetcher) *Handler {
	return &Handler{client: c}
}

func (h *Handler) Fetch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx := r.Context()

	body, err := h.client.Get(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, context.Canceled):
			return
		case errors.Is(err, fetcher.ErrNotFound):
			http.Error(w, "not found", http.StatusNotFound)
			return
		default:
			slog.ErrorContext(ctx, "fetch failed", "id", id, "err", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}

	slog.InfoContext(ctx, "fetched", "id", id, "bytes", len(body))
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(body); err != nil {
		slog.WarnContext(ctx, "write response", "err", err)
	}
}

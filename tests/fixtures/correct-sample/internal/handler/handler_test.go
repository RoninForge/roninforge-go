// Correct sample. Table-driven test using httptest and r.SetPathValue (1.22+).
package handler

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/good/internal/fetcher"
)

type fakeFetcher struct {
	get func(ctx context.Context, id string) ([]byte, error)
}

func (f fakeFetcher) Get(ctx context.Context, id string) ([]byte, error) {
	return f.get(ctx, id)
}

func TestFetch(t *testing.T) {
	cases := []struct {
		name     string
		id       string
		get      func(ctx context.Context, id string) ([]byte, error)
		wantCode int
		wantBody string
	}{
		{
			name:     "ok",
			id:       "42",
			get:      func(context.Context, string) ([]byte, error) { return []byte(`{"id":"42"}`), nil },
			wantCode: 200,
			wantBody: `{"id":"42"}`,
		},
		{
			name:     "notfound",
			id:       "missing",
			get:      func(context.Context, string) ([]byte, error) { return nil, fetcher.ErrNotFound },
			wantCode: 404,
		},
		{
			name:     "internal",
			id:       "broken",
			get:      func(context.Context, string) ([]byte, error) { return nil, errors.New("boom") },
			wantCode: 500,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := New(fakeFetcher{get: tc.get})

			req := httptest.NewRequest("GET", "/fetch/"+tc.id, nil)
			req.SetPathValue("id", tc.id)
			rec := httptest.NewRecorder()

			h.Fetch(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("got %d, want %d", rec.Code, tc.wantCode)
			}
			if tc.wantBody != "" && !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Fatalf("body = %q, want substring %q", rec.Body.String(), tc.wantBody)
			}
		})
	}
}

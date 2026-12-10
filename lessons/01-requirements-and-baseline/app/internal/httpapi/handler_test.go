package httpapi

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/shortener/internal/link"
)

const testBaseURL = "http://short.test"

// fakeStore is a link.Store and a Pinger in memory.
type fakeStore struct {
	links map[string]string
	err   error
}

func (s *fakeStore) CreateLink(_ context.Context, code, url string) (link.Link, error) {
	if s.err != nil {
		return link.Link{}, s.err
	}
	s.links[code] = url
	return link.Link{Code: code, URL: url}, nil
}

func (s *fakeStore) FindURL(_ context.Context, code string) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	url, ok := s.links[code]
	if !ok {
		return "", link.ErrNotFound
	}
	return url, nil
}

func (s *fakeStore) Ping(context.Context) error {
	return s.err
}

func newTestHandler(store *fakeStore) http.Handler {
	logger := slog.New(slog.DiscardHandler)
	return New(link.NewService(store), store, testBaseURL, logger)
}

func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
	return rec
}

func TestCreateLink(t *testing.T) {
	store := &fakeStore{links: make(map[string]string)}
	rec := do(t, newTestHandler(store), http.MethodPost, "/links", `{"url": "https://go.dev/doc"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	var got linkResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got.Code) != link.CodeLength {
		t.Errorf("code = %q, want %d characters", got.Code, link.CodeLength)
	}
	if want := testBaseURL + "/" + got.Code; got.ShortURL != want {
		t.Errorf("short_url = %q, want %q", got.ShortURL, want)
	}
	if got.URL != "https://go.dev/doc" {
		t.Errorf("url = %q, want the url that was sent", got.URL)
	}
	if rec.Header().Get("Location") != got.ShortURL {
		t.Errorf("Location = %q, want %q", rec.Header().Get("Location"), got.ShortURL)
	}
	if store.links[got.Code] != "https://go.dev/doc" {
		t.Errorf("the link was not saved under code %q", got.Code)
	}
}

func TestCreateLinkRejectsBadRequests(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{name: "not JSON", body: "hello", wantStatus: http.StatusBadRequest},
		{name: "empty body", body: "", wantStatus: http.StatusBadRequest},
		{name: "unknown field", body: `{"link": "https://go.dev"}`, wantStatus: http.StatusBadRequest},
		{name: "wrong type", body: `{"url": 42}`, wantStatus: http.StatusBadRequest},
		{name: "missing url", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "scheme not allowed", body: `{"url": "ftp://example.com"}`, wantStatus: http.StatusBadRequest},
		{name: "two JSON values", body: `{"url": "https://go.dev"} {}`, wantStatus: http.StatusBadRequest},
		{name: "body too large", body: `{"url": "https://go.dev/` + strings.Repeat("a", maxBodyBytes) + `"}`, wantStatus: http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{links: make(map[string]string)}
			rec := do(t, newTestHandler(store), http.MethodPost, "/links", tt.body)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d; body: %s", rec.Code, tt.wantStatus, rec.Body)
			}
			var got errorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got.Error == "" {
				t.Errorf("body = %s, want a JSON object with an error message", rec.Body)
			}
			if len(store.links) != 0 {
				t.Errorf("a bad request saved a link: %v", store.links)
			}
		})
	}
}

func TestCreateLinkHidesInternalErrors(t *testing.T) {
	store := &fakeStore{err: errors.New("connection refused to 10.0.0.7:5432")}
	rec := do(t, newTestHandler(store), http.MethodPost, "/links", `{"url": "https://go.dev"}`)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rec.Body.String(), "10.0.0.7") {
		t.Errorf("body = %s, it shows internal details to the client", rec.Body)
	}
}

func TestRedirect(t *testing.T) {
	tests := []struct {
		name         string
		target       string
		storeErr     error
		wantStatus   int
		wantLocation string
	}{
		{name: "known code", target: "/abc1234", wantStatus: http.StatusFound, wantLocation: "https://go.dev/doc"},
		{name: "unknown code", target: "/zzzzzzz", wantStatus: http.StatusNotFound},
		{name: "not a code", target: "/favicon.ico", wantStatus: http.StatusNotFound},
		{name: "database error", target: "/abc1234", storeErr: errors.New("down"), wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{links: map[string]string{"abc1234": "https://go.dev/doc"}, err: tt.storeErr}
			rec := do(t, newTestHandler(store), http.MethodGet, tt.target, "")

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d; body: %s", rec.Code, tt.wantStatus, rec.Body)
			}
			if got := rec.Header().Get("Location"); got != tt.wantLocation {
				t.Errorf("Location = %q, want %q", got, tt.wantLocation)
			}
		})
	}
}

func TestHealth(t *testing.T) {
	tests := []struct {
		name       string
		pingErr    error
		wantStatus int
	}{
		{name: "database answers", wantStatus: http.StatusOK},
		{name: "database is down", pingErr: errors.New("down"), wantStatus: http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, newTestHandler(&fakeStore{err: tt.pingErr}), http.MethodGet, "/healthz", "")
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
		})
	}
}

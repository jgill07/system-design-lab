package link

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{name: "https", raw: "https://go.dev/doc"},
		{name: "http with query", raw: "http://example.com/search?q=go"},
		{name: "longest allowed", raw: "https://example.com/" + strings.Repeat("a", MaxURLLength-len("https://example.com/"))},
		{name: "empty", raw: "", wantErr: true},
		{name: "too long", raw: "https://example.com/" + strings.Repeat("a", MaxURLLength), wantErr: true},
		{name: "no scheme", raw: "example.com", wantErr: true},
		{name: "javascript scheme", raw: "javascript:alert(1)", wantErr: true},
		{name: "file scheme", raw: "file:///etc/passwd", wantErr: true},
		{name: "no host", raw: "https:///path", wantErr: true},
		{name: "not well formed", raw: "https://exa mple.com", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateURL(tt.raw)
			if tt.wantErr && !errors.Is(err, ErrInvalidURL) {
				t.Errorf("ValidateURL() error = %v, want ErrInvalidURL", err)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("ValidateURL() error = %v, want nil", err)
			}
		})
	}
}

func TestNewCode(t *testing.T) {
	seen := make(map[string]bool)
	for range 1000 {
		code := NewCode()
		if len(code) != CodeLength {
			t.Fatalf("NewCode() = %q, want %d characters", code, CodeLength)
		}
		if strings.Trim(code, alphabet) != "" {
			t.Fatalf("NewCode() = %q, has characters outside the alphabet", code)
		}
		seen[code] = true
	}
	if len(seen) != 1000 {
		t.Errorf("got %d different codes in 1000 calls, want 1000", len(seen))
	}
}

// fakeStore is a Store in memory.
type fakeStore struct {
	taken map[string]bool
	err   error
}

func (s *fakeStore) CreateLink(_ context.Context, code, url string) (Link, error) {
	if s.err != nil {
		return Link{}, s.err
	}
	if s.taken[code] {
		return Link{}, ErrCodeTaken
	}
	return Link{Code: code, URL: url}, nil
}

func (s *fakeStore) FindURL(_ context.Context, code string) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	// In this fake, every taken code points to the same URL.
	if !s.taken[code] {
		return "", ErrNotFound
	}
	return "https://go.dev", nil
}

// codeSequence returns a newCode function that gives the codes in order.
func codeSequence(codes ...string) func() string {
	next := 0
	return func() string {
		code := codes[next%len(codes)]
		next++
		return code
	}
}

func TestServiceResolve(t *testing.T) {
	ctx := context.Background()
	dbDown := errors.New("database is down")

	tests := []struct {
		name    string
		store   *fakeStore
		code    string
		wantURL string
		wantErr error
	}{
		{name: "known code", store: &fakeStore{taken: map[string]bool{"abc1234": true}}, code: "abc1234", wantURL: "https://go.dev"},
		{name: "unknown code", store: &fakeStore{}, code: "abc1234", wantErr: ErrNotFound},
		{name: "database error", store: &fakeStore{err: dbDown}, code: "abc1234", wantErr: dbDown},
		// The store returns an error if it is called, so these three cases
		// also prove that a text that is not a code never reaches it.
		{name: "too short", store: &fakeStore{err: dbDown}, code: "abc", wantErr: ErrNotFound},
		{name: "too long", store: &fakeStore{err: dbDown}, code: "abc12345", wantErr: ErrNotFound},
		{name: "character outside the alphabet", store: &fakeStore{err: dbDown}, code: "abc.ico", wantErr: ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewService(tt.store).Resolve(ctx, tt.code)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Resolve() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.wantURL {
				t.Errorf("Resolve() = %q, want %q", got, tt.wantURL)
			}
		})
	}
}

func TestServiceCreate(t *testing.T) {
	ctx := context.Background()

	t.Run("retries with a new code when the code is taken", func(t *testing.T) {
		svc := NewService(&fakeStore{taken: map[string]bool{"taken01": true, "taken02": true}})
		svc.newCode = codeSequence("taken01", "taken02", "free003")

		got, err := svc.Create(ctx, "https://go.dev")
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if got.Code != "free003" {
			t.Errorf("Create() code = %q, want %q", got.Code, "free003")
		}
	})

	t.Run("stops after the maximum number of attempts", func(t *testing.T) {
		svc := NewService(&fakeStore{taken: map[string]bool{"taken01": true}})
		svc.newCode = codeSequence("taken01")

		if _, err := svc.Create(ctx, "https://go.dev"); err == nil {
			t.Error("Create() error = nil, want an error")
		}
	})

	t.Run("does not retry on other errors", func(t *testing.T) {
		dbDown := errors.New("database is down")
		svc := NewService(&fakeStore{err: dbDown})

		if _, err := svc.Create(ctx, "https://go.dev"); !errors.Is(err, dbDown) {
			t.Errorf("Create() error = %v, want it to wrap %v", err, dbDown)
		}
	})

	t.Run("rejects an invalid url before it calls the store", func(t *testing.T) {
		svc := NewService(&fakeStore{err: errors.New("the store must not be called")})

		if _, err := svc.Create(ctx, "ftp://example.com"); !errors.Is(err, ErrInvalidURL) {
			t.Errorf("Create() error = %v, want ErrInvalidURL", err)
		}
	})
}

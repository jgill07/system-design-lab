package link

import (
	"context"
	"errors"
	"fmt"
)

// maxCodeAttempts limits the retries when a random code is already taken.
// With 3.5 trillion possible codes, even two collisions in a row are very
// rare. Five failures mean that something else is wrong.
const maxCodeAttempts = 5

// Store is what the Service needs from the database.
type Store interface {
	// CreateLink saves a new link. It returns ErrCodeTaken when another link
	// already uses the code.
	CreateLink(ctx context.Context, code, url string) (Link, error)

	// FindURL returns the URL saved under code. It returns ErrNotFound when
	// no link has the code.
	FindURL(ctx context.Context, code string) (string, error)
}

// Service creates links.
type Service struct {
	store   Store
	newCode func() string
}

// NewService returns a Service that saves its links in store.
func NewService(store Store) *Service {
	return &Service{store: store, newCode: NewCode}
}

// Create validates rawURL and saves it under a new random code.
//
// It does not ask the database "is this code free?" first. Two requests could
// both get "yes" and then both insert. The UNIQUE constraint is the only
// guard: we insert, and try a new code if the database refuses.
func (s *Service) Create(ctx context.Context, rawURL string) (Link, error) {
	if err := ValidateURL(rawURL); err != nil {
		return Link{}, err
	}

	for range maxCodeAttempts {
		l, err := s.store.CreateLink(ctx, s.newCode(), rawURL)
		if errors.Is(err, ErrCodeTaken) {
			continue
		}
		if err != nil {
			return Link{}, fmt.Errorf("create link: %w", err)
		}
		return l, nil
	}
	return Link{}, fmt.Errorf("create link: no free code after %d attempts", maxCodeAttempts)
}

// Resolve returns the URL behind code. It returns ErrNotFound when no link
// has the code.
func (s *Service) Resolve(ctx context.Context, code string) (string, error) {
	// A text that cannot be a code never reaches the database. Scanners and
	// browsers ask for paths like /favicon.ico all the time.
	if !IsCode(code) {
		return "", ErrNotFound
	}

	url, err := s.store.FindURL(ctx, code)
	if errors.Is(err, ErrNotFound) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("resolve code: %w", err)
	}
	return url, nil
}

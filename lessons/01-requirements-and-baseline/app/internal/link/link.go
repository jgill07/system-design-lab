// Package link holds the rules of the shortener: what a link is, which URLs
// are accepted and how a short code is made. It knows nothing about HTTP or
// PostgreSQL.
package link

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// MaxURLLength is counted in characters, like the CHECK constraint in
	// db/schema.sql.
	MaxURLLength = 2048

	// CodeLength gives 62^7 (about 3.5 trillion) possible codes.
	CodeLength = 7

	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

var (
	// ErrInvalidURL means the client sent a URL that we do not accept.
	ErrInvalidURL = errors.New("invalid url")

	// ErrCodeTaken means another link already uses the code.
	ErrCodeTaken = errors.New("code is taken")

	// ErrNotFound means no link has the code.
	ErrNotFound = errors.New("link not found")
)

// Link is one short link.
type Link struct {
	Code      string
	URL       string
	CreatedAt time.Time
}

// ValidateURL reports whether raw is a URL that the shortener accepts: an
// absolute http or https URL of at most MaxURLLength characters. The returned
// error wraps ErrInvalidURL and is safe to show to the client.
func ValidateURL(raw string) error {
	if raw == "" {
		return fmt.Errorf("%w: url is empty", ErrInvalidURL)
	}
	if utf8.RuneCountInString(raw) > MaxURLLength {
		return fmt.Errorf("%w: url is longer than %d characters", ErrInvalidURL, MaxURLLength)
	}

	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%w: url is not well formed", ErrInvalidURL)
	}
	// Without this check a link could run code in the browser
	// ("javascript:...") or point to a local file.
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: scheme must be http or https", ErrInvalidURL)
	}
	if u.Host == "" {
		return fmt.Errorf("%w: url has no host", ErrInvalidURL)
	}
	return nil
}

// IsCode reports whether s has the form of a code made by NewCode.
func IsCode(s string) bool {
	return len(s) == CodeLength && strings.Trim(s, alphabet) == ""
}

// NewCode returns a random code of CodeLength characters.
func NewCode() string {
	// A byte has 256 values and the alphabet has 62 characters. 256 is not a
	// multiple of 62, so "b % 62" alone would make the first characters a
	// little more frequent. We only use bytes under 248 (62 × 4).
	const fairLimit = 256 - 256%len(alphabet)

	code := make([]byte, 0, CodeLength)
	buf := make([]byte, CodeLength)
	for len(code) < CodeLength {
		// crypto/rand.Read never returns an error (see its documentation).
		rand.Read(buf)
		for _, b := range buf {
			if int(b) >= fairLimit || len(code) == CodeLength {
				continue
			}
			code = append(code, alphabet[int(b)%len(alphabet)])
		}
	}
	return string(code)
}

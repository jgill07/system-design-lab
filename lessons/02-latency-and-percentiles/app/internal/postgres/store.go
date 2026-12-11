// Package postgres saves links in PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/shortener/internal/link"
)

const (
	// queryTimeout stops a query that takes too long, so a slow database
	// cannot keep requests (and pool connections) busy forever.
	queryTimeout = 2 * time.Second

	// uniqueViolation is the PostgreSQL error code for a broken UNIQUE
	// constraint: https://www.postgresql.org/docs/18/errcodes-appendix.html
	uniqueViolation = "23505"

	// codeConstraint is the name that PostgreSQL gave to UNIQUE (code) in
	// db/schema.sql.
	codeConstraint = "links_code_key"
)

// Store reads and writes links through a connection pool.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore returns a Store that uses pool. The caller closes the pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// CreateLink inserts a new link. It returns link.ErrCodeTaken when another
// link already uses the code.
func (s *Store) CreateLink(ctx context.Context, code, url string) (link.Link, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	// $1 and $2 are parameters: the values travel apart from the SQL text,
	// so a URL can never change the query (SQL injection).
	const query = `
		INSERT INTO links (code, url)
		VALUES ($1, $2)
		RETURNING code, url, created_at`

	var l link.Link
	err := s.pool.QueryRow(ctx, query, code, url).Scan(&l.Code, &l.URL, &l.CreatedAt)
	if isCodeTaken(err) {
		return link.Link{}, link.ErrCodeTaken
	}
	if err != nil {
		return link.Link{}, fmt.Errorf("insert link: %w", err)
	}
	return l, nil
}

// FindURL returns the URL saved under code. It returns link.ErrNotFound when
// no link has the code.
func (s *Store) FindURL(ctx context.Context, code string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	// This query uses the index that UNIQUE (code) created. It asks only
	// for the column that the redirect needs.
	const query = `SELECT url FROM links WHERE code = $1`

	var url string
	err := s.pool.QueryRow(ctx, query, code).Scan(&url)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", link.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("select link: %w", err)
	}
	return url, nil
}

// Ping checks that the database answers.
func (s *Store) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	if err := s.pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}
	return nil
}

func isCodeTaken(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) &&
		pgErr.Code == uniqueViolation &&
		pgErr.ConstraintName == codeConstraint
}

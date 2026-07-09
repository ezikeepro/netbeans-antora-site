// Package store is the data-access layer over PostgreSQL. Each entity has its
// own file; this file holds the shared handle and one-time seeding.
package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ezikeepro/webcam-crm/backend/internal/auth"
	"github.com/ezikeepro/webcam-crm/backend/internal/models"
)

// ErrNotFound is returned when a lookup yields no rows.
var ErrNotFound = errors.New("not found")

// Store wraps the connection pool.
type Store struct {
	db *pgxpool.Pool
}

// New constructs a Store.
func New(db *pgxpool.Pool) *Store { return &Store{db: db} }

// Pool exposes the underlying pool for advanced/transactional callers.
func (s *Store) Pool() *pgxpool.Pool { return s.db }

// EnsureSeed creates a default admin account on first boot so the system is
// immediately usable. Credentials are configurable via env; defaults are
// intended for local development only.
func (s *Store) EnsureSeed(ctx context.Context, adminEmail, adminPassword string) error {
	var count int
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM users WHERE role='admin'`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	hash, err := auth.HashPassword(adminPassword)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(ctx,
		`INSERT INTO users (email, password_hash, role, name, is_active)
		 VALUES ($1,$2,'admin','Studio Admin',TRUE)`,
		adminEmail, hash)
	return err
}

func noRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// role helpers reused across queries
var _ = models.RoleAdmin

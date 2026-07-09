package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/auth"
	"github.com/ezikeepro/webcam-crm/backend/internal/models"
)

// ListProducers returns all producers joined with their user record.
func (s *Store) ListProducers(ctx context.Context) ([]models.Producer, error) {
	rows, err := s.db.Query(ctx,
		`SELECT p.id, p.user_id, p.studio_name, u.name, u.email, p.created_at
		 FROM producers p JOIN users u ON u.id=p.user_id
		 ORDER BY u.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Producer
	for rows.Next() {
		var p models.Producer
		if err := rows.Scan(&p.ID, &p.UserID, &p.StudioName, &p.Name, &p.Email, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetProducer fetches one producer by id.
func (s *Store) GetProducer(ctx context.Context, id uuid.UUID) (*models.Producer, error) {
	p := &models.Producer{}
	err := s.db.QueryRow(ctx,
		`SELECT p.id, p.user_id, p.studio_name, u.name, u.email, p.created_at
		 FROM producers p JOIN users u ON u.id=p.user_id WHERE p.id=$1`, id).
		Scan(&p.ID, &p.UserID, &p.StudioName, &p.Name, &p.Email, &p.CreatedAt)
	if noRows(err) {
		return nil, ErrNotFound
	}
	return p, err
}

// GetProducerByUser resolves the producer row owned by a user (for scoping).
func (s *Store) GetProducerByUser(ctx context.Context, userID uuid.UUID) (*models.Producer, error) {
	p := &models.Producer{}
	err := s.db.QueryRow(ctx,
		`SELECT p.id, p.user_id, p.studio_name, u.name, u.email, p.created_at
		 FROM producers p JOIN users u ON u.id=p.user_id WHERE p.user_id=$1`, userID).
		Scan(&p.ID, &p.UserID, &p.StudioName, &p.Name, &p.Email, &p.CreatedAt)
	if noRows(err) {
		return nil, ErrNotFound
	}
	return p, err
}

// CreateProducer creates a user + producer pair in one transaction.
func (s *Store) CreateProducer(ctx context.Context, email, password, name, studioName string) (*models.Producer, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var userID uuid.UUID
	if err := tx.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, role, name)
		 VALUES ($1,$2,'producer',$3) RETURNING id`, email, hash, name).Scan(&userID); err != nil {
		return nil, err
	}
	var pid uuid.UUID
	if err := tx.QueryRow(ctx,
		`INSERT INTO producers (user_id, studio_name) VALUES ($1,$2) RETURNING id`,
		userID, studioName).Scan(&pid); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetProducer(ctx, pid)
}

// UpdateProducer updates studio name and display name.
func (s *Store) UpdateProducer(ctx context.Context, id uuid.UUID, studioName, name string) (*models.Producer, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var userID uuid.UUID
	err = tx.QueryRow(ctx,
		`UPDATE producers SET studio_name=COALESCE(NULLIF($2,''),studio_name)
		 WHERE id=$1 RETURNING user_id`, id, studioName).Scan(&userID)
	if noRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if name != "" {
		if _, err := tx.Exec(ctx, `UPDATE users SET name=$2 WHERE id=$1`, userID, name); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetProducer(ctx, id)
}

// DeleteProducer removes a producer (cascading to their team).
func (s *Store) DeleteProducer(ctx context.Context, id uuid.UUID) error {
	ct, err := s.db.Exec(ctx,
		`DELETE FROM users WHERE id=(SELECT user_id FROM producers WHERE id=$1)`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

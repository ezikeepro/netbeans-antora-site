package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/models"
)

const modelCols = `id, user_id, producer_id, name, nickname, platform_username, is_active, created_at`

func scanModel(row interface{ Scan(...any) error }) (*models.Model, error) {
	m := &models.Model{}
	err := row.Scan(&m.ID, &m.UserID, &m.ProducerID, &m.Name, &m.Nickname, &m.PlatformUsername, &m.IsActive, &m.CreatedAt)
	return m, err
}

// ListModels returns models, optionally scoped to one producer.
func (s *Store) ListModels(ctx context.Context, producerID *uuid.UUID) ([]models.Model, error) {
	q := `SELECT ` + modelCols + ` FROM models`
	var args []any
	if producerID != nil {
		q += ` WHERE producer_id=$1`
		args = append(args, *producerID)
	}
	q += ` ORDER BY nickname`
	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Model
	for rows.Next() {
		m, err := scanModel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

// GetModel fetches one model.
func (s *Store) GetModel(ctx context.Context, id uuid.UUID) (*models.Model, error) {
	m, err := scanModel(s.db.QueryRow(ctx, `SELECT `+modelCols+` FROM models WHERE id=$1`, id))
	if noRows(err) {
		return nil, ErrNotFound
	}
	return m, err
}

// CreateModel inserts a model belonging to a producer.
func (s *Store) CreateModel(ctx context.Context, producerID uuid.UUID, name, nickname string, platformUsername *string) (*models.Model, error) {
	m, err := scanModel(s.db.QueryRow(ctx,
		`INSERT INTO models (producer_id, name, nickname, platform_username)
		 VALUES ($1,$2,$3,$4) RETURNING `+modelCols,
		producerID, name, nickname, platformUsername))
	return m, err
}

// UpdateModel updates mutable model fields.
func (s *Store) UpdateModel(ctx context.Context, id uuid.UUID, name, nickname string, platformUsername *string, isActive *bool) (*models.Model, error) {
	m, err := scanModel(s.db.QueryRow(ctx,
		`UPDATE models SET
		   name=COALESCE(NULLIF($2,''),name),
		   nickname=COALESCE(NULLIF($3,''),nickname),
		   platform_username=COALESCE($4,platform_username),
		   is_active=COALESCE($5,is_active)
		 WHERE id=$1 RETURNING `+modelCols,
		id, name, nickname, platformUsername, isActive))
	if noRows(err) {
		return nil, ErrNotFound
	}
	return m, err
}

// DeleteModel removes a model.
func (s *Store) DeleteModel(ctx context.Context, id uuid.UUID) error {
	ct, err := s.db.Exec(ctx, `DELETE FROM models WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

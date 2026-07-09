package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/auth"
	"github.com/ezikeepro/webcam-crm/backend/internal/models"
)

const operatorSelect = `SELECT o.id, o.user_id, o.producer_id, o.nickname, u.name, u.email, o.phone, o.is_active, o.created_at
	FROM operators o JOIN users u ON u.id=o.user_id`

func scanOperator(row interface{ Scan(...any) error }) (*models.Operator, error) {
	o := &models.Operator{}
	err := row.Scan(&o.ID, &o.UserID, &o.ProducerID, &o.Nickname, &o.Name, &o.Email, &o.Phone, &o.IsActive, &o.CreatedAt)
	return o, err
}

// ListOperators returns operators, optionally scoped to one producer.
func (s *Store) ListOperators(ctx context.Context, producerID *uuid.UUID) ([]models.Operator, error) {
	q := operatorSelect
	var args []any
	if producerID != nil {
		q += ` WHERE o.producer_id=$1`
		args = append(args, *producerID)
	}
	q += ` ORDER BY o.nickname`
	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Operator
	for rows.Next() {
		o, err := scanOperator(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *o)
	}
	return out, rows.Err()
}

// GetOperator fetches one operator by id.
func (s *Store) GetOperator(ctx context.Context, id uuid.UUID) (*models.Operator, error) {
	o, err := scanOperator(s.db.QueryRow(ctx, operatorSelect+` WHERE o.id=$1`, id))
	if noRows(err) {
		return nil, ErrNotFound
	}
	return o, err
}

// GetOperatorByUser resolves the operator owned by a user (for scoping).
func (s *Store) GetOperatorByUser(ctx context.Context, userID uuid.UUID) (*models.Operator, error) {
	o, err := scanOperator(s.db.QueryRow(ctx, operatorSelect+` WHERE o.user_id=$1`, userID))
	if noRows(err) {
		return nil, ErrNotFound
	}
	return o, err
}

// CreateOperator creates a user + operator pair.
func (s *Store) CreateOperator(ctx context.Context, producerID uuid.UUID, email, password, name, nickname string, phone *string) (*models.Operator, error) {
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
		 VALUES ($1,$2,'operator',$3) RETURNING id`, email, hash, name).Scan(&userID); err != nil {
		return nil, err
	}
	var oid uuid.UUID
	if err := tx.QueryRow(ctx,
		`INSERT INTO operators (user_id, producer_id, nickname, phone)
		 VALUES ($1,$2,$3,$4) RETURNING id`, userID, producerID, nickname, phone).Scan(&oid); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetOperator(ctx, oid)
}

// UpdateOperator updates mutable operator fields.
func (s *Store) UpdateOperator(ctx context.Context, id uuid.UUID, nickname string, phone *string, isActive *bool) (*models.Operator, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	ct, err := tx.Exec(ctx,
		`UPDATE operators SET
		   nickname=COALESCE(NULLIF($2,''),nickname),
		   phone=COALESCE($3,phone),
		   is_active=COALESCE($4,is_active)
		 WHERE id=$1`, id, nickname, phone, isActive)
	if err != nil {
		return nil, err
	}
	if ct.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetOperator(ctx, id)
}

// MoveOperator reassigns an operator to a different producer (Admin only).
func (s *Store) MoveOperator(ctx context.Context, id, newProducerID uuid.UUID) error {
	ct, err := s.db.Exec(ctx, `UPDATE operators SET producer_id=$2 WHERE id=$1`, id, newProducerID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteOperator removes an operator and its user.
func (s *Store) DeleteOperator(ctx context.Context, id uuid.UUID) error {
	ct, err := s.db.Exec(ctx,
		`DELETE FROM users WHERE id=(SELECT user_id FROM operators WHERE id=$1)`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

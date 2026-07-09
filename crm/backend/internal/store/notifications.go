package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/models"
)

// CreateNotification persists an in-app notification and returns it.
func (s *Store) CreateNotification(ctx context.Context, userID uuid.UUID, typ, title, body, channel string, link *string) (*models.Notification, error) {
	n := &models.Notification{}
	err := s.db.QueryRow(ctx,
		`INSERT INTO notifications (user_id, type, title, body, channel, link, sent_at)
		 VALUES ($1,$2,$3,$4,$5,$6, now())
		 RETURNING id, user_id, type, title, body, is_read, channel, link, sent_at, created_at`,
		userID, typ, title, body, channel, link).
		Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Body, &n.IsRead, &n.Channel, &n.Link, &n.SentAt, &n.CreatedAt)
	return n, err
}

// ListNotifications returns a user's notifications, newest first.
func (s *Store) ListNotifications(ctx context.Context, userID uuid.UUID, limit int) ([]models.Notification, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.Query(ctx,
		`SELECT id, user_id, type, title, body, is_read, channel, link, sent_at, created_at
		 FROM notifications WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Notification{}
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Body, &n.IsRead,
			&n.Channel, &n.Link, &n.SentAt, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// UnreadCount returns how many unread notifications a user has.
func (s *Store) UnreadCount(ctx context.Context, userID uuid.UUID) (int, error) {
	var c int
	err := s.db.QueryRow(ctx,
		`SELECT count(*) FROM notifications WHERE user_id=$1 AND NOT is_read`, userID).Scan(&c)
	return c, err
}

// MarkRead marks one notification read (scoped to its owner).
func (s *Store) MarkRead(ctx context.Context, userID, id uuid.UUID) error {
	ct, err := s.db.Exec(ctx,
		`UPDATE notifications SET is_read=TRUE WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// MarkAllRead marks every notification for a user read.
func (s *Store) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	_, err := s.db.Exec(ctx, `UPDATE notifications SET is_read=TRUE WHERE user_id=$1`, userID)
	return err
}

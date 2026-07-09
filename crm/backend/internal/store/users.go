package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/models"
)

const userCols = `id, email, password_hash, role, name, telegram_id, avatar_url, is_active, created_at`

func scanUser(row interface {
	Scan(dest ...any) error
}) (*models.User, error) {
	u := &models.User{}
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.Name,
		&u.TelegramID, &u.AvatarURL, &u.IsActive, &u.CreatedAt)
	return u, err
}

// GetUserByEmail looks up a user for login.
func (s *Store) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	row := s.db.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE email=$1`, email)
	u, err := scanUser(row)
	if noRows(err) {
		return nil, ErrNotFound
	}
	return u, err
}

// GetUser fetches a user by id.
func (s *Store) GetUser(ctx context.Context, id uuid.UUID) (*models.User, error) {
	row := s.db.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id=$1`, id)
	u, err := scanUser(row)
	if noRows(err) {
		return nil, ErrNotFound
	}
	return u, err
}

// CreateUser inserts a user and returns it.
func (s *Store) CreateUser(ctx context.Context, email, passwordHash string, role models.Role, name string) (*models.User, error) {
	row := s.db.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, role, name)
		 VALUES ($1,$2,$3,$4) RETURNING `+userCols,
		email, passwordHash, role, name)
	return scanUser(row)
}

// UpdateUserProfile updates the mutable profile fields of a user.
func (s *Store) UpdateUserProfile(ctx context.Context, id uuid.UUID, name string, avatarURL *string) (*models.User, error) {
	row := s.db.QueryRow(ctx,
		`UPDATE users SET name=COALESCE(NULLIF($2,''),name), avatar_url=COALESCE($3,avatar_url)
		 WHERE id=$1 RETURNING `+userCols, id, name, avatarURL)
	u, err := scanUser(row)
	if noRows(err) {
		return nil, ErrNotFound
	}
	return u, err
}

// SetTelegram links a Telegram chat id to a user.
func (s *Store) SetTelegram(ctx context.Context, id uuid.UUID, telegramID string) error {
	_, err := s.db.Exec(ctx, `UPDATE users SET telegram_id=$2 WHERE id=$1`, id, telegramID)
	return err
}

// GetSettings returns notification settings, creating defaults if absent.
func (s *Store) GetSettings(ctx context.Context, userID uuid.UUID) (*models.UserSettings, error) {
	_, err := s.db.Exec(ctx,
		`INSERT INTO user_settings (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`, userID)
	if err != nil {
		return nil, err
	}
	st := &models.UserSettings{}
	err = s.db.QueryRow(ctx,
		`SELECT user_id, notify_telegram, notify_push, notify_email, telegram_chat_id
		 FROM user_settings WHERE user_id=$1`, userID).
		Scan(&st.UserID, &st.NotifyTelegram, &st.NotifyPush, &st.NotifyEmail, &st.TelegramChatID)
	return st, err
}

// UpdateSettings persists notification preferences.
func (s *Store) UpdateSettings(ctx context.Context, st *models.UserSettings) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO user_settings (user_id, notify_telegram, notify_push, notify_email, telegram_chat_id)
		 VALUES ($1,$2,$3,$4,$5)
		 ON CONFLICT (user_id) DO UPDATE SET
		   notify_telegram=EXCLUDED.notify_telegram,
		   notify_push=EXCLUDED.notify_push,
		   notify_email=EXCLUDED.notify_email,
		   telegram_chat_id=EXCLUDED.telegram_chat_id`,
		st.UserID, st.NotifyTelegram, st.NotifyPush, st.NotifyEmail, st.TelegramChatID)
	return err
}

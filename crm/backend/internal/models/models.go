// Package models defines the core domain entities of the webcam-studio CRM.
package models

import (
	"time"

	"github.com/google/uuid"
)

// Role enumerates the four RBAC roles from the specification.
type Role string

const (
	RoleAdmin    Role = "admin"
	RoleProducer Role = "producer"
	RoleOperator Role = "operator"
	RoleModel    Role = "model"
)

func (r Role) Valid() bool {
	switch r {
	case RoleAdmin, RoleProducer, RoleOperator, RoleModel:
		return true
	}
	return false
}

// ShiftStatus enumerates the lifecycle of a shift.
type ShiftStatus string

const (
	ShiftScheduled ShiftStatus = "scheduled"
	ShiftActive    ShiftStatus = "active"
	ShiftCompleted ShiftStatus = "completed"
	ShiftMissed    ShiftStatus = "missed"
	ShiftLate      ShiftStatus = "late"
)

// User is an authenticated account with a single role.
type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         Role      `json:"role"`
	Name         string    `json:"name"`
	TelegramID   *string   `json:"telegram_id,omitempty"`
	AvatarURL    *string   `json:"avatar_url,omitempty"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
}

// Producer manages a team of operators and models.
type Producer struct {
	ID         uuid.UUID `json:"id"`
	UserID     uuid.UUID `json:"user_id"`
	StudioName string    `json:"studio_name"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	CreatedAt  time.Time `json:"created_at"`
}

// Operator runs streams; scoped to exactly one producer.
type Operator struct {
	ID         uuid.UUID `json:"id"`
	UserID     uuid.UUID `json:"user_id"`
	ProducerID uuid.UUID `json:"producer_id"`
	Nickname   string    `json:"nickname"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Phone      *string   `json:"phone,omitempty"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
}

// Model belongs to a producer and appears on shifts.
type Model struct {
	ID               uuid.UUID  `json:"id"`
	UserID           *uuid.UUID `json:"user_id,omitempty"`
	ProducerID       uuid.UUID  `json:"producer_id"`
	Name             string     `json:"name"`
	Nickname         string     `json:"nickname"`
	PlatformUsername *string    `json:"platform_username,omitempty"`
	IsActive         bool       `json:"is_active"`
	CreatedAt        time.Time  `json:"created_at"`
}

// Shift is a scheduled work slot.
type Shift struct {
	ID          uuid.UUID   `json:"id"`
	ProducerID  uuid.UUID   `json:"producer_id"`
	OperatorID  uuid.UUID   `json:"operator_id"`
	ModelIDs    []uuid.UUID `json:"model_ids"`
	Date        string      `json:"date"`       // YYYY-MM-DD
	StartTime   string      `json:"start_time"` // HH:MM
	EndTime     string      `json:"end_time"`   // HH:MM
	Platform    string      `json:"platform"`
	Status      ShiftStatus `json:"status"`
	ActualStart *time.Time  `json:"actual_start,omitempty"`
	ActualEnd   *time.Time  `json:"actual_end,omitempty"`
	TokensTotal int         `json:"tokens_total"`
	IncomeUSD   float64     `json:"income_usd"`
	Notes       *string     `json:"notes,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`

	// Denormalized display fields (populated on read for convenience).
	OperatorNickname string `json:"operator_nickname,omitempty"`
	ProducerName     string `json:"producer_name,omitempty"`
}

// TokenEvent is a token reading reported by the browser extension.
type TokenEvent struct {
	ID               uuid.UUID `json:"id"`
	ShiftID          uuid.UUID `json:"shift_id"`
	OperatorID       uuid.UUID `json:"operator_id"`
	TokensDelta      int       `json:"tokens_delta"`
	TokensCumulative int       `json:"tokens_cumulative"`
	Platform         string    `json:"platform"`
	RecordedAt       time.Time `json:"recorded_at"`
	CreatedAt        time.Time `json:"created_at"`
}

// Notification is an in-app / multi-channel notification record.
type Notification struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	IsRead    bool       `json:"is_read"`
	Channel   string     `json:"channel"`
	Link      *string    `json:"link,omitempty"`
	SentAt    *time.Time `json:"sent_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// UserSettings stores per-user notification preferences.
type UserSettings struct {
	UserID         uuid.UUID `json:"user_id"`
	NotifyTelegram bool      `json:"notify_telegram"`
	NotifyPush     bool      `json:"notify_push"`
	NotifyEmail    bool      `json:"notify_email"`
	TelegramChatID *string   `json:"telegram_chat_id,omitempty"`
}

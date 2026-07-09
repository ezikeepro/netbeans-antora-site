package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"github.com/google/uuid"
)

// IssueAPIKey generates a new extension API key for an operator, stores only its
// SHA-256 hash, and returns the plaintext key once (shown to the user).
func (s *Store) IssueAPIKey(ctx context.Context, operatorID uuid.UUID, label string) (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	plain := "ext_" + hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(plain))
	hash := hex.EncodeToString(sum[:])
	if _, err := s.db.Exec(ctx,
		`INSERT INTO api_keys (operator_id, key_hash, label) VALUES ($1,$2,$3)`,
		operatorID, hash, label); err != nil {
		return "", err
	}
	return plain, nil
}

// ResolveAPIKey returns the operator id associated with a plaintext key.
func (s *Store) ResolveAPIKey(ctx context.Context, plain string) (uuid.UUID, error) {
	sum := sha256.Sum256([]byte(plain))
	hash := hex.EncodeToString(sum[:])
	var operatorID uuid.UUID
	err := s.db.QueryRow(ctx,
		`UPDATE api_keys SET last_used_at=now() WHERE key_hash=$1 RETURNING operator_id`, hash).
		Scan(&operatorID)
	if noRows(err) {
		return uuid.Nil, ErrNotFound
	}
	return operatorID, err
}

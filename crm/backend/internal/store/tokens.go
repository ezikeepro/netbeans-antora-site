package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/models"
)

// RecordTokens appends a token event from the extension and updates the shift's
// running total. tokensCumulative is the platform-reported session total; the
// delta is derived from the previous cumulative value for this shift.
func (s *Store) RecordTokens(ctx context.Context, shiftID uuid.UUID, tokensCumulative int, platform string, recordedAt time.Time) (*models.TokenEvent, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var operatorID uuid.UUID
	var prevCumulative int
	if err := tx.QueryRow(ctx,
		`SELECT operator_id, tokens_total FROM shifts WHERE id=$1 FOR UPDATE`, shiftID).
		Scan(&operatorID, &prevCumulative); err != nil {
		if noRows(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	delta := tokensCumulative - prevCumulative
	if delta < 0 {
		// Counter reset (e.g. page reload): treat the new reading as pure delta.
		delta = tokensCumulative
	}

	ev := &models.TokenEvent{}
	if err := tx.QueryRow(ctx,
		`INSERT INTO token_events (shift_id, operator_id, tokens_delta, tokens_cumulative, platform, recorded_at)
		 VALUES ($1,$2,$3,$4,$5,$6)
		 RETURNING id, shift_id, operator_id, tokens_delta, tokens_cumulative, platform, recorded_at, created_at`,
		shiftID, operatorID, delta, tokensCumulative, platform, recordedAt).
		Scan(&ev.ID, &ev.ShiftID, &ev.OperatorID, &ev.TokensDelta, &ev.TokensCumulative,
			&ev.Platform, &ev.RecordedAt, &ev.CreatedAt); err != nil {
		return nil, err
	}

	newTotal := tokensCumulative
	if _, err := tx.Exec(ctx,
		`UPDATE shifts SET tokens_total=$2, income_usd=$3,
		   status=CASE WHEN status='scheduled' THEN 'active' ELSE status END,
		   actual_start=COALESCE(actual_start, now()), updated_at=now()
		 WHERE id=$1`, shiftID, newTotal, TokensToUSD(newTotal)); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return ev, nil
}

// SetShiftTokensManual sets a shift's token total directly (manual fallback when
// the operator has no extension installed).
func (s *Store) SetShiftTokensManual(ctx context.Context, shiftID uuid.UUID, tokens int) (*models.Shift, error) {
	ct, err := s.db.Exec(ctx,
		`UPDATE shifts SET tokens_total=$2, income_usd=$3, updated_at=now() WHERE id=$1`,
		shiftID, tokens, TokensToUSD(tokens))
	if err != nil {
		return nil, err
	}
	if ct.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.GetShift(ctx, shiftID)
}

// ShiftBestTokens returns the max token total ever recorded for an operator,
// used to detect a "token record" for the post-shift notification.
func (s *Store) ShiftBestTokens(ctx context.Context, operatorID uuid.UUID, excludeShift uuid.UUID) (int, error) {
	var best int
	err := s.db.QueryRow(ctx,
		`SELECT COALESCE(MAX(tokens_total),0) FROM shifts WHERE operator_id=$1 AND id<>$2`,
		operatorID, excludeShift).Scan(&best)
	return best, err
}

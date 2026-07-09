package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/models"
)

const shiftSelect = `
	SELECT s.id, s.producer_id, s.operator_id, to_char(s.date,'YYYY-MM-DD'),
	       s.start_time, s.end_time, s.platform, s.status, s.actual_start, s.actual_end,
	       s.tokens_total, s.income_usd, s.notes, s.created_at, s.updated_at,
	       o.nickname, u.name
	FROM shifts s
	JOIN operators o ON o.id = s.operator_id
	JOIN users u ON u.id = (SELECT user_id FROM producers WHERE id = s.producer_id)`

func (s *Store) scanShift(ctx context.Context, row interface{ Scan(...any) error }) (*models.Shift, error) {
	sh := &models.Shift{}
	err := row.Scan(&sh.ID, &sh.ProducerID, &sh.OperatorID, &sh.Date, &sh.StartTime, &sh.EndTime,
		&sh.Platform, &sh.Status, &sh.ActualStart, &sh.ActualEnd, &sh.TokensTotal, &sh.IncomeUSD,
		&sh.Notes, &sh.CreatedAt, &sh.UpdatedAt, &sh.OperatorNickname, &sh.ProducerName)
	if err != nil {
		return nil, err
	}
	ids, err := s.modelIDs(ctx, sh.ID)
	if err != nil {
		return nil, err
	}
	sh.ModelIDs = ids
	return sh, nil
}

func (s *Store) modelIDs(ctx context.Context, shiftID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := s.db.Query(ctx, `SELECT model_id FROM shift_models WHERE shift_id=$1`, shiftID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ShiftFilter narrows a shift listing.
type ShiftFilter struct {
	From       string // YYYY-MM-DD inclusive
	To         string // YYYY-MM-DD inclusive
	ProducerID *uuid.UUID
	OperatorID *uuid.UUID
}

// ListShifts returns shifts matching a filter, ordered by date/time.
func (s *Store) ListShifts(ctx context.Context, f ShiftFilter) ([]models.Shift, error) {
	q := shiftSelect + ` WHERE 1=1`
	var args []any
	i := 1
	add := func(clause string, val any) {
		q += clause
		args = append(args, val)
		i++
	}
	if f.From != "" {
		add(" AND s.date >= $"+itoa(i), f.From)
	}
	if f.To != "" {
		add(" AND s.date <= $"+itoa(i), f.To)
	}
	if f.ProducerID != nil {
		add(" AND s.producer_id = $"+itoa(i), *f.ProducerID)
	}
	if f.OperatorID != nil {
		add(" AND s.operator_id = $"+itoa(i), *f.OperatorID)
	}
	q += ` ORDER BY s.date, s.start_time`
	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Shift
	for rows.Next() {
		sh, err := s.scanShift(ctx, rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *sh)
	}
	return out, rows.Err()
}

// GetShift fetches one shift with its models.
func (s *Store) GetShift(ctx context.Context, id uuid.UUID) (*models.Shift, error) {
	sh, err := s.scanShift(ctx, s.db.QueryRow(ctx, shiftSelect+` WHERE s.id=$1`, id))
	if noRows(err) {
		return nil, ErrNotFound
	}
	return sh, err
}

// GetActiveShiftForOperator returns today's non-completed shift for an operator,
// used by the extension to resolve the active shift id.
func (s *Store) GetActiveShiftForOperator(ctx context.Context, operatorID uuid.UUID) (*models.Shift, error) {
	sh, err := s.scanShift(ctx, s.db.QueryRow(ctx,
		shiftSelect+` WHERE s.operator_id=$1 AND s.date=CURRENT_DATE
		 AND s.status IN ('scheduled','active','late')
		 ORDER BY s.start_time LIMIT 1`, operatorID))
	if noRows(err) {
		return nil, ErrNotFound
	}
	return sh, err
}

// CreateShiftInput carries the fields required to create a shift.
type CreateShiftInput struct {
	ProducerID uuid.UUID
	OperatorID uuid.UUID
	ModelIDs   []uuid.UUID
	Date       string
	StartTime  string
	EndTime    string
	Platform   string
	Notes      *string
}

// CreateShift inserts a shift and its model links.
func (s *Store) CreateShift(ctx context.Context, in CreateShiftInput) (*models.Shift, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var id uuid.UUID
	if err := tx.QueryRow(ctx,
		`INSERT INTO shifts (producer_id, operator_id, date, start_time, end_time, platform, notes)
		 VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		in.ProducerID, in.OperatorID, in.Date, in.StartTime, in.EndTime, in.Platform, in.Notes).Scan(&id); err != nil {
		return nil, err
	}
	for _, mid := range in.ModelIDs {
		if _, err := tx.Exec(ctx,
			`INSERT INTO shift_models (shift_id, model_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`,
			id, mid); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetShift(ctx, id)
}

// UpdateShiftInput carries optional fields to patch on a shift.
type UpdateShiftInput struct {
	OperatorID *uuid.UUID
	ModelIDs   *[]uuid.UUID
	Date       *string
	StartTime  *string
	EndTime    *string
	Platform   *string
	Status     *models.ShiftStatus
	Notes      *string
}

// UpdateShift patches provided fields and replaces model links when supplied.
func (s *Store) UpdateShift(ctx context.Context, id uuid.UUID, in UpdateShiftInput) (*models.Shift, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	ct, err := tx.Exec(ctx,
		`UPDATE shifts SET
		   operator_id=COALESCE($2,operator_id),
		   date=COALESCE($3,date),
		   start_time=COALESCE($4,start_time),
		   end_time=COALESCE($5,end_time),
		   platform=COALESCE($6,platform),
		   status=COALESCE($7,status),
		   notes=COALESCE($8,notes),
		   updated_at=now()
		 WHERE id=$1`,
		id, in.OperatorID, in.Date, in.StartTime, in.EndTime, in.Platform, in.Status, in.Notes)
	if err != nil {
		return nil, err
	}
	if ct.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	if in.ModelIDs != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM shift_models WHERE shift_id=$1`, id); err != nil {
			return nil, err
		}
		for _, mid := range *in.ModelIDs {
			if _, err := tx.Exec(ctx,
				`INSERT INTO shift_models (shift_id, model_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`,
				id, mid); err != nil {
				return nil, err
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetShift(ctx, id)
}

// DeleteShift removes a shift.
func (s *Store) DeleteShift(ctx context.Context, id uuid.UUID) error {
	ct, err := s.db.Exec(ctx, `DELETE FROM shifts WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// StartShift marks a shift active with an actual start time.
func (s *Store) StartShift(ctx context.Context, id uuid.UUID) (*models.Shift, error) {
	ct, err := s.db.Exec(ctx,
		`UPDATE shifts SET status='active', actual_start=COALESCE(actual_start, now()), updated_at=now()
		 WHERE id=$1 AND status IN ('scheduled','late')`, id)
	if err != nil {
		return nil, err
	}
	if ct.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.GetShift(ctx, id)
}

// EndShift marks a shift completed with an actual end time.
func (s *Store) EndShift(ctx context.Context, id uuid.UUID) (*models.Shift, error) {
	ct, err := s.db.Exec(ctx,
		`UPDATE shifts SET status='completed', actual_end=now(), updated_at=now()
		 WHERE id=$1 AND status IN ('active','late')`, id)
	if err != nil {
		return nil, err
	}
	if ct.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.GetShift(ctx, id)
}

// LateShiftCandidate is a shift that may need a late/no-show transition.
type LateShiftCandidate struct {
	ShiftID    uuid.UUID
	ProducerID uuid.UUID
	OperatorID uuid.UUID
	Nickname   string
}

// MarkLateShifts flips scheduled shifts to 'late' when their start time passed
// by `grace` minutes with no actual_start. Returns the affected shifts so the
// caller can dispatch notifications.
func (s *Store) MarkLateShifts(ctx context.Context, graceMinutes int) ([]LateShiftCandidate, error) {
	return s.transitionOverdue(ctx, "scheduled", "late", graceMinutes)
}

// MarkNoShows flips late/scheduled shifts to 'missed' after `grace` minutes.
func (s *Store) MarkNoShows(ctx context.Context, graceMinutes int) ([]LateShiftCandidate, error) {
	return s.transitionOverdue(ctx, "late", "missed", graceMinutes)
}

// transitionOverdue moves shifts from one status to another when the local
// start timestamp (date + start_time) is older than now minus grace minutes and
// the operator never checked in.
func (s *Store) transitionOverdue(ctx context.Context, from, to string, graceMinutes int) ([]LateShiftCandidate, error) {
	cutoff := time.Now().Add(-time.Duration(graceMinutes) * time.Minute)
	rows, err := s.db.Query(ctx, `
		UPDATE shifts s SET status=$2, updated_at=now()
		FROM operators o
		WHERE o.id = s.operator_id
		  AND s.status=$1
		  AND s.actual_start IS NULL
		  AND (s.date + s.start_time::time) <= $3
		  AND s.date = CURRENT_DATE
		RETURNING s.id, s.producer_id, s.operator_id, o.nickname`,
		from, to, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LateShiftCandidate
	for rows.Next() {
		var c LateShiftCandidate
		if err := rows.Scan(&c.ShiftID, &c.ProducerID, &c.OperatorID, &c.Nickname); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpcomingShifts returns shifts starting within the next `withinMinutes` that
// are still scheduled, for "shift starting soon" reminders.
func (s *Store) UpcomingShifts(ctx context.Context, withinMinutes int) ([]LateShiftCandidate, error) {
	rows, err := s.db.Query(ctx, `
		SELECT s.id, s.producer_id, s.operator_id, o.nickname
		FROM shifts s JOIN operators o ON o.id=s.operator_id
		WHERE s.status='scheduled' AND s.date=CURRENT_DATE
		  AND (s.date + s.start_time::time) BETWEEN now() AND now() + ($1 || ' minutes')::interval`,
		itoa(withinMinutes))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LateShiftCandidate
	for rows.Next() {
		var c LateShiftCandidate
		if err := rows.Scan(&c.ShiftID, &c.ProducerID, &c.OperatorID, &c.Nickname); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UserIDForProducer resolves the login user id behind a producer.
func (s *Store) UserIDForProducer(ctx context.Context, producerID uuid.UUID) (uuid.UUID, error) {
	var uid uuid.UUID
	err := s.db.QueryRow(ctx, `SELECT user_id FROM producers WHERE id=$1`, producerID).Scan(&uid)
	if noRows(err) {
		return uuid.Nil, ErrNotFound
	}
	return uid, err
}

// UserIDForOperator resolves the login user id behind an operator.
func (s *Store) UserIDForOperator(ctx context.Context, operatorID uuid.UUID) (uuid.UUID, error) {
	var uid uuid.UUID
	err := s.db.QueryRow(ctx, `SELECT user_id FROM operators WHERE id=$1`, operatorID).Scan(&uid)
	if noRows(err) {
		return uuid.Nil, ErrNotFound
	}
	return uid, err
}

// AdminUserIDs returns all admin user ids for broadcast notifications.
func (s *Store) AdminUserIDs(ctx context.Context) ([]uuid.UUID, error) {
	rows, err := s.db.Query(ctx, `SELECT id FROM users WHERE role='admin' AND is_active`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

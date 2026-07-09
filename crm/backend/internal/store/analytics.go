package store

import (
	"context"

	"github.com/google/uuid"
)

// StudioDashboard aggregates studio-wide KPIs for a date range.
type StudioDashboard struct {
	TotalTokens     int64       `json:"total_tokens"`
	TotalIncomeUSD  float64     `json:"total_income_usd"`
	ActiveShiftsNow int         `json:"active_shifts_now"`
	ShiftsPlanned   int         `json:"shifts_planned"`
	ShiftsCompleted int         `json:"shifts_completed"`
	ShiftsMissed    int         `json:"shifts_missed"`
	ShiftsLate      int         `json:"shifts_late"`
	CompletionRate  float64     `json:"completion_rate"`
	AvgOnlineMin    float64     `json:"avg_online_minutes"`
	TopOperators    []LeaderRow `json:"top_operators"`
	TopModels       []LeaderRow `json:"top_models"`
	TokensByDay     []DayTokens `json:"tokens_by_day"`
}

// LeaderRow is one entry of a leaderboard.
type LeaderRow struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Tokens    int64     `json:"tokens"`
	IncomeUSD float64   `json:"income_usd"`
	Shifts    int       `json:"shifts"`
}

// DayTokens is a per-day token total for the trend chart.
type DayTokens struct {
	Date   string `json:"date"`
	Tokens int64  `json:"tokens"`
}

// OperatorStats is the operator card payload.
type OperatorStats struct {
	OperatorID   uuid.UUID   `json:"operator_id"`
	Nickname     string      `json:"nickname"`
	ShiftsTotal  int         `json:"shifts_total"`
	ShiftsWorked int         `json:"shifts_worked"`
	ShiftsMissed int         `json:"shifts_missed"`
	ShiftsLate   int         `json:"shifts_late"`
	TotalTokens  int64       `json:"total_tokens"`
	IncomeUSD    float64     `json:"income_usd"`
	AvgPerShift  float64     `json:"avg_tokens_per_shift"`
	AvgOnlineMin float64     `json:"avg_online_minutes"`
	BestShift    int         `json:"best_shift_tokens"`
	Efficiency   float64     `json:"efficiency_tokens_per_hour"`
	DailySeries  []DayTokens `json:"daily_series"`
}

// scope adds an optional producer filter to an aggregate query.
func producerScope(producerID *uuid.UUID, args *[]any, next *int) string {
	if producerID == nil {
		return ""
	}
	*args = append(*args, *producerID)
	clause := " AND s.producer_id = $" + itoa(*next)
	*next++
	return clause
}

// GetStudioDashboard computes studio KPIs over [from,to], optionally scoped to
// one producer (used to serve the producer dashboard from the same code path).
func (s *Store) GetStudioDashboard(ctx context.Context, from, to string, producerID *uuid.UUID) (*StudioDashboard, error) {
	d := &StudioDashboard{}
	args := []any{from, to}
	next := 3
	scope := producerScope(producerID, &args, &next)

	err := s.db.QueryRow(ctx, `
		SELECT
		  COALESCE(SUM(s.tokens_total),0),
		  COALESCE(SUM(s.income_usd),0),
		  COUNT(*),
		  COUNT(*) FILTER (WHERE s.status='completed'),
		  COUNT(*) FILTER (WHERE s.status='missed'),
		  COUNT(*) FILTER (WHERE s.status='late'),
		  COALESCE(AVG(EXTRACT(EPOCH FROM (s.actual_end - s.actual_start))/60)
		    FILTER (WHERE s.actual_end IS NOT NULL AND s.actual_start IS NOT NULL),0)
		FROM shifts s
		WHERE s.date BETWEEN $1 AND $2`+scope,
		args...).Scan(&d.TotalTokens, &d.TotalIncomeUSD, &d.ShiftsPlanned,
		&d.ShiftsCompleted, &d.ShiftsMissed, &d.ShiftsLate, &d.AvgOnlineMin)
	if err != nil {
		return nil, err
	}
	if d.ShiftsPlanned > 0 {
		d.CompletionRate = float64(d.ShiftsCompleted) / float64(d.ShiftsPlanned) * 100
	}

	// Active right now (independent of range).
	activeArgs := []any{}
	activeNext := 1
	activeScope := producerScope(producerID, &activeArgs, &activeNext)
	if err := s.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM shifts s WHERE s.status='active'`+activeScope, activeArgs...).
		Scan(&d.ActiveShiftsNow); err != nil {
		return nil, err
	}

	ops, err := s.leaderboardOperators(ctx, from, to, producerID, 5)
	if err != nil {
		return nil, err
	}
	d.TopOperators = ops

	mdl, err := s.leaderboardModels(ctx, from, to, producerID, 5)
	if err != nil {
		return nil, err
	}
	d.TopModels = mdl

	days, err := s.tokensByDay(ctx, from, to, producerID)
	if err != nil {
		return nil, err
	}
	d.TokensByDay = days
	return d, nil
}

func (s *Store) leaderboardOperators(ctx context.Context, from, to string, producerID *uuid.UUID, limit int) ([]LeaderRow, error) {
	args := []any{from, to}
	next := 3
	scope := producerScope(producerID, &args, &next)
	args = append(args, limit)
	rows, err := s.db.Query(ctx, `
		SELECT o.id, o.nickname, COALESCE(SUM(s.tokens_total),0),
		       COALESCE(SUM(s.income_usd),0), COUNT(*)
		FROM shifts s JOIN operators o ON o.id=s.operator_id
		WHERE s.date BETWEEN $1 AND $2`+scope+`
		GROUP BY o.id, o.nickname
		ORDER BY 3 DESC LIMIT $`+itoa(next), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LeaderRow{}
	for rows.Next() {
		var r LeaderRow
		if err := rows.Scan(&r.ID, &r.Name, &r.Tokens, &r.IncomeUSD, &r.Shifts); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) leaderboardModels(ctx context.Context, from, to string, producerID *uuid.UUID, limit int) ([]LeaderRow, error) {
	args := []any{from, to}
	next := 3
	scope := producerScope(producerID, &args, &next)
	args = append(args, limit)
	rows, err := s.db.Query(ctx, `
		SELECT m.id, m.nickname, COALESCE(SUM(s.tokens_total),0),
		       COALESCE(SUM(s.income_usd),0), COUNT(DISTINCT s.id)
		FROM shift_models sm
		JOIN shifts s ON s.id=sm.shift_id
		JOIN models m ON m.id=sm.model_id
		WHERE s.date BETWEEN $1 AND $2`+scope+`
		GROUP BY m.id, m.nickname
		ORDER BY 3 DESC LIMIT $`+itoa(next), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LeaderRow{}
	for rows.Next() {
		var r LeaderRow
		if err := rows.Scan(&r.ID, &r.Name, &r.Tokens, &r.IncomeUSD, &r.Shifts); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) tokensByDay(ctx context.Context, from, to string, producerID *uuid.UUID) ([]DayTokens, error) {
	args := []any{from, to}
	next := 3
	scope := producerScope(producerID, &args, &next)
	rows, err := s.db.Query(ctx, `
		SELECT to_char(s.date,'YYYY-MM-DD'), COALESCE(SUM(s.tokens_total),0)
		FROM shifts s
		WHERE s.date BETWEEN $1 AND $2`+scope+`
		GROUP BY s.date ORDER BY s.date`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DayTokens{}
	for rows.Next() {
		var d DayTokens
		if err := rows.Scan(&d.Date, &d.Tokens); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// Leaderboard returns the top operators for a range (public leaderboard endpoint).
func (s *Store) Leaderboard(ctx context.Context, from, to string, producerID *uuid.UUID, limit int) ([]LeaderRow, error) {
	return s.leaderboardOperators(ctx, from, to, producerID, limit)
}

// GetOperatorStats computes the operator card metrics for [from,to].
func (s *Store) GetOperatorStats(ctx context.Context, operatorID uuid.UUID, from, to string) (*OperatorStats, error) {
	st := &OperatorStats{OperatorID: operatorID}
	err := s.db.QueryRow(ctx,
		`SELECT nickname FROM operators WHERE id=$1`, operatorID).Scan(&st.Nickname)
	if noRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	err = s.db.QueryRow(ctx, `
		SELECT
		  COUNT(*),
		  COUNT(*) FILTER (WHERE status='completed'),
		  COUNT(*) FILTER (WHERE status='missed'),
		  COUNT(*) FILTER (WHERE status='late'),
		  COALESCE(SUM(tokens_total),0),
		  COALESCE(SUM(income_usd),0),
		  COALESCE(MAX(tokens_total),0),
		  COALESCE(AVG(EXTRACT(EPOCH FROM (actual_end-actual_start))/60)
		    FILTER (WHERE actual_end IS NOT NULL AND actual_start IS NOT NULL),0)
		FROM shifts
		WHERE operator_id=$1 AND date BETWEEN $2 AND $3`,
		operatorID, from, to).
		Scan(&st.ShiftsTotal, &st.ShiftsWorked, &st.ShiftsMissed, &st.ShiftsLate,
			&st.TotalTokens, &st.IncomeUSD, &st.BestShift, &st.AvgOnlineMin)
	if err != nil {
		return nil, err
	}
	if st.ShiftsWorked > 0 {
		st.AvgPerShift = float64(st.TotalTokens) / float64(st.ShiftsWorked)
	}
	if st.AvgOnlineMin > 0 {
		st.Efficiency = float64(st.TotalTokens) / (st.AvgOnlineMin * float64(max(st.ShiftsWorked, 1)) / 60)
	}
	days, err := s.operatorDailySeries(ctx, operatorID, from, to)
	if err != nil {
		return nil, err
	}
	st.DailySeries = days
	return st, nil
}

func (s *Store) operatorDailySeries(ctx context.Context, operatorID uuid.UUID, from, to string) ([]DayTokens, error) {
	rows, err := s.db.Query(ctx, `
		SELECT to_char(date,'YYYY-MM-DD'), COALESCE(SUM(tokens_total),0)
		FROM shifts WHERE operator_id=$1 AND date BETWEEN $2 AND $3
		GROUP BY date ORDER BY date`, operatorID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DayTokens{}
	for rows.Next() {
		var d DayTokens
		if err := rows.Scan(&d.Date, &d.Tokens); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

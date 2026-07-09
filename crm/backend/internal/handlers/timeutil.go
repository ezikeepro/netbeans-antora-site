package handlers

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// weekRange converts an ISO week label like "2026-W20" into inclusive Monday and
// Sunday date strings (YYYY-MM-DD).
func weekRange(week string) (string, string, error) {
	var year, wk int
	if _, err := fmt.Sscanf(week, "%d-W%d", &year, &wk); err != nil {
		return "", "", fmt.Errorf("invalid week format: %s", week)
	}
	if wk < 1 || wk > 53 {
		return "", "", fmt.Errorf("week out of range: %d", wk)
	}
	monday := isoWeekMonday(year, wk)
	sunday := monday.AddDate(0, 0, 6)
	return monday.Format("2006-01-02"), sunday.Format("2006-01-02"), nil
}

// isoWeekMonday returns the Monday of the given ISO year/week.
func isoWeekMonday(year, week int) time.Time {
	// Jan 4th is always in ISO week 1.
	jan4 := time.Date(year, 1, 4, 0, 0, 0, 0, time.UTC)
	_, w1 := jan4.ISOWeek()
	// Monday of week 1.
	offset := int(time.Monday - jan4.Weekday())
	if jan4.Weekday() == time.Sunday {
		offset = -6
	}
	week1Monday := jan4.AddDate(0, 0, offset)
	if w1 != 1 {
		week1Monday = week1Monday.AddDate(0, 0, 7)
	}
	return week1Monday.AddDate(0, 0, (week-1)*7)
}

// scheduleDeadline returns the Sunday 23:59 of the week preceding the shift's
// week — the point after which producers may no longer edit that week.
func scheduleDeadline(date string) (time.Time, error) {
	d, err := time.ParseInLocation("2006-01-02", date, time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date: %s", date)
	}
	// Monday of the shift's week.
	offset := int(time.Monday - d.Weekday())
	if d.Weekday() == time.Sunday {
		offset = -6
	}
	monday := d.AddDate(0, 0, offset)
	mondayMidnight := time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, time.Local)
	// Sunday 23:59 immediately before that Monday.
	return mondayMidnight.Add(-1 * time.Minute), nil
}

// periodRange maps a named period ("week"/"month") to a from/to date pair,
// defaulting to the current week.
func periodRange(period string) (string, string) {
	now := time.Now()
	to := now.Format("2006-01-02")
	switch period {
	case "month":
		return now.AddDate(0, 0, -30).Format("2006-01-02"), to
	case "day":
		return to, to
	default: // week
		return now.AddDate(0, 0, -7).Format("2006-01-02"), to
	}
}

// parseUUIDs parses a slice of string ids into UUIDs.
func parseUUIDs(in []string) ([]uuid.UUID, error) {
	out := make([]uuid.UUID, 0, len(in))
	for _, s := range in {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

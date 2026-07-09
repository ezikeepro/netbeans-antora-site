package handlers

import "testing"

func TestWeekRange(t *testing.T) {
	cases := []struct {
		week     string
		from, to string
	}{
		{"2026-W01", "2025-12-29", "2026-01-04"},
		{"2026-W20", "2026-05-11", "2026-05-17"},
		{"2024-W01", "2024-01-01", "2024-01-07"},
	}
	for _, c := range cases {
		from, to, err := weekRange(c.week)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", c.week, err)
		}
		if from != c.from || to != c.to {
			t.Errorf("%s: got %s..%s, want %s..%s", c.week, from, to, c.from, c.to)
		}
	}
}

func TestWeekRangeInvalid(t *testing.T) {
	if _, _, err := weekRange("garbage"); err == nil {
		t.Error("expected error for invalid week")
	}
}

func TestScheduleDeadline(t *testing.T) {
	// A shift on Wed 2026-05-13 (ISO week 20) must have its deadline on the
	// Sunday 23:59 of the preceding week: 2026-05-10 23:59.
	d, err := scheduleDeadline("2026-05-13")
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Format("2006-01-02 15:04"); got != "2026-05-10 23:59" {
		t.Errorf("deadline = %s, want 2026-05-10 23:59", got)
	}
}

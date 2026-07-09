// ISO week helpers shared by the schedule planner.

export function isoWeekLabel(d: Date): string {
  const date = new Date(Date.UTC(d.getFullYear(), d.getMonth(), d.getDate()));
  const day = date.getUTCDay() || 7;
  date.setUTCDate(date.getUTCDate() + 4 - day);
  const yearStart = new Date(Date.UTC(date.getUTCFullYear(), 0, 1));
  const week = Math.ceil(
    ((date.getTime() - yearStart.getTime()) / 86400000 + 1) / 7,
  );
  return `${date.getUTCFullYear()}-W${String(week).padStart(2, "0")}`;
}

export function currentWeek(): string {
  return isoWeekLabel(new Date());
}

export function shiftWeek(label: string, delta: number): string {
  const [year, wk] = label.split("-W").map(Number);
  // Anchor on the Thursday of the given week, then move by weeks.
  const jan4 = new Date(Date.UTC(year, 0, 4));
  const day = jan4.getUTCDay() || 7;
  const week1Monday = new Date(jan4);
  week1Monday.setUTCDate(jan4.getUTCDate() - day + 1);
  const target = new Date(week1Monday);
  target.setUTCDate(week1Monday.getUTCDate() + (wk - 1 + delta) * 7 + 3);
  return isoWeekLabel(target);
}

// weekDays returns the seven Date objects (Mon..Sun) for an ISO week label.
export function weekDays(label: string): Date[] {
  const [year, wk] = label.split("-W").map(Number);
  const jan4 = new Date(Date.UTC(year, 0, 4));
  const day = jan4.getUTCDay() || 7;
  const monday = new Date(jan4);
  monday.setUTCDate(jan4.getUTCDate() - day + 1 + (wk - 1) * 7);
  return Array.from({ length: 7 }, (_, i) => {
    const d = new Date(monday);
    d.setUTCDate(monday.getUTCDate() + i);
    return d;
  });
}

export function ymd(d: Date): string {
  return d.toISOString().slice(0, 10);
}

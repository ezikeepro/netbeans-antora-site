"use client";

import { useMemo, useState } from "react";
import {
  useCopyWeek,
  useDeleteShift,
  useOperators,
  useShifts,
} from "@/lib/hooks";
import { StatusBadge } from "@/components/ui";
import { currentWeek, shiftWeek, weekDays, ymd } from "@/lib/week";
import { CreateShiftDialog } from "@/components/CreateShiftDialog";
import type { Shift } from "@/lib/types";

const DAY_NAMES = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];

export default function SchedulePage() {
  const [week, setWeek] = useState(currentWeek());
  const [dialogDate, setDialogDate] = useState<string | null>(null);
  const { data: shifts, isLoading } = useShifts(week);
  const { data: operators } = useOperators();
  const copyWeek = useCopyWeek();
  const deleteShift = useDeleteShift();

  const days = useMemo(() => weekDays(week), [week]);

  const byDay = useMemo(() => {
    const map: Record<string, Shift[]> = {};
    (shifts ?? []).forEach((s) => {
      (map[s.date] ??= []).push(s);
    });
    return map;
  }, [shifts]);

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <button
            className="btn-ghost"
            onClick={() => setWeek((w) => shiftWeek(w, -1))}
          >
            ← Prev
          </button>
          <div className="min-w-28 text-center font-medium">{week}</div>
          <button
            className="btn-ghost"
            onClick={() => setWeek((w) => shiftWeek(w, 1))}
          >
            Next →
          </button>
          <button className="btn-ghost" onClick={() => setWeek(currentWeek())}>
            Today
          </button>
        </div>
        <button
          className="btn-ghost"
          disabled={copyWeek.isPending}
          onClick={() =>
            copyWeek.mutate({
              from_week: shiftWeek(week, -1),
              to_week: week,
            })
          }
        >
          📋 Copy last week
        </button>
      </div>

      {isLoading ? (
        <div className="text-gray-400">Loading schedule…</div>
      ) : (
        <div className="grid grid-cols-1 gap-3 md:grid-cols-7">
          {days.map((d, i) => {
            const date = ymd(d);
            const list = byDay[date] ?? [];
            return (
              <div key={date} className="card min-h-40 !p-3">
                <div className="mb-2 flex items-center justify-between">
                  <div className="text-sm font-medium">
                    {DAY_NAMES[i]}
                    <span className="ml-1 text-xs text-gray-500">
                      {d.getUTCDate()}
                    </span>
                  </div>
                  <button
                    className="text-brand-light hover:text-brand"
                    onClick={() => setDialogDate(date)}
                    aria-label="Add shift"
                  >
                    +
                  </button>
                </div>
                <div className="space-y-2">
                  {list.map((s) => (
                    <div
                      key={s.id}
                      className="rounded-lg border border-border bg-surface p-2 text-xs"
                    >
                      <div className="flex items-center justify-between">
                        <span className="font-medium">{s.operator_nickname}</span>
                        <StatusBadge status={s.status} />
                      </div>
                      <div className="text-gray-400">
                        {s.start_time}–{s.end_time} · {s.platform || "—"}
                      </div>
                      <div className="mt-1 flex items-center justify-between">
                        <span className="text-brand-light">
                          {s.tokens_total} tk
                        </span>
                        <button
                          className="text-red-400 hover:text-red-300"
                          onClick={() => deleteShift.mutate(s.id)}
                        >
                          ✕
                        </button>
                      </div>
                    </div>
                  ))}
                  {list.length === 0 && (
                    <div className="text-xs text-gray-600">No shifts</div>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      )}

      {dialogDate && (
        <CreateShiftDialog
          date={dialogDate}
          operators={operators ?? []}
          onClose={() => setDialogDate(null)}
        />
      )}
    </div>
  );
}

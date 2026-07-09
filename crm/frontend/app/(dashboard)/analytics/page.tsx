"use client";

import { useMemo, useState } from "react";
import { useStudioDashboard } from "@/lib/hooks";
import { fmtTokens, fmtUSD } from "@/components/ui";
import type { LeaderRow } from "@/lib/types";

type SortKey = "name" | "tokens" | "income_usd" | "shifts";

const PERIODS: Record<string, number> = { Day: 1, Week: 7, Month: 30 };

export default function AnalyticsPage() {
  const [periodDays, setPeriodDays] = useState(30);
  const to = new Date().toISOString().slice(0, 10);
  const from = new Date(Date.now() - periodDays * 86400000)
    .toISOString()
    .slice(0, 10);
  const { data, isLoading } = useStudioDashboard(from, to);

  const [sortKey, setSortKey] = useState<SortKey>("tokens");
  const [asc, setAsc] = useState(false);

  const rows = useMemo(() => {
    const list = [...(data?.top_operators ?? [])];
    list.sort((a, b) => {
      const av = a[sortKey];
      const bv = b[sortKey];
      const cmp =
        typeof av === "number" && typeof bv === "number"
          ? av - bv
          : String(av).localeCompare(String(bv));
      return asc ? cmp : -cmp;
    });
    return list;
  }, [data, sortKey, asc]);

  function toggleSort(key: SortKey) {
    if (key === sortKey) setAsc((a) => !a);
    else {
      setSortKey(key);
      setAsc(false);
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex gap-2">
          {Object.entries(PERIODS).map(([label, days]) => (
            <button
              key={label}
              className={`btn ${
                periodDays === days ? "bg-brand text-white" : "btn-ghost"
              }`}
              onClick={() => setPeriodDays(days)}
            >
              {label}
            </button>
          ))}
        </div>
        <a
          className="btn-ghost"
          href={`/api/v1/analytics/export/operators.csv?from=${from}&to=${to}`}
        >
          ⬇ Export CSV
        </a>
      </div>

      <div className="card overflow-x-auto">
        {isLoading ? (
          <div className="text-gray-400">Loading…</div>
        ) : (
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-border text-left text-gray-400">
                <Th label="Operator" k="name" sortKey={sortKey} asc={asc} onSort={toggleSort} />
                <Th label="Shifts" k="shifts" sortKey={sortKey} asc={asc} onSort={toggleSort} />
                <Th label="Tokens" k="tokens" sortKey={sortKey} asc={asc} onSort={toggleSort} />
                <Th label="Income" k="income_usd" sortKey={sortKey} asc={asc} onSort={toggleSort} />
              </tr>
            </thead>
            <tbody>
              {rows.map((r: LeaderRow) => (
                <tr key={r.id} className="border-b border-border/60">
                  <td className="py-2 pr-4 font-medium">{r.name || "—"}</td>
                  <td className="py-2 pr-4">{r.shifts}</td>
                  <td className="py-2 pr-4">{fmtTokens(r.tokens)}</td>
                  <td className="py-2 pr-4">{fmtUSD(r.income_usd)}</td>
                </tr>
              ))}
              {rows.length === 0 && (
                <tr>
                  <td colSpan={4} className="py-6 text-center text-gray-500">
                    No data for this period.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}

function Th({
  label,
  k,
  sortKey,
  asc,
  onSort,
}: {
  label: string;
  k: SortKey;
  sortKey: SortKey;
  asc: boolean;
  onSort: (k: SortKey) => void;
}) {
  return (
    <th
      className="cursor-pointer select-none py-2 pr-4 hover:text-gray-200"
      onClick={() => onSort(k)}
    >
      {label}
      {sortKey === k ? (asc ? " ↑" : " ↓") : ""}
    </th>
  );
}

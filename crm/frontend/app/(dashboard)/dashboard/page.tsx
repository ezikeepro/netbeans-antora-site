"use client";

import {
  Area,
  AreaChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { useStudioDashboard } from "@/lib/hooks";
import { StatCard, fmtTokens, fmtUSD } from "@/components/ui";

export default function DashboardPage() {
  const { data, isLoading, error } = useStudioDashboard();

  if (isLoading) return <div className="text-gray-400">Loading dashboard…</div>;
  if (error || !data)
    return <div className="text-red-400">Failed to load dashboard.</div>;

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          label="Total tokens (30d)"
          value={fmtTokens(data.total_tokens)}
          hint={fmtUSD(data.total_income_usd)}
        />
        <StatCard label="Active shifts now" value={data.active_shifts_now} />
        <StatCard
          label="Completion rate"
          value={`${data.completion_rate.toFixed(1)}%`}
          hint={`${data.shifts_completed}/${data.shifts_planned} shifts`}
        />
        <StatCard
          label="Avg online / shift"
          value={`${Math.round(data.avg_online_minutes)} min`}
          hint={`${data.shifts_late} late · ${data.shifts_missed} missed`}
        />
      </div>

      <div className="card">
        <div className="mb-4 font-medium">Tokens per day</div>
        <div className="h-64">
          <ResponsiveContainer width="100%" height="100%">
            <AreaChart data={data.tokens_by_day}>
              <defs>
                <linearGradient id="g" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor="#7c3aed" stopOpacity={0.6} />
                  <stop offset="100%" stopColor="#7c3aed" stopOpacity={0} />
                </linearGradient>
              </defs>
              <XAxis dataKey="date" stroke="#6b7280" fontSize={11} />
              <YAxis stroke="#6b7280" fontSize={11} />
              <Tooltip
                contentStyle={{
                  background: "#171a23",
                  border: "1px solid #242836",
                  borderRadius: 8,
                }}
              />
              <Area
                type="monotone"
                dataKey="tokens"
                stroke="#a78bfa"
                fill="url(#g)"
              />
            </AreaChart>
          </ResponsiveContainer>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <Leaderboard title="Top operators" rows={data.top_operators} />
        <Leaderboard title="Top models" rows={data.top_models} />
      </div>
    </div>
  );
}

function Leaderboard({
  title,
  rows,
}: {
  title: string;
  rows: { id: string; name: string; tokens: number; income_usd: number }[];
}) {
  return (
    <div className="card">
      <div className="mb-3 font-medium">{title}</div>
      <div className="space-y-2">
        {rows.length === 0 && (
          <div className="text-sm text-gray-500">No data for this period.</div>
        )}
        {rows.map((r, i) => (
          <div
            key={r.id}
            className="flex items-center justify-between rounded-lg bg-surface px-3 py-2 text-sm"
          >
            <div className="flex items-center gap-3">
              <span className="w-5 text-center text-gray-500">{i + 1}</span>
              <span>{r.name || "—"}</span>
            </div>
            <div className="text-right">
              <div className="font-medium">{fmtTokens(r.tokens)} tk</div>
              <div className="text-xs text-gray-500">{fmtUSD(r.income_usd)}</div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

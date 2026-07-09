"use client";

import { use } from "react";
import {
  Bar,
  BarChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { useOperatorStats } from "@/lib/hooks";
import { StatCard, fmtTokens, fmtUSD } from "@/components/ui";

export default function OperatorCardPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const { data, isLoading, error } = useOperatorStats(id);

  if (isLoading) return <div className="text-gray-400">Loading card…</div>;
  if (error || !data)
    return <div className="text-red-400">Failed to load operator card.</div>;

  return (
    <div className="space-y-6">
      <h1 className="text-xl font-bold">{data.nickname}</h1>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          label="Shifts (worked/total)"
          value={`${data.shifts_worked}/${data.shifts_total}`}
          hint={`${data.shifts_late} late · ${data.shifts_missed} missed`}
        />
        <StatCard
          label="Total tokens"
          value={fmtTokens(data.total_tokens)}
          hint={fmtUSD(data.income_usd)}
        />
        <StatCard
          label="Avg / shift"
          value={fmtTokens(Math.round(data.avg_tokens_per_shift))}
          hint={`best: ${fmtTokens(data.best_shift_tokens)}`}
        />
        <StatCard
          label="Efficiency"
          value={`${Math.round(data.efficiency_tokens_per_hour)} tk/h`}
          hint={`${Math.round(data.avg_online_minutes)} min avg online`}
        />
      </div>

      <div className="card">
        <div className="mb-4 font-medium">Tokens by day</div>
        <div className="h-64">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={data.daily_series}>
              <XAxis dataKey="date" stroke="#6b7280" fontSize={11} />
              <YAxis stroke="#6b7280" fontSize={11} />
              <Tooltip
                contentStyle={{
                  background: "#171a23",
                  border: "1px solid #242836",
                  borderRadius: 8,
                }}
              />
              <Bar dataKey="tokens" fill="#7c3aed" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </div>
    </div>
  );
}

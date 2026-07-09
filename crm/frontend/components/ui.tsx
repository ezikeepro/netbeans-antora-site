"use client";

import type { ShiftStatus } from "@/lib/types";

const STATUS_STYLES: Record<ShiftStatus, string> = {
  scheduled: "bg-gray-500/20 text-gray-300",
  active: "bg-green-500/20 text-green-300",
  completed: "bg-blue-500/20 text-blue-300",
  missed: "bg-red-500/20 text-red-300",
  late: "bg-amber-500/20 text-amber-300",
};

export function StatusBadge({ status }: { status: ShiftStatus }) {
  return <span className={`badge ${STATUS_STYLES[status]}`}>{status}</span>;
}

export function StatCard({
  label,
  value,
  hint,
}: {
  label: string;
  value: string | number;
  hint?: string;
}) {
  return (
    <div className="card">
      <div className="text-sm text-gray-400">{label}</div>
      <div className="mt-1 text-2xl font-bold">{value}</div>
      {hint && <div className="mt-1 text-xs text-gray-500">{hint}</div>}
    </div>
  );
}

export function fmtTokens(n: number): string {
  return new Intl.NumberFormat("en-US").format(n);
}

export function fmtUSD(n: number): string {
  return new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: "USD",
    maximumFractionDigits: 0,
  }).format(n);
}

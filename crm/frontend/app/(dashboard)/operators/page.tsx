"use client";

import Link from "next/link";
import { useOperators } from "@/lib/hooks";

export default function OperatorsPage() {
  const { data, isLoading, error } = useOperators();

  if (isLoading) return <div className="text-gray-400">Loading operators…</div>;
  if (error) return <div className="text-red-400">Failed to load operators.</div>;

  return (
    <div className="card overflow-x-auto">
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b border-border text-left text-gray-400">
            <th className="py-2 pr-4">Nickname</th>
            <th className="py-2 pr-4">Name</th>
            <th className="py-2 pr-4">Email</th>
            <th className="py-2 pr-4">Status</th>
            <th className="py-2 pr-4"></th>
          </tr>
        </thead>
        <tbody>
          {(data ?? []).map((o) => (
            <tr key={o.id} className="border-b border-border/60">
              <td className="py-2 pr-4 font-medium">{o.nickname || "—"}</td>
              <td className="py-2 pr-4">{o.name}</td>
              <td className="py-2 pr-4 text-gray-400">{o.email}</td>
              <td className="py-2 pr-4">
                <span
                  className={`badge ${
                    o.is_active
                      ? "bg-green-500/20 text-green-300"
                      : "bg-gray-500/20 text-gray-400"
                  }`}
                >
                  {o.is_active ? "active" : "inactive"}
                </span>
              </td>
              <td className="py-2 pr-4 text-right">
                <Link
                  href={`/operators/${o.id}`}
                  className="text-brand-light hover:underline"
                >
                  View card →
                </Link>
              </td>
            </tr>
          ))}
          {(data ?? []).length === 0 && (
            <tr>
              <td colSpan={5} className="py-6 text-center text-gray-500">
                No operators yet.
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
}

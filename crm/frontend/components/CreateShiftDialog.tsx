"use client";

import { useState } from "react";
import { useCreateShift, useModels } from "@/lib/hooks";
import type { Operator } from "@/lib/types";

const PLATFORMS = ["BongaCams", "Chaturbate", "StripChat", "LiveJasmin"];

export function CreateShiftDialog({
  date,
  operators,
  onClose,
}: {
  date: string;
  operators: Operator[];
  onClose: () => void;
}) {
  const create = useCreateShift();
  const [operatorId, setOperatorId] = useState(operators[0]?.id ?? "");
  const producerId = operators.find((o) => o.id === operatorId)?.producer_id;
  const { data: models } = useModels(producerId);
  const [modelIds, setModelIds] = useState<string[]>([]);
  const [start, setStart] = useState("10:00");
  const [end, setEnd] = useState("18:00");
  const [platform, setPlatform] = useState(PLATFORMS[0]);
  const [error, setError] = useState<string | null>(null);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      await create.mutateAsync({
        operator_id: operatorId,
        model_ids: modelIds,
        date,
        start_time: start,
        end_time: end,
        platform,
      } as never);
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "failed to create shift");
    }
  }

  return (
    <div className="fixed inset-0 z-30 flex items-center justify-center bg-black/60 p-4">
      <form onSubmit={submit} className="card w-full max-w-md space-y-4">
        <div className="flex items-center justify-between">
          <h2 className="font-semibold">New shift · {date}</h2>
          <button type="button" onClick={onClose} className="text-gray-400">
            ✕
          </button>
        </div>
        {error && (
          <div className="rounded-lg border border-red-500/40 bg-red-500/10 px-3 py-2 text-sm text-red-300">
            {error}
          </div>
        )}
        <div className="space-y-1">
          <label className="text-xs text-gray-400">Operator</label>
          <select
            className="input"
            value={operatorId}
            onChange={(e) => {
              setOperatorId(e.target.value);
              setModelIds([]);
            }}
          >
            {operators.map((o) => (
              <option key={o.id} value={o.id}>
                {o.nickname || o.name}
              </option>
            ))}
          </select>
        </div>
        <div className="grid grid-cols-2 gap-3">
          <div className="space-y-1">
            <label className="text-xs text-gray-400">Start</label>
            <input
              className="input"
              type="time"
              value={start}
              onChange={(e) => setStart(e.target.value)}
            />
          </div>
          <div className="space-y-1">
            <label className="text-xs text-gray-400">End</label>
            <input
              className="input"
              type="time"
              value={end}
              onChange={(e) => setEnd(e.target.value)}
            />
          </div>
        </div>
        <div className="space-y-1">
          <label className="text-xs text-gray-400">Platform</label>
          <select
            className="input"
            value={platform}
            onChange={(e) => setPlatform(e.target.value)}
          >
            {PLATFORMS.map((p) => (
              <option key={p} value={p}>
                {p}
              </option>
            ))}
          </select>
        </div>
        {models && models.length > 0 && (
          <div className="space-y-1">
            <label className="text-xs text-gray-400">Models</label>
            <div className="flex flex-wrap gap-2">
              {models.map((m) => {
                const on = modelIds.includes(m.id);
                return (
                  <button
                    type="button"
                    key={m.id}
                    onClick={() =>
                      setModelIds((ids) =>
                        on ? ids.filter((x) => x !== m.id) : [...ids, m.id],
                      )
                    }
                    className={`badge border ${
                      on
                        ? "border-brand bg-brand/20 text-brand-light"
                        : "border-border text-gray-300"
                    }`}
                  >
                    {m.nickname || m.name}
                  </button>
                );
              })}
            </div>
          </div>
        )}
        <div className="flex justify-end gap-2">
          <button type="button" className="btn-ghost" onClick={onClose}>
            Cancel
          </button>
          <button className="btn-primary" disabled={create.isPending || !operatorId}>
            {create.isPending ? "Saving…" : "Create shift"}
          </button>
        </div>
      </form>
    </div>
  );
}

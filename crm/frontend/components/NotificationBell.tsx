"use client";

import { useState } from "react";
import { useMarkAllRead, useNotifications } from "@/lib/hooks";

export function NotificationBell() {
  const [open, setOpen] = useState(false);
  const { data } = useNotifications();
  const markAll = useMarkAllRead();
  const unread = data?.unread_count ?? 0;

  return (
    <div className="relative">
      <button
        className="btn-ghost relative !px-3"
        onClick={() => setOpen((o) => !o)}
        aria-label="Notifications"
      >
        <span className="text-lg">🔔</span>
        {unread > 0 && (
          <span className="absolute -right-1 -top-1 flex h-5 min-w-5 items-center justify-center rounded-full bg-red-500 px-1 text-xs font-bold text-white">
            {unread > 99 ? "99+" : unread}
          </span>
        )}
      </button>
      {open && (
        <div className="absolute right-0 z-20 mt-2 w-80 rounded-xl border border-border bg-card shadow-xl">
          <div className="flex items-center justify-between border-b border-border px-4 py-3">
            <span className="font-medium">Notifications</span>
            {unread > 0 && (
              <button
                className="text-xs text-brand-light hover:underline"
                onClick={() => markAll.mutate()}
              >
                Mark all read
              </button>
            )}
          </div>
          <div className="max-h-96 overflow-y-auto">
            {(data?.items ?? []).length === 0 && (
              <div className="px-4 py-6 text-center text-sm text-gray-500">
                No notifications
              </div>
            )}
            {(data?.items ?? []).map((n) => (
              <div
                key={n.id}
                className={`border-b border-border px-4 py-3 text-sm ${
                  n.is_read ? "opacity-60" : ""
                }`}
              >
                <div className="font-medium">{n.title}</div>
                <div className="text-gray-400">{n.body}</div>
                <div className="mt-1 text-xs text-gray-600">
                  {new Date(n.created_at).toLocaleString()}
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

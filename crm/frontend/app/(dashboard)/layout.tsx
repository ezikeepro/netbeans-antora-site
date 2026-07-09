"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect } from "react";
import { NotificationBell } from "@/components/NotificationBell";
import { api } from "@/lib/api";
import { useNotificationSocket } from "@/lib/ws";
import { useAuthStore } from "@/store/auth";

const NAV = [
  { href: "/dashboard", label: "Dashboard", icon: "📊" },
  { href: "/schedule", label: "Schedule", icon: "🗓️" },
  { href: "/operators", label: "Operators", icon: "🎥" },
  { href: "/analytics", label: "Analytics", icon: "📈" },
];

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const router = useRouter();
  const pathname = usePathname();
  const { ready, accessToken, user, clear } = useAuthStore();
  useNotificationSocket();

  useEffect(() => {
    if (ready && !accessToken) router.replace("/login");
  }, [ready, accessToken, router]);

  if (!ready || !accessToken) {
    return (
      <div className="flex h-screen items-center justify-center text-gray-400">
        Loading…
      </div>
    );
  }

  async function logout() {
    await api.post("/auth/logout").catch(() => {});
    clear();
    router.replace("/login");
  }

  return (
    <div className="flex min-h-screen">
      <aside className="hidden w-60 flex-col border-r border-border bg-card md:flex">
        <div className="px-5 py-5 text-xl font-bold text-brand-light">
          Studio CRM
        </div>
        <nav className="flex-1 space-y-1 px-3">
          {NAV.map((item) => {
            const active = pathname.startsWith(item.href);
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`flex items-center gap-3 rounded-lg px-3 py-2 text-sm ${
                  active
                    ? "bg-brand/20 text-brand-light"
                    : "text-gray-300 hover:bg-border/40"
                }`}
              >
                <span>{item.icon}</span>
                {item.label}
              </Link>
            );
          })}
        </nav>
        <div className="border-t border-border p-3 text-xs text-gray-500">
          Signed in as
          <div className="truncate text-sm text-gray-200">{user?.name}</div>
          <div className="text-brand-light">{user?.role}</div>
        </div>
      </aside>

      <div className="flex flex-1 flex-col">
        <header className="flex items-center justify-between border-b border-border px-6 py-3">
          <div className="text-sm text-gray-400">
            {NAV.find((n) => pathname.startsWith(n.href))?.label ?? "CRM"}
          </div>
          <div className="flex items-center gap-3">
            <NotificationBell />
            <button className="btn-ghost" onClick={logout}>
              Logout
            </button>
          </div>
        </header>
        <main className="flex-1 overflow-y-auto p-6">{children}</main>
      </div>
    </div>
  );
}

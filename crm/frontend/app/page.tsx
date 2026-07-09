"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { useAuthStore } from "@/store/auth";

// Root route bounces to the dashboard or login once the silent refresh settles.
export default function Home() {
  const router = useRouter();
  const { ready, accessToken } = useAuthStore();

  useEffect(() => {
    if (!ready) return;
    router.replace(accessToken ? "/dashboard" : "/login");
  }, [ready, accessToken, router]);

  return (
    <div className="flex h-screen items-center justify-center text-gray-400">
      Loading…
    </div>
  );
}

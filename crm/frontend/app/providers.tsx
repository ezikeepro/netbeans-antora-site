"use client";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { refreshAccess } from "@/lib/api";
import { useAuthStore } from "@/store/auth";

export function Providers({ children }: { children: React.ReactNode }) {
  const [client] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: { retry: 1, refetchOnWindowFocus: false, staleTime: 15_000 },
        },
      }),
  );
  const setReady = useAuthStore((s) => s.setReady);
  const booted = useRef(false);

  // Silent refresh on first load: if a valid refresh cookie exists, restore the
  // session without forcing a re-login.
  useEffect(() => {
    if (booted.current) return;
    booted.current = true;
    refreshAccess().finally(() => setReady(true));
  }, [setReady]);

  return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
}

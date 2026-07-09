"use client";

import { create } from "zustand";
import type { User } from "@/lib/types";

interface AuthState {
  accessToken: string | null;
  user: User | null;
  ready: boolean;
  setAuth: (token: string, user: User) => void;
  setReady: (ready: boolean) => void;
  clear: () => void;
}

// Auth state is kept in memory only; the refresh token cookie is the source of
// truth for persistence across reloads (handled by a silent refresh on boot).
export const useAuthStore = create<AuthState>((set) => ({
  accessToken: null,
  user: null,
  ready: false,
  setAuth: (accessToken, user) => set({ accessToken, user }),
  setReady: (ready) => set({ ready }),
  clear: () => set({ accessToken: null, user: null }),
}));

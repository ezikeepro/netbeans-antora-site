"use client";

import {
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { api } from "./api";
import type {
  Model,
  Notification,
  Operator,
  OperatorStats,
  Producer,
  Shift,
  StudioDashboard,
} from "./types";

export function useMe() {
  return useQuery({
    queryKey: ["me"],
    queryFn: () => api.get<{ user: unknown; settings: unknown }>("/users/me"),
  });
}

export function useStudioDashboard(from?: string, to?: string) {
  const qs = new URLSearchParams();
  if (from) qs.set("from", from);
  if (to) qs.set("to", to);
  return useQuery({
    queryKey: ["dashboard", from, to],
    queryFn: () => api.get<StudioDashboard>(`/analytics/studio?${qs}`),
  });
}

export function useShifts(week: string, producerId?: string) {
  const qs = new URLSearchParams({ week });
  if (producerId) qs.set("producerId", producerId);
  return useQuery({
    queryKey: ["shifts", week, producerId],
    queryFn: () => api.get<Shift[]>(`/shifts?${qs}`),
  });
}

export function useProducers() {
  return useQuery({
    queryKey: ["producers"],
    queryFn: () => api.get<Producer[]>("/producers"),
  });
}

export function useOperators(producerId?: string) {
  const qs = producerId ? `?producerId=${producerId}` : "";
  return useQuery({
    queryKey: ["operators", producerId],
    queryFn: () => api.get<Operator[]>(`/operators${qs}`),
  });
}

export function useModels(producerId?: string) {
  const qs = producerId ? `?producerId=${producerId}` : "";
  return useQuery({
    queryKey: ["models", producerId],
    queryFn: () => api.get<Model[]>(`/models${qs}`),
  });
}

export function useOperatorStats(id: string, from?: string, to?: string) {
  const qs = new URLSearchParams();
  if (from) qs.set("from", from);
  if (to) qs.set("to", to);
  return useQuery({
    queryKey: ["operator-stats", id, from, to],
    queryFn: () => api.get<OperatorStats>(`/operators/${id}/stats?${qs}`),
    enabled: !!id,
  });
}

export function useNotifications() {
  return useQuery({
    queryKey: ["notifications"],
    queryFn: () =>
      api.get<{ items: Notification[]; unread_count: number }>("/notifications"),
    refetchInterval: 60_000,
  });
}

export function useMarkAllRead() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => api.patch("/notifications/read-all"),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["notifications"] }),
  });
}

export function useCreateShift() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: Partial<Shift>) => api.post<Shift>("/shifts", body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["shifts"] }),
  });
}

export function useDeleteShift() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.del(`/shifts/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["shifts"] }),
  });
}

export function useCopyWeek() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: { from_week: string; to_week: string; producer_id?: string }) =>
      api.post<{ created: number }>("/shifts/copy-week", body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["shifts"] }),
  });
}

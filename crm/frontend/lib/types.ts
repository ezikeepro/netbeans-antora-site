export type Role = "admin" | "producer" | "operator" | "model";

export type ShiftStatus =
  | "scheduled"
  | "active"
  | "completed"
  | "missed"
  | "late";

export interface User {
  id: string;
  email: string;
  role: Role;
  name: string;
  avatar_url?: string;
  telegram_id?: string;
  is_active: boolean;
  created_at: string;
}

export interface Producer {
  id: string;
  user_id: string;
  studio_name: string;
  name: string;
  email: string;
  created_at: string;
}

export interface Operator {
  id: string;
  user_id: string;
  producer_id: string;
  nickname: string;
  name: string;
  email: string;
  phone?: string;
  is_active: boolean;
  created_at: string;
}

export interface Model {
  id: string;
  producer_id: string;
  name: string;
  nickname: string;
  platform_username?: string;
  is_active: boolean;
}

export interface Shift {
  id: string;
  producer_id: string;
  operator_id: string;
  model_ids: string[];
  date: string;
  start_time: string;
  end_time: string;
  platform: string;
  status: ShiftStatus;
  actual_start?: string;
  actual_end?: string;
  tokens_total: number;
  income_usd: number;
  notes?: string;
  operator_nickname?: string;
  producer_name?: string;
}

export interface LeaderRow {
  id: string;
  name: string;
  tokens: number;
  income_usd: number;
  shifts: number;
}

export interface DayTokens {
  date: string;
  tokens: number;
}

export interface StudioDashboard {
  total_tokens: number;
  total_income_usd: number;
  active_shifts_now: number;
  shifts_planned: number;
  shifts_completed: number;
  shifts_missed: number;
  shifts_late: number;
  completion_rate: number;
  avg_online_minutes: number;
  top_operators: LeaderRow[];
  top_models: LeaderRow[];
  tokens_by_day: DayTokens[];
}

export interface OperatorStats {
  operator_id: string;
  nickname: string;
  shifts_total: number;
  shifts_worked: number;
  shifts_missed: number;
  shifts_late: number;
  total_tokens: number;
  income_usd: number;
  avg_tokens_per_shift: number;
  avg_online_minutes: number;
  best_shift_tokens: number;
  efficiency_tokens_per_hour: number;
  daily_series: DayTokens[];
}

export interface Notification {
  id: string;
  type: string;
  title: string;
  body: string;
  is_read: boolean;
  channel: string;
  link?: string;
  created_at: string;
}

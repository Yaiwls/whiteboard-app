export const APP_NAME = 'Whiteboard';

export const ROLE_ADMIN = 1;
export const ROLE_EDITOR = 2;
export const ROLE_VIEWER = 3;

export const ROLE_IDS = {
  admin: ROLE_ADMIN,
  editor: ROLE_EDITOR,
  viewer: ROLE_VIEWER,
} as const;

export const ROLE_NAMES: Record<number, string> = {
  [ROLE_ADMIN]: 'admin',
  [ROLE_EDITOR]: 'editor',
  [ROLE_VIEWER]: 'viewer',
} as const;

export const USER_COLORS = [
  '#3B82F6',
  '#EF4444',
  '#10B981',
  '#F59E0B',
  '#8B5CF6',
  '#EC4899',
  '#06B6D4',
  '#F97316',
  '#14B8A6',
  '#6366F1',
  '#D946EF',
  '#84CC16',
] as const;

export const AVATAR_COLORS = [
  '#3B82F6',
  '#EF4444',
  '#10B981',
  '#F59E0B',
  '#8B5CF6',
  '#EC4899',
  '#06B6D4',
  '#F97316',
  '#14B8A6',
  '#6366F1',
  '#D946EF',
  '#84CC16',
  '#0EA5E9',
  '#D97706',
  '#059669',
  '#7C3AED',
] as const;

export const COLORS = {
  primary: '#3B82F6',
  primaryHover: '#2563EB',
  primaryLight: '#DBEAFE',
  danger: '#EF4444',
  dangerHover: '#DC2626',
  success: '#10B981',
  warning: '#F59E0B',
  background: '#F9FAFB',
  surface: '#FFFFFF',
  border: '#E5E7EB',
  borderFocus: '#3B82F6',
  textPrimary: '#111827',
  textSecondary: '#6B7280',
  textMuted: '#9CA3AF',
  sidebar: '#1E293B',
  sidebarHover: '#334155',
  sidebarActive: '#3B82F6',
} as const;

export const API_BASE_URL = '/api/v1';

export const WS_BASE_URL = (() => {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  return `${protocol}//${window.location.host}${API_BASE_URL}`;
})();

export const YJS_WS_BASE = (() => {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  return `${protocol}//${window.location.host}/yjs`;
})();

export const AUTO_SAVE_INTERVAL = 3000;
export const MAX_RECONNECT_ATTEMPTS = 5;

import apiClient from './client';
import type { AdminUserDTO, AdminStatsDTO, SMTPSettings, UpdateSMTPSettingsRequest } from '@/types';

export const adminApi = {
  getStats: () => apiClient.get<AdminStatsDTO>('/admin/stats'),

  listUsers: (limit = 50, offset = 0) =>
    apiClient.get<{ data: AdminUserDTO[]; total: number }>('/admin/users', {
      params: { limit, offset },
    }),

  getUser: (id: string) => apiClient.get<AdminUserDTO>(`/admin/users/${id}`),

  updateUser: (id: string, data: { role?: string; is_active?: boolean; display_name?: string }) =>
    apiClient.patch<AdminUserDTO>(`/admin/users/${id}`, data),

  deleteUser: (id: string) => apiClient.delete(`/admin/users/${id}`),

  resetPassword: (id: string, newPassword: string) =>
    apiClient.post(`/admin/users/${id}/reset-password`, { new_password: newPassword }),

  toggleActive: (id: string) =>
    apiClient.patch<{ is_active: boolean }>(`/admin/users/${id}/toggle-active`),

  getSMTPSettings: () => apiClient.get<SMTPSettings>('/admin/settings/smtp'),

  updateSMTPSettings: (data: UpdateSMTPSettingsRequest) =>
    apiClient.put('/admin/settings/smtp', data),

  testEmail: (to: string) =>
    apiClient.post('/admin/settings/smtp/test', { to }),
};

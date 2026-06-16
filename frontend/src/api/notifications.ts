import { apiClient } from './client';

export const notificationsApi = {
  listNotifications: (limit: number = 50, offset: number = 0) =>
    apiClient.get('/notifications', { params: { limit, offset } }),
  getUnreadCount: () =>
    apiClient.get('/notifications/unread-count'),
  markRead: (notificationId: string) =>
    apiClient.patch(`/notifications/${notificationId}/read`),
  markAllRead: () =>
    apiClient.patch('/notifications/read-all'),
};

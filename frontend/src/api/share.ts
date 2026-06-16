import apiClient from './client';

export const shareApi = {
  createShareLink: (boardId: string, data: { permission: string; password?: string; expires_at?: string }) =>
    apiClient.post(`/boards/${boardId}/share`, data),

  listShareLinks: (boardId: string) =>
    apiClient.get(`/boards/${boardId}/share`),

  deleteShareLink: (boardId: string, shareId: string) =>
    apiClient.delete(`/boards/${boardId}/share/${shareId}`),

  accessShareLink: (token: string, password?: string) =>
    apiClient.post(`/share/${token}/access`, { password }, { skipAuth: true }),

  getShareLinkInfo: (token: string) =>
    apiClient.get(`/share/${token}`, { skipAuth: true }),
};

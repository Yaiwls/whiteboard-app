import { apiClient } from './client';

export const chatApi = {
  listMessages: (boardId: string, limit: number = 50, offset: number = 0) =>
    apiClient.get(`/boards/${boardId}/chat`, { params: { limit, offset } }),
  sendMessage: (boardId: string, content: string) =>
    apiClient.post(`/boards/${boardId}/chat`, { content }),
};

import apiClient from './client';
import type { BoardHistoryDTO } from '@/types';

export const historyApi = {
  getHistory: (boardId: string, limit = 50, offset = 0) =>
    apiClient.get<BoardHistoryDTO[]>(`/boards/${boardId}/history`, {
      params: { limit, offset },
    }),

  getRevision: (boardId: string, revision: number) =>
    apiClient.get<BoardHistoryDTO>(`/boards/${boardId}/history/${revision}`),

  restoreRevision: (boardId: string, revision: number) =>
    apiClient.post(`/boards/${boardId}/restore/${revision}`),
};

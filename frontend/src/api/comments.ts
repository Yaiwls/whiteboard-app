import { apiClient } from './client';

export const commentsApi = {
  listComments: (boardId: string) =>
    apiClient.get(`/boards/${boardId}/comments`),
  createComment: (boardId: string, data: { shape_id: string; parent_id?: string; content: string; position_x?: number; position_y?: number }) =>
    apiClient.post(`/boards/${boardId}/comments`, data),
  updateComment: (boardId: string, commentId: string, data: { content?: string; resolved?: boolean }) =>
    apiClient.patch(`/boards/${boardId}/comments/${commentId}`, data),
  deleteComment: (boardId: string, commentId: string) =>
    apiClient.delete(`/boards/${boardId}/comments/${commentId}`),
};

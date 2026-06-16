import apiClient from './client';
import type {
  BoardDTO,
  BoardDetailDTO,
  BoardPermissionDTO,
  CreateBoardRequest,
  UpdateBoardRequest,
  GrantBoardPermissionRequest,
} from '@/types';

export const boardsApi = {
  list: (workspaceId: string, folderId?: string | null) => {
    const params: Record<string, string> = {};
    if (folderId) params.folderId = folderId;
    return apiClient.get<BoardDTO[]>(`/workspaces/${workspaceId}/boards`, { params });
  },

  create: (workspaceId: string, data: CreateBoardRequest) =>
    apiClient.post<BoardDTO>(`/workspaces/${workspaceId}/boards`, data),

  get: (id: string) =>
    apiClient.get<BoardDetailDTO>(`/boards/${id}`),

  update: (id: string, data: UpdateBoardRequest) =>
    apiClient.patch<BoardDTO>(`/boards/${id}`, data),

  delete: (id: string) =>
    apiClient.delete(`/boards/${id}`),

  duplicate: (id: string) =>
    apiClient.post<BoardDTO>(`/boards/${id}/duplicate`),

  getPermissions: (id: string) =>
    apiClient.get<BoardPermissionDTO[]>(`/boards/${id}/permissions`),

  setPermission: (id: string, data: GrantBoardPermissionRequest) =>
    apiClient.patch(`/boards/${id}/permissions`, data),

  exportBoard: (boardId: string, format: string = 'json') =>
    apiClient.get(`/boards/${boardId}/export`, { params: { format }, responseType: 'blob' }),
};

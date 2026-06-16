import apiClient from './client';
import type {
  FolderDTO,
  CreateFolderRequest,
  UpdateFolderRequest,
} from '@/types';

export const foldersApi = {
  list: (workspaceId: string) =>
    apiClient.get<FolderDTO[]>(`/workspaces/${workspaceId}/folders`),

  create: (workspaceId: string, data: CreateFolderRequest) =>
    apiClient.post<FolderDTO>(`/workspaces/${workspaceId}/folders`, data),

  update: (id: string, data: UpdateFolderRequest) =>
    apiClient.patch<FolderDTO>(`/folders/${id}`, data),

  delete: (id: string) =>
    apiClient.delete(`/folders/${id}`),
};

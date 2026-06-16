import apiClient from './client';
import type { AssetUploadResponse } from '@/types';

export const assetsApi = {
  upload: (file: File) => {
    const formData = new FormData();
    formData.append('file', file);
    return apiClient.post<AssetUploadResponse>('/assets/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
  },

  get: (id: string) =>
    apiClient.get<Blob>(`/assets/${id}`, { responseType: 'blob' }),

  delete: (id: string) =>
    apiClient.delete(`/assets/${id}`),
};

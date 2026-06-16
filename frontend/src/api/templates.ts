import { apiClient } from './client';

export interface TemplateDTO {
  id: string;
  name: string;
  description?: string;
  category?: string;
  thumbnail?: string;
  data?: string;
  is_system: boolean;
  created_by?: string;
  created_at: string;
  updated_at: string;
}

export const templatesApi = {
  listTemplates: (category?: string) =>
    apiClient.get<TemplateDTO[]>('/templates', { params: category ? { category } : {} }),

  createTemplate: (data: { name: string; description?: string; category?: string; data?: string }) =>
    apiClient.post<TemplateDTO>('/templates', data),

  deleteTemplate: (templateId: string) =>
    apiClient.delete(`/templates/${templateId}`),

  saveAsTemplate: (boardId: string, data: { name: string; description?: string; category?: string }) =>
    apiClient.post<TemplateDTO>(`/boards/${boardId}/save-as-template`, data),
};

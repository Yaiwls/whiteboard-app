import { apiClient } from './client';

export const miroApi = {
  listBoards: (accessToken: string) =>
    apiClient.post('/miro/boards', { access_token: accessToken }),

  importFromFile: (workspaceId: string, file: File) => {
    const formData = new FormData();
    formData.append('file', file);
    return apiClient.post(`/workspaces/${workspaceId}/import/miro-file`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
  },

  importFromAPI: (workspaceId: string, accessToken: string, miroBoardId: string) =>
    apiClient.post(`/workspaces/${workspaceId}/import/miro-api`, {
      access_token: accessToken,
      miro_board_id: miroBoardId,
    }),

  getImportStatus: (importId: string) =>
    apiClient.get(`/miro/import/${importId}`),
};

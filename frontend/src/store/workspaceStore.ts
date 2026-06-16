import { create } from 'zustand';
import { workspacesApi } from '@/api/workspaces';
import { foldersApi } from '@/api/folders';
import type { WorkspaceDTO, FolderDTO } from '@/types';

interface WorkspaceState {
  workspaces: WorkspaceDTO[];
  currentWorkspace: WorkspaceDTO | null;
  folders: FolderDTO[];
  loading: boolean;
  error: string | null;
  fetchWorkspaces: () => Promise<void>;
  fetchWorkspace: (id: string) => Promise<void>;
  fetchFolders: (workspaceId: string) => Promise<void>;
}

export const useWorkspaceStore = create<WorkspaceState>((set) => ({
  workspaces: [],
  currentWorkspace: null,
  folders: [],
  loading: false,
  error: null,

  fetchWorkspaces: async () => {
    set({ loading: true, error: null });
    try {
      const response = await workspacesApi.list();
      set({ workspaces: response.data, loading: false });
    } catch (err: any) {
      const message = err.response?.data?.message || err.message || 'Failed to load workspaces';
      set({ error: message, loading: false });
    }
  },

  fetchWorkspace: async (id: string) => {
    set({ loading: true, error: null });
    try {
      const response = await workspacesApi.get(id);
      set({ currentWorkspace: response.data, loading: false });
    } catch (err: any) {
      const message = err.response?.data?.message || err.message || 'Failed to load workspace';
      set({ error: message, loading: false });
    }
  },

  fetchFolders: async (workspaceId: string) => {
    set({ loading: true, error: null });
    try {
      const response = await foldersApi.list(workspaceId);
      set({ folders: response.data, loading: false });
    } catch (err: any) {
      const message = err.response?.data?.message || err.message || 'Failed to load folders';
      set({ error: message, loading: false });
    }
  },
}));

export default useWorkspaceStore;

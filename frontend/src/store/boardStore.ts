import { create } from 'zustand';
import { boardsApi } from '@/api/boards';
import type { BoardDetailDTO } from '@/types';

interface BoardState {
  currentBoard: BoardDetailDTO | null;
  loading: boolean;
  error: string | null;
  fetchBoard: (id: string) => Promise<void>;
  clearBoard: () => void;
}

export const useBoardStore = create<BoardState>((set) => ({
  currentBoard: null,
  loading: false,
  error: null,

  fetchBoard: async (id: string) => {
    set({ loading: true, error: null });
    try {
      const response = await boardsApi.get(id);
      set({ currentBoard: response.data, loading: false });
    } catch (err: any) {
      const message = err.response?.data?.message || err.message || 'Failed to load board';
      set({ error: message, loading: false });
    }
  },

  clearBoard: () => {
    set({ currentBoard: null, loading: false, error: null });
  },
}));

export default useBoardStore;

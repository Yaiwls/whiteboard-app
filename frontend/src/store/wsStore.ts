import { create } from 'zustand';

interface UserInfo {
  id: string;
  name: string;
  color: string;
}

interface CursorPosition {
  x: number;
  y: number;
}

interface WSState {
  connected: boolean;
  users: Map<string, UserInfo>;
  cursors: Map<string, CursorPosition>;
  lockedShapes: Map<string, string>; // shapeId -> userId
  setCursor: (userId: string, x: number, y: number) => void;
  removeCursor: (userId: string) => void;
  addLockedShape: (shapeId: string, userId: string) => void;
  removeLockedShape: (shapeId: string) => void;
  setConnected: (v: boolean) => void;
  addUser: (id: string, name: string, color: string) => void;
  removeUser: (id: string) => void;
  clearAll: () => void;
}

export const useWSStore = create<WSState>((set) => ({
  connected: false,
  users: new Map(),
  cursors: new Map(),
  lockedShapes: new Map(),

  setCursor: (userId: string, x: number, y: number) => {
    set((state) => {
      const cursors = new Map(state.cursors);
      cursors.set(userId, { x, y });
      return { cursors };
    });
  },

  removeCursor: (userId: string) => {
    set((state) => {
      const cursors = new Map(state.cursors);
      cursors.delete(userId);
      return { cursors };
    });
  },

  addLockedShape: (shapeId: string, userId: string) => {
    set((state) => {
      const lockedShapes = new Map(state.lockedShapes);
      lockedShapes.set(shapeId, userId);
      return { lockedShapes };
    });
  },

  removeLockedShape: (shapeId: string) => {
    set((state) => {
      const lockedShapes = new Map(state.lockedShapes);
      lockedShapes.delete(shapeId);
      return { lockedShapes };
    });
  },

  setConnected: (v: boolean) => {
    set({ connected: v });
  },

  addUser: (id: string, name: string, color: string) => {
    set((state) => {
      const users = new Map(state.users);
      users.set(id, { id, name, color });
      return { users };
    });
  },

  removeUser: (id: string) => {
    set((state) => {
      const users = new Map(state.users);
      users.delete(id);
      const cursors = new Map(state.cursors);
      cursors.delete(id);
      // Also remove any locks held by this user
      const lockedShapes = new Map(state.lockedShapes);
      for (const [shapeId, userId] of lockedShapes) {
        if (userId === id) {
          lockedShapes.delete(shapeId);
        }
      }
      return { users, cursors, lockedShapes };
    });
  },

  clearAll: () => {
    set({
      connected: false,
      users: new Map(),
      cursors: new Map(),
      lockedShapes: new Map(),
    });
  },
}));

export default useWSStore;

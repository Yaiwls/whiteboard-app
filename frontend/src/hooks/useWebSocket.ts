import { useEffect, useRef, useCallback } from 'react';
import { useWSStore } from '@/store/wsStore';
import { WS_BASE_URL, MAX_RECONNECT_ATTEMPTS } from '@/utils/constants';

interface UseWebSocketOptions {
  boardId: string | undefined;
  token: string | null;
}

/**
 * Manages the Go-backend WebSocket connection for presence, cursors,
 * and shape locking. Board content synchronization is handled separately
 * by the Yjs CRDT layer (see useYjsSync / useTldrawYjsBridge).
 */
export function useWebSocket({ boardId, token }: UseWebSocketOptions) {
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectAttemptsRef = useRef(0);
  const reconnectTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const manualCloseRef = useRef(false);

  const { setConnected, setCursor, removeCursor, addUser, removeUser, addLockedShape, removeLockedShape, clearAll } =
    useWSStore();

  const handleMessage = useCallback(
    (message: any) => {
      switch (message.type) {
        case 'cursor': {
          const { user_id, position } = message;
          if (user_id && position) {
            setCursor(user_id, position.x, position.y);
          }
          break;
        }

        case 'presence': {
          // Full presence list or single user update
          if (message.users && Array.isArray(message.users)) {
            for (const u of message.users) {
              if (u.id) {
                addUser(u.id, u.name || '', u.color || '#3B82F6');
              }
            }
          }
          break;
        }

        case 'lock': {
          const { shape_id, user_id } = message;
          if (shape_id && user_id) {
            addLockedShape(shape_id, user_id);
          }
          break;
        }

        case 'unlock': {
          const { shape_id } = message;
          if (shape_id) {
            removeLockedShape(shape_id);
          }
          break;
        }

        case 'user_joined': {
          const { user_id, user_name, color } = message;
          if (user_id) {
            addUser(user_id, user_name || '', color || '#3B82F6');
          }
          break;
        }

        case 'user_left': {
          const { user_id } = message;
          if (user_id) {
            removeUser(user_id);
            removeCursor(user_id);
          }
          break;
        }

        // Legacy aliases matching the types file
        case 'join': {
          const { user_id, user_name, color } = message;
          if (user_id) {
            addUser(user_id, user_name || '', color || '#3B82F6');
          }
          break;
        }

        case 'leave': {
          const { user_id } = message;
          if (user_id) {
            removeUser(user_id);
            removeCursor(user_id);
          }
          break;
        }

        default:
          // Unknown message type — ignore
          break;
      }
    },
    [setCursor, removeCursor, addUser, removeUser, addLockedShape, removeLockedShape]
  );

  const connect = useCallback(() => {
    if (!boardId || !token) return;
    if (wsRef.current?.readyState === WebSocket.OPEN || wsRef.current?.readyState === WebSocket.CONNECTING) return;

    manualCloseRef.current = false;

    // Go backend route: /api/boards/:id/ws
    // WS_BASE_URL = ws://host/api → full URL = ws://host/api/boards/{id}/ws?token=...
    const url = `${WS_BASE_URL}/boards/${boardId}/ws?token=${token}`;
    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => {
      reconnectAttemptsRef.current = 0;
      setConnected(true);
    };

    ws.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data);
        handleMessage(message);
      } catch {
        // Ignore malformed messages
      }
    };

    ws.onclose = () => {
      setConnected(false);
      wsRef.current = null;

      if (!manualCloseRef.current && reconnectAttemptsRef.current < MAX_RECONNECT_ATTEMPTS) {
        const delay = Math.min(1000 * Math.pow(2, reconnectAttemptsRef.current), 30_000);
        reconnectAttemptsRef.current += 1;
        reconnectTimerRef.current = setTimeout(() => {
          connect();
        }, delay);
      }
    };

    ws.onerror = () => {
      // onclose will fire after onerror, reconnection handled there
    };
  }, [boardId, token, setConnected, handleMessage]);

  const sendMessage = useCallback((data: any) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(data));
    }
  }, []);

  const disconnect = useCallback(() => {
    manualCloseRef.current = true;
    if (reconnectTimerRef.current) {
      clearTimeout(reconnectTimerRef.current);
      reconnectTimerRef.current = null;
    }
    if (wsRef.current) {
      wsRef.current.close();
      wsRef.current = null;
    }
    clearAll();
  }, [clearAll]);

  // Connect when boardId/token are available, disconnect on change or unmount
  useEffect(() => {
    if (boardId && token) {
      connect();
    }

    return () => {
      disconnect();
    };
  }, [boardId, token, connect, disconnect]);

  return {
    sendMessage,
    connected: useWSStore.getState().connected,
  };
}

export default useWebSocket;

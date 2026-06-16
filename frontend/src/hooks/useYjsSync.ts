import { useEffect, useRef, useCallback, useState } from 'react';
import * as Y from 'yjs';

const YJS_WS_BASE = `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}/yjs`;

interface UseYjsSyncOptions {
  boardId: string | undefined;
  token: string | null;
}

// ─── Binary protocol helpers ────────────────────────────────────────────────

class Uint8ArrayEncoder {
  private parts: Uint8Array[] = [];

  writeVarUint(num: number): this {
    const bytes: number[] = [];
    let n = num;
    while (n >= 0x80) {
      bytes.push((n & 0x7f) | 0x80);
      n >>>= 7;
    }
    bytes.push(n & 0x7f);
    this.parts.push(new Uint8Array(bytes));
    return this;
  }

  writeVarUint8Array(arr: Uint8Array): this {
    this.writeVarUint(arr.length);
    this.parts.push(arr);
    return this;
  }

  toUint8Array(): Uint8Array {
    const totalLength = this.parts.reduce((sum, p) => sum + p.length, 0);
    const result = new Uint8Array(totalLength);
    let offset = 0;
    for (const p of this.parts) {
      result.set(p, offset);
      offset += p.length;
    }
    return result;
  }
}

class Uint8ArrayDecoder {
  private data: Uint8Array;
  private offset = 0;

  constructor(data: Uint8Array) {
    this.data = data;
  }

  readVarUint(): number {
    let num = 0;
    let shift = 0;
    while (this.offset < this.data.length) {
      const byte = this.data[this.offset++];
      num |= (byte & 0x7f) << shift;
      if ((byte & 0x80) === 0) break;
      shift += 7;
    }
    return num;
  }

  readVarUint8Array(): Uint8Array {
    const length = this.readVarUint();
    const result = this.data.slice(this.offset, this.offset + length);
    this.offset += length;
    return result;
  }
}

// Yjs sync protocol message types (matching y-websocket / y-protocols)
const MSG_SYNC = 0;
const MSG_AWARENESS = 1;

// Sync step types
const SYNC_STEP1 = 0;
const SYNC_STEP2 = 1;
const SYNC_UPDATE = 2;

function createSyncStep1Message(stateVector: Uint8Array): Uint8Array {
  const encoder = new Uint8ArrayEncoder();
  encoder.writeVarUint(MSG_SYNC);
  encoder.writeVarUint(SYNC_STEP1);
  encoder.writeVarUint8Array(stateVector);
  return encoder.toUint8Array();
}

function createSyncStep2Message(diff: Uint8Array): Uint8Array {
  const encoder = new Uint8ArrayEncoder();
  encoder.writeVarUint(MSG_SYNC);
  encoder.writeVarUint(SYNC_STEP2);
  encoder.writeVarUint8Array(diff);
  return encoder.toUint8Array();
}

// ─── Hook ────────────────────────────────────────────────────────────────────

export function useYjsSync({ boardId, token }: UseYjsSyncOptions) {
  const docRef = useRef<Y.Doc | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectAttemptsRef = useRef(0);
  const reconnectTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const manualCloseRef = useRef(false);
  const [synced, setSynced] = useState(false);

  const handleSyncMessage = useCallback(
    (doc: Y.Doc, syncDecoder: Uint8ArrayDecoder, ws: WebSocket) => {
      const syncMessageType = syncDecoder.readVarUint();

      switch (syncMessageType) {
        case SYNC_STEP1: {
          // Server sends its state vector — respond with our diff
          const serverStateVector = syncDecoder.readVarUint8Array();
          const diff = Y.encodeStateAsUpdate(doc, serverStateVector);
          const reply = createSyncStep2Message(diff);
          ws.send(reply);
          break;
        }
        case SYNC_STEP2: {
          // Server sends diff — apply it
          const update = syncDecoder.readVarUint8Array();
          Y.applyUpdate(doc, update, 'remote');
          setSynced(true);
          break;
        }
        case SYNC_UPDATE: {
          // Server broadcasts an update — apply it
          const update = syncDecoder.readVarUint8Array();
          Y.applyUpdate(doc, update, 'remote');
          break;
        }
      }
    },
    []
  );

  const handleMessage = useCallback(
    (doc: Y.Doc, data: Uint8Array, ws: WebSocket) => {
      const decoder = new Uint8ArrayDecoder(data);
      const messageType = decoder.readVarUint();

      switch (messageType) {
        case MSG_SYNC: {
          const syncData = decoder.readVarUint8Array();
          const syncDecoder = new Uint8ArrayDecoder(syncData);
          handleSyncMessage(doc, syncDecoder, ws);
          break;
        }
        // Awareness messages are ignored for now (presence handled by Go WS)
        case MSG_AWARENESS:
          break;
      }
    },
    [handleSyncMessage]
  );

  const connect = useCallback(() => {
    if (!boardId || !token) return;
    if (
      wsRef.current?.readyState === WebSocket.OPEN ||
      wsRef.current?.readyState === WebSocket.CONNECTING
    )
      return;

    manualCloseRef.current = false;

    // Create new Y.Doc for this board
    const doc = new Y.Doc();
    docRef.current = doc;

    const url = `${YJS_WS_BASE}/${boardId}?token=${token}`;
    const ws = new WebSocket(url);
    ws.binaryType = 'arraybuffer';
    wsRef.current = ws;

    ws.onopen = () => {
      reconnectAttemptsRef.current = 0;
      setSynced(false);

      // Send sync step 1: tell the server our state vector so it can reply
      // with the diff. An empty state vector means "send everything".
      const stateVector = Y.encodeStateVector(doc);
      const message = createSyncStep1Message(stateVector);
      ws.send(message);
    };

    ws.onmessage = (event) => {
      const data =
        event.data instanceof ArrayBuffer
          ? new Uint8Array(event.data)
          : new Uint8Array(event.data);
      handleMessage(doc, data, ws);
    };

    ws.onclose = () => {
      wsRef.current = null;
      setSynced(false);

      if (!manualCloseRef.current && reconnectAttemptsRef.current < 10) {
        const delay = Math.min(
          1000 * Math.pow(2, reconnectAttemptsRef.current),
          30000
        );
        reconnectAttemptsRef.current += 1;
        reconnectTimerRef.current = setTimeout(() => connect(), delay);
      }
    };

    ws.onerror = () => {
      // onclose will handle reconnection
    };

    // Listen for local Yjs document changes → broadcast to server
    doc.on('update', (update: Uint8Array, origin: unknown) => {
      if (origin === 'remote') return; // Don't re-send remote updates
      if (ws.readyState === WebSocket.OPEN) {
        // Encode as sync step 2 (update) message
        const encoder = new Uint8ArrayEncoder();
        encoder.writeVarUint(MSG_SYNC);
        encoder.writeVarUint(SYNC_STEP2);
        encoder.writeVarUint8Array(update);
        ws.send(encoder.toUint8Array());
      }
    });
  }, [boardId, token, handleMessage]);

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
    if (docRef.current) {
      docRef.current.destroy();
      docRef.current = null;
    }
    setSynced(false);
  }, []);

  useEffect(() => {
    if (boardId && token) {
      connect();
    }
    return () => disconnect();
  }, [boardId, token, connect, disconnect]);

  return {
    doc: docRef,
    synced,
    disconnect,
  };
}

export default useYjsSync;

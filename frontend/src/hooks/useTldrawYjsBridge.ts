import { useEffect, useRef, useState } from 'react';
import { Editor } from 'tldraw';
import * as Y from 'yjs';
import { useYjsSync } from './useYjsSync';

interface UseTldrawYjsBridgeOptions {
  boardId: string | undefined;
  token: string | null;
  editor: Editor | null;
}

/**
 * Bridges tldraw store changes with a Yjs document so that:
 * - Local tldraw edits are captured and written into the Yjs doc (which then
 *   broadcasts via y-websocket to other clients).
 * - Remote Yjs updates arriving from y-websocket are applied to the tldraw
 *   store.
 */
export function useTldrawYjsBridge({ boardId, token, editor }: UseTldrawYjsBridgeOptions) {
  const { doc: yjsDocRef, synced: yjsSynced } = useYjsSync({ boardId, token });
  const isApplyingRemoteRef = useRef(false);
  const isApplyingLocalRef = useRef(false);
  const [bridgeReady, setBridgeReady] = useState(false);

  // ─── Remote → tldraw ─────────────────────────────────────────────────────
  // When the Yjs document changes due to remote updates, apply them to the
  // tldraw store. We observe the top-level 'shapes' Y.Map inside the doc.
  useEffect(() => {
    const doc = yjsDocRef.current;
    if (!doc || !editor) return;

    const yShapes = doc.getMap<Y.Map<unknown>>('shapes');

    const observer = (event: Y.YMapEvent<Y.Map<unknown>>) => {
      if (isApplyingLocalRef.current) return;
      isApplyingRemoteRef.current = true;

      try {
        editor.store.mergeRemoteChanges(() => {
          event.changes.keys.forEach((change, key) => {
            if (change.action === 'add' || change.action === 'update') {
              const yMap = yShapes.get(key);
              if (!yMap) return;
              const shapeData: Record<string, unknown> = {};
              yMap.forEach((val, k) => {
                shapeData[k] = val;
              });

              try {
                const existing = editor.store.get(key);
                if (existing) {
                  editor.store.update(key, { ...existing, ...shapeData } as any);
                } else {
                  editor.store.create([shapeData as any]);
                }
              } catch {
                // Shape may be invalid — skip silently
              }
            } else if (change.action === 'delete') {
              try {
                editor.store.remove([key]);
              } catch {
                // May already be gone
              }
            }
          });
        });
      } finally {
        isApplyingRemoteRef.current = false;
      }
    };

    yShapes.observe(observer);
    setBridgeReady(true);
    return () => {
      yShapes.unobserve(observer);
      setBridgeReady(false);
    };
  }, [yjsDocRef.current, editor]);

  // ─── tldraw → Remote ─────────────────────────────────────────────────────
  // When tldraw store changes locally, write the affected records into the
  // Yjs doc so they get broadcast.
  useEffect(() => {
    if (!editor || !yjsDocRef.current) return;

    const handleChange = () => {
      if (isApplyingRemoteRef.current) return;
      isApplyingLocalRef.current = true;

      try {
        const doc = yjsDocRef.current!;
        const yShapes = doc.getMap<Y.Map<unknown>>('shapes');

        // Iterate over all shape records in the store
        const allRecords = editor.store.allRecords();
        const currentShapeIds = new Set<string>();

        for (const record of allRecords) {
          if (record.typeName !== 'shape') continue;
          const id = record.id as string;
          currentShapeIds.add(id);

          const existingYMap = yShapes.get(id);
          const recordObj = record as Record<string, unknown>;
          let needsUpdate = true;

          if (existingYMap) {
            // Quick shallow comparison — only write if something changed
            let same = true;
            for (const k of Object.keys(recordObj)) {
              if (existingYMap.get(k) !== recordObj[k]) {
                same = false;
                break;
              }
            }
            if (same) {
              needsUpdate = false;
            }
          }

          if (needsUpdate) {
            const yMap = existingYMap ?? new Y.Map<unknown>();
            // Transact to group the map writes into a single Yjs update
            doc.transact(() => {
              for (const [key, value] of Object.entries(recordObj)) {
                yMap.set(key, value);
              }
            }, 'local');
            if (!existingYMap) {
              yShapes.set(id, yMap);
            }
          }
        }

        // Remove shapes that no longer exist in tldraw
        for (const key of Array.from(yShapes.keys())) {
          if (!currentShapeIds.has(key)) {
            yShapes.delete(key);
          }
        }
      } finally {
        isApplyingLocalRef.current = false;
      }
    };

    const removeListener = editor.on('change', handleChange);
    return () => {
      removeListener();
    };
  }, [editor, yjsDocRef.current]);

  return { yjsSynced, bridgeReady };
}

export default useTldrawYjsBridge;

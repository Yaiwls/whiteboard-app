import React, { useEffect, useState, useCallback, useRef } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { Tldraw, Editor } from 'tldraw';
import 'tldraw/tldraw.css';
import { useBoardStore } from '@/store/boardStore';
import { useWSStore } from '@/store/wsStore';
import { useWebSocket } from '@/hooks/useWebSocket';
import { useTldrawYjsBridge } from '@/hooks/useTldrawYjsBridge';
import { boardsApi } from '@/api/boards';
import { templatesApi } from '@/api/templates';
import PresenceIndicator from '@/components/PresenceIndicator';
import HistoryPanel from '@/components/HistoryPanel';
import PermissionsDialog from '@/components/PermissionsDialog';
import ShareDialog from '@/components/ShareDialog';
import TemplateGallery from '@/components/TemplateGallery';
import CommentsPanel from '@/components/CommentsPanel';
import ChatPanel from '@/components/ChatPanel';
import { STICKY_NOTE_COLORS } from '@/components/shapes/StickyNoteShape';
import { AUTO_SAVE_INTERVAL } from '@/utils/constants';
import ShapePalette from '@/components/ShapePalette';
import {
  ArrowLeft,
  Save,
  History,
  Shield,
  Share2,
  Check,
  Loader2,
  Wifi,
  WifiOff,
  Download,
  StickyNote,
  Bookmark,
  MessageCircle,
  LayoutGrid,
} from 'lucide-react';

const BoardPage: React.FC = () => {
  const { t } = useTranslation();
  const { id: boardId } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { currentBoard, fetchBoard } = useBoardStore();
  const { users, connected } = useWSStore();

  const [showHistory, setShowHistory] = useState(false);
  const [showPermissions, setShowPermissions] = useState(false);
  const [showShare, setShowShare] = useState(false);
  const [showTemplateGallery, setShowTemplateGallery] = useState(false);
  const [showExportMenu, setShowExportMenu] = useState(false);
  const [showStickyColorPicker, setShowStickyColorPicker] = useState(false);
  const [showSaveTemplate, setShowSaveTemplate] = useState(false);
  const [showComments, setShowComments] = useState(false);
  const [showChat, setShowChat] = useState(false);
  const [showShapePalette, setShowShapePalette] = useState(true);
  const [templateName, setTemplateName] = useState('');
  const [saveStatus, setSaveStatus] = useState<'saved' | 'saving' | 'unsaved'>('saved');
  const editorRef = useRef<Editor | null>(null);
  const saveTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const isRemoteUpdateRef = useRef(false);

  const token = localStorage.getItem('access_token');

  // Connect Go WebSocket for presence/cursors/locks
  const { sendMessage } = useWebSocket({
    boardId,
    token,
  });

  // Connect Yjs CRDT sync for real-time board content
  const { yjsSynced, bridgeReady } = useTldrawYjsBridge({
    boardId,
    token,
    editor: editorRef.current,
  });

  // Load board on mount
  useEffect(() => {
    if (boardId) {
      fetchBoard(boardId);
    }
  }, [boardId, fetchBoard]);

  // Load board data into tldraw when board is fetched (initial load only)
  useEffect(() => {
    if (currentBoard?.data && editorRef.current) {
      try {
        const parsed = JSON.parse(currentBoard.data);
        isRemoteUpdateRef.current = true;
        editorRef.current.store.loadSnapshot(parsed);
        isRemoteUpdateRef.current = false;
      } catch {
        // Data might be empty or invalid — ignore
      }
    }
  }, [currentBoard?.data]);

  // Auto-save logic
  const doSave = useCallback(async () => {
    if (!boardId || !editorRef.current) return;
    setSaveStatus('saving');
    try {
      const snapshot = editorRef.current.store.getStoreSnapshot();
      const data = JSON.stringify(snapshot);
      await boardsApi.update(boardId, { data });
      setSaveStatus('saved');
    } catch {
      setSaveStatus('unsaved');
    }
  }, [boardId]);

  const scheduleSave = useCallback(() => {
    if (saveTimeoutRef.current) {
      clearTimeout(saveTimeoutRef.current);
    }
    saveTimeoutRef.current = setTimeout(doSave, AUTO_SAVE_INTERVAL);
  }, [doSave]);

  // On local changes: mark unsaved and schedule auto-save.
  // Real-time sync is handled by the Yjs bridge — no need to send WS patches.
  const handleChange = useCallback(() => {
    if (isRemoteUpdateRef.current) return;
    setSaveStatus('unsaved');
    scheduleSave();
  }, [scheduleSave]);

  const handleManualSave = async () => {
    await doSave();
  };

  const handleRestore = () => {
    if (boardId) fetchBoard(boardId);
    setShowHistory(false);
  };

  // Export handler
  const handleExport = async (format: string) => {
    if (!boardId) return;
    setShowExportMenu(false);
    try {
      const response = await boardsApi.exportBoard(boardId, format);
      const url = window.URL.createObjectURL(new Blob([response.data]));
      const link = document.createElement('a');
      link.href = url;
      link.download = `board-${boardId}.${format}`;
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      window.URL.revokeObjectURL(url);
    } catch {
      // Export failed
    }
  };

  // Sticky note handler
  const handleCreateStickyNote = (color: string) => {
    if (!editorRef.current) return;
    setShowStickyColorPicker(false);
    const editor = editorRef.current;
    const center = editor.viewportPageCenter;
    editor.createShape({
      type: 'geo' as any,
      x: center.x - 100,
      y: center.y - 100,
      props: {
        geo: 'rectangle' as any,
        w: 200,
        h: 200,
        color: color === 'yellow' ? 'yellow' : color === 'pink' ? 'violet' : color === 'green' ? 'green' : color === 'blue' ? 'blue' : color === 'orange' ? 'orange' : 'violet',
        fill: 'semi' as any,
        text: '',
      },
    } as any);
  };

  // Save as template handler
  const handleSaveAsTemplate = async () => {
    if (!boardId || !templateName.trim()) return;
    try {
      await templatesApi.saveAsTemplate(boardId, {
        name: templateName.trim(),
      });
      setShowSaveTemplate(false);
      setTemplateName('');
    } catch {
      // Save failed
    }
  };

  const handleEditorMount = (editor: Editor) => {
    editorRef.current = editor;

    // Load initial board data if already fetched
    if (currentBoard?.data) {
      try {
        const parsed = JSON.parse(currentBoard.data);
        isRemoteUpdateRef.current = true;
        editor.store.loadSnapshot(parsed);
        isRemoteUpdateRef.current = false;
      } catch {
        // Ignore
      }
    }

    // Listen for changes (auto-save trigger only; sync is via Yjs)
    editor.on('change', () => {
      handleChange();
    });
  };

  // Cleanup save timeout on unmount
  useEffect(() => {
    return () => {
      if (saveTimeoutRef.current) {
        clearTimeout(saveTimeoutRef.current);
      }
    };
  }, []);

  return (
    <div className="board-container" style={{ position: 'relative' }}>
      {/* Top toolbar overlay */}
      <div
        style={{
          position: 'absolute',
          top: 0,
          left: 0,
          right: 0,
          height: 48,
          background: 'var(--color-surface)',
          borderBottom: '1px solid var(--color-border)',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          padding: '0 16px',
          zIndex: 100,
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <button
            className="btn btn-secondary btn-sm"
            onClick={() => navigate(-1)}
          >
            <ArrowLeft size={16} />
          </button>
          <span style={{ fontSize: 15, fontWeight: 600 }}>
            {currentBoard?.title || t('common.loading')}
          </span>

          {/* Yjs sync status indicator */}
          <span
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              gap: 4,
              fontSize: 12,
              color: yjsSynced ? 'var(--color-success, #10B981)' : 'var(--color-warning, #F59E0B)',
            }}
            title={yjsSynced ? 'Synced via Yjs' : 'Syncing via Yjs…'}
          >
            {yjsSynced ? <Wifi size={14} /> : <WifiOff size={14} />}
            {yjsSynced ? 'Synced' : 'Syncing'}
          </span>

          {saveStatus === 'saved' && (
            <span className="board-save-status">
              <Check size={14} />
              {t('board.saved')}
            </span>
          )}
          {saveStatus === 'saving' && (
            <span className="board-save-status">
              <Loader2 size={14} style={{ animation: 'spin 0.6s linear infinite' }} />
              {t('board.saving')}
            </span>
          )}
          {saveStatus === 'unsaved' && (
            <span className="board-save-status" style={{ color: 'var(--color-warning)' }}>
              {t('board.unsaved')}
            </span>
          )}
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <div className="board-presence">
            <PresenceIndicator users={users} />
          </div>
          <button className="btn btn-secondary btn-sm" onClick={handleManualSave} title={t('common.save')}>
            <Save size={16} />
          </button>

          {/* Sticky Note button with color picker */}
          <div style={{ position: 'relative' }}>
            <button
              className="btn btn-secondary btn-sm"
              onClick={() => setShowStickyColorPicker(!showStickyColorPicker)}
              title={t('sticky_note.title')}
            >
              <StickyNote size={16} />
            </button>
            {showStickyColorPicker && (
              <div
                style={{
                  position: 'absolute',
                  top: '100%',
                  right: 0,
                  marginTop: 4,
                  background: 'var(--color-surface)',
                  border: '1px solid var(--color-border)',
                  borderRadius: 8,
                  padding: 8,
                  display: 'flex',
                  gap: 6,
                  zIndex: 200,
                  boxShadow: '0 4px 12px rgba(0,0,0,0.1)',
                }}
              >
                {Object.entries(STICKY_NOTE_COLORS).map(([name, color]) => (
                  <button
                    key={name}
                    onClick={() => handleCreateStickyNote(name)}
                    style={{
                      width: 28,
                      height: 28,
                      borderRadius: 4,
                      background: color,
                      border: '1px solid rgba(0,0,0,0.1)',
                      cursor: 'pointer',
                    }}
                    title={t(`sticky_note.${name}`)}
                  />
                ))}
              </div>
            )}
          </div>

          {/* Export button with dropdown */}
          <div style={{ position: 'relative' }}>
            <button
              className="btn btn-secondary btn-sm"
              onClick={() => setShowExportMenu(!showExportMenu)}
              title={t('export.title')}
            >
              <Download size={16} />
            </button>
            {showExportMenu && (
              <div
                style={{
                  position: 'absolute',
                  top: '100%',
                  right: 0,
                  marginTop: 4,
                  background: 'var(--color-surface)',
                  border: '1px solid var(--color-border)',
                  borderRadius: 8,
                  padding: 8,
                  minWidth: 160,
                  zIndex: 200,
                  boxShadow: '0 4px 12px rgba(0,0,0,0.1)',
                }}
              >
                <div style={{ fontSize: 12, fontWeight: 600, padding: '4px 8px', color: 'var(--color-textSecondary)' }}>
                  {t('export.format')}
                </div>
                <button
                  onClick={() => handleExport('json')}
                  style={{
                    display: 'block',
                    width: '100%',
                    textAlign: 'left',
                    padding: '8px',
                    border: 'none',
                    background: 'transparent',
                    cursor: 'pointer',
                    borderRadius: 4,
                    fontSize: 13,
                  }}
                  onMouseEnter={(e) => { e.currentTarget.style.background = 'var(--color-background, #F9FAFB)'; }}
                  onMouseLeave={(e) => { e.currentTarget.style.background = 'transparent'; }}
                >
                  {t('export.json')}
                </button>
              </div>
            )}
          </div>

          {/* Save as Template button */}
          <div style={{ position: 'relative' }}>
            <button
              className="btn btn-secondary btn-sm"
              onClick={() => setShowSaveTemplate(!showSaveTemplate)}
              title={t('templates.save_as_template')}
            >
              <Bookmark size={16} />
            </button>
            {showSaveTemplate && (
              <div
                style={{
                  position: 'absolute',
                  top: '100%',
                  right: 0,
                  marginTop: 4,
                  background: 'var(--color-surface)',
                  border: '1px solid var(--color-border)',
                  borderRadius: 8,
                  padding: 12,
                  minWidth: 240,
                  zIndex: 200,
                  boxShadow: '0 4px 12px rgba(0,0,0,0.1)',
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 8,
                }}
              >
                <label style={{ fontSize: 12, fontWeight: 600, color: 'var(--color-textSecondary)' }}>
                  {t('templates.template_name')}
                </label>
                <input
                  type="text"
                  value={templateName}
                  onChange={(e) => setTemplateName(e.target.value)}
                  placeholder={currentBoard?.title ? currentBoard.title + ' (template)' : 'Template name'}
                  style={{
                    padding: '6px 10px',
                    borderRadius: 4,
                    border: '1px solid var(--color-border)',
                    fontSize: 13,
                  }}
                />
                <button
                  className="btn btn-primary btn-sm"
                  onClick={handleSaveAsTemplate}
                  disabled={!templateName.trim()}
                >
                  {t('templates.save_as_template')}
                </button>
              </div>
            )}
          </div>

          <button
            className="btn btn-secondary btn-sm"
            onClick={() => setShowHistory(!showHistory)}
            title={t('history.title')}
          >
            <History size={16} />
          </button>
          <button
            className="btn btn-secondary btn-sm"
            onClick={() => setShowPermissions(true)}
            title={t('board.permissions')}
          >
            <Shield size={16} />
          </button>
          <button
            className="btn btn-secondary btn-sm"
            onClick={() => setShowShare(true)}
            title={t('share.title')}
          >
            <Share2 size={16} />
          </button>
          <button
            className="btn btn-secondary btn-sm"
            onClick={() => setShowShapePalette(!showShapePalette)}
            title={t('shapes.open_palette')}
            style={showShapePalette ? { background: 'var(--color-primary)', color: '#fff' } : {}}
          >
            <LayoutGrid size={16} />
          </button>
          <button
            className="btn btn-secondary btn-sm"
            onClick={() => { setShowComments(!showComments); setShowChat(false); }}
            title={t('comments.title')}
            style={showComments ? { background: 'var(--color-primary)', color: '#fff' } : {}}
          >
            <MessageCircle size={16} />
          </button>
          <button
            className="btn btn-secondary btn-sm"
            onClick={() => { setShowChat(!showChat); setShowComments(false); }}
            title={t('chat.title')}
            style={showChat ? { background: 'var(--color-primary)', color: '#fff' } : {}}
          >
            <MessageCircle size={16} />
          </button>
        </div>
      </div>

      {/* Shape Palette sidebar */}
      <ShapePalette
        editor={editorRef.current}
        visible={showShapePalette}
        onToggle={() => setShowShapePalette(!showShapePalette)}
      />

      {/* tldraw canvas */}
      <div style={{ position: 'absolute', top: 48, left: showShapePalette ? 260 : 0, right: 0, bottom: 0, transition: 'left 0.15s ease' }}>
        <Tldraw
          onMount={handleEditorMount}
          autoFocus
        />
      </div>

      {/* History panel sidebar */}
      {showHistory && boardId && (
        <div
          style={{
            position: 'absolute',
            top: 48,
            right: 0,
            bottom: 0,
            zIndex: 50,
          }}
        >
          <HistoryPanel
            boardId={boardId}
            onRestore={handleRestore}
          />
        </div>
      )}

      {/* Comments panel sidebar */}
      {showComments && boardId && (
        <div
          style={{
            position: 'absolute',
            top: 48,
            right: 0,
            bottom: 0,
            zIndex: 50,
          }}
        >
          <CommentsPanel
            boardId={boardId}
            onClose={() => setShowComments(false)}
          />
        </div>
      )}

      {/* Chat panel sidebar */}
      {showChat && boardId && (
        <div
          style={{
            position: 'absolute',
            top: 48,
            right: 0,
            bottom: 0,
            zIndex: 50,
          }}
        >
          <ChatPanel
            boardId={boardId}
            onClose={() => setShowChat(false)}
          />
        </div>
      )}

      {/* Permissions dialog */}
      {showPermissions && boardId && (
        <PermissionsDialog
          boardId={boardId}
          onClose={() => setShowPermissions(false)}
        />
      )}

      {/* Share dialog */}
      {showShare && boardId && (
        <ShareDialog
          boardId={boardId}
          onClose={() => setShowShare(false)}
        />
      )}

      {/* Template gallery */}
      {showTemplateGallery && (
        <TemplateGallery
          onSelect={(data) => {
            setShowTemplateGallery(false);
            if (editorRef.current) {
              try {
                const parsed = JSON.parse(data);
                isRemoteUpdateRef.current = true;
                editorRef.current.store.loadSnapshot(parsed);
                isRemoteUpdateRef.current = false;
              } catch {
                // Invalid template data
              }
            }
          }}
          onClose={() => setShowTemplateGallery(false)}
        />
      )}
    </div>
  );
};

export default BoardPage;

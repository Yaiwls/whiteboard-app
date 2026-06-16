import React, { useEffect, useState, useRef } from 'react';
import { useParams } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { Tldraw, Editor } from 'tldraw';
import 'tldraw/tldraw.css';
import { shareApi } from '@/api/share';
import type { PublicBoard } from '@/types';
import { Lock, Loader2 } from 'lucide-react';

const SharedBoardPage: React.FC = () => {
  const { t } = useTranslation();
  const { token } = useParams<{ token: string }>();

  const [boardData, setBoardData] = useState<PublicBoard | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [needsPassword, setNeedsPassword] = useState(false);
  const [password, setPassword] = useState('');
  const [accessing, setAccessing] = useState(false);
  const editorRef = useRef<Editor | null>(null);

  // On mount, check share link info
  useEffect(() => {
    if (!token) {
      setError('Invalid link');
      setLoading(false);
      return;
    }

    const checkInfo = async () => {
      try {
        const response = await shareApi.getShareLinkInfo(token);
        const info = response.data;

        if (info.requires_password) {
          setNeedsPassword(true);
          setLoading(false);
        } else {
          // Access without password
          await accessBoard();
        }
      } catch (err: any) {
        const message = err.response?.data?.message || err.message || t('common.error');
        setError(message);
        setLoading(false);
      }
    };

    checkInfo();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [token]);

  const accessBoard = async (pwd?: string) => {
    if (!token) return;
    setAccessing(true);
    setError('');
    try {
      const response = await shareApi.accessShareLink(token, pwd);
      setBoardData(response.data);
      setNeedsPassword(false);
    } catch (err: any) {
      if (err.response?.status === 401 || err.response?.data?.message?.toLowerCase().includes('password')) {
        setNeedsPassword(true);
        setError(t('share.wrong_password'));
      } else {
        const message = err.response?.data?.message || err.message || t('common.error');
        setError(message);
      }
    } finally {
      setLoading(false);
      setAccessing(false);
    }
  };

  const handlePasswordSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    accessBoard(password);
  };

  const handleEditorMount = (editor: Editor) => {
    editorRef.current = editor;

    // Set read-only mode if viewer
    if (boardData?.permission === 'viewer') {
      editor.setCurrentTool('hand');
      editor.setOptions({ isReadonly: true });
    }

    // Load board data if available
    if (boardData?.data) {
      try {
        const parsed = JSON.parse(boardData.data);
        editor.store.loadSnapshot(parsed);
      } catch {
        // Data might be empty or invalid
      }
    }
  };

  // Load board data into tldraw when boardData arrives after editor mount
  useEffect(() => {
    if (boardData?.data && editorRef.current) {
      try {
        const parsed = JSON.parse(boardData.data);
        editorRef.current.store.loadSnapshot(parsed);
      } catch {
        // Data might be empty or invalid
      }
    }

    // Set read-only if viewer
    if (boardData && editorRef.current && boardData.permission === 'viewer') {
      editorRef.current.setOptions({ isReadonly: true });
    }
  }, [boardData]);

  // Loading state
  if (loading || accessing) {
    return (
      <div style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        height: '100vh',
        background: 'var(--color-bg, #f8f9fa)',
      }}>
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 12 }}>
          <Loader2 size={32} style={{ animation: 'spin 0.6s linear infinite', color: 'var(--color-primary)' }} />
          <span style={{ color: 'var(--color-text-secondary)', fontSize: 14 }}>{t('common.loading')}</span>
        </div>
      </div>
    );
  }

  // Error state (not password-related)
  if (error && !needsPassword) {
    return (
      <div style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        height: '100vh',
        background: 'var(--color-bg, #f8f9fa)',
      }}>
        <div style={{ textAlign: 'center' }}>
          <h2 style={{ color: 'var(--color-danger)', marginBottom: 8 }}>{t('common.error')}</h2>
          <p style={{ color: 'var(--color-text-secondary)' }}>{error}</p>
        </div>
      </div>
    );
  }

  // Password prompt
  if (needsPassword && !boardData) {
    return (
      <div style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        height: '100vh',
        background: 'var(--color-bg, #f8f9fa)',
      }}>
        <div style={{
          background: 'var(--color-surface, #fff)',
          borderRadius: 12,
          padding: 32,
          width: 360,
          boxShadow: '0 4px 24px rgba(0,0,0,0.08)',
          border: '1px solid var(--color-border)',
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 16 }}>
            <Lock size={20} style={{ color: 'var(--color-primary)' }} />
            <h2 style={{ margin: 0, fontSize: 18, fontWeight: 600 }}>{t('share.shared_board')}</h2>
          </div>

          <p style={{ color: 'var(--color-text-secondary)', fontSize: 14, marginBottom: 16 }}>
            {t('share.enter_password')}
          </p>

          {error && (
            <div style={{ color: 'var(--color-danger)', fontSize: 14, marginBottom: 12, padding: '8px 12px', background: '#FEF2F2', borderRadius: 'var(--radius)' }}>
              {error}
            </div>
          )}

          <form onSubmit={handlePasswordSubmit}>
            <div className="input-group">
              <input
                className="input"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder={t('share.password')}
                autoFocus
              />
            </div>
            <button
              className="btn btn-primary"
              type="submit"
              disabled={!password.trim()}
              style={{ width: '100%', justifyContent: 'center', marginTop: 8 }}
            >
              {t('share.access_board')}
            </button>
          </form>
        </div>
      </div>
    );
  }

  // Board view
  return (
    <div style={{ position: 'relative', height: '100vh', display: 'flex', flexDirection: 'column' }}>
      {/* Header bar */}
      <div style={{
        height: 44,
        background: 'var(--color-surface, #fff)',
        borderBottom: '1px solid var(--color-border)',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        padding: '0 16px',
        zIndex: 100,
        flexShrink: 0,
      }}>
        <span style={{ fontSize: 15, fontWeight: 600 }}>
          {boardData?.title || t('share.shared_board')}
        </span>
        {boardData?.permission === 'viewer' && (
          <span style={{
            marginLeft: 8,
            fontSize: 12,
            padding: '2px 8px',
            borderRadius: 4,
            background: 'var(--color-primary-light, #EEF2FF)',
            color: 'var(--color-primary)',
            fontWeight: 500,
          }}>
            {t('share.view_only')}
          </span>
        )}
      </div>

      {/* tldraw canvas */}
      <div style={{ flex: 1, position: 'relative' }}>
        <Tldraw
          onMount={handleEditorMount}
          autoFocus
        />
      </div>

      {/* Footer */}
      <div style={{
        height: 32,
        background: 'var(--color-surface, #fff)',
        borderTop: '1px solid var(--color-border)',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        flexShrink: 0,
      }}>
        <span style={{ fontSize: 11, color: 'var(--color-text-secondary)' }}>
          {t('share.powered_by')}
        </span>
      </div>
    </div>
  );
};

export default SharedBoardPage;

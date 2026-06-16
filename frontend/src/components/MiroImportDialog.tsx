import React, { useState, useRef, useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import { miroApi } from '@/api/miro';
import type { MiroBoardInfo, MiroImportDTO } from '@/types';
import { Upload, Link, Check, Loader2, FileJson, X } from 'lucide-react';

interface MiroImportDialogProps {
  workspaceId: string;
  onClose: () => void;
  onImported?: () => void;
}

type Tab = 'file' | 'api';

const MiroImportDialog: React.FC<MiroImportDialogProps> = ({ workspaceId, onClose, onImported }) => {
  const { t } = useTranslation();
  const navigate = useNavigate();

  const [activeTab, setActiveTab] = useState<Tab>('file');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // File tab state
  const [dragOver, setDragOver] = useState(false);
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [fileResult, setFileResult] = useState<MiroImportDTO | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  // API tab state
  const [accessToken, setAccessToken] = useState('');
  const [boards, setBoards] = useState<MiroBoardInfo[]>([]);
  const [selectedBoards, setSelectedBoards] = useState<Set<string>>(new Set());
  const [connected, setConnected] = useState(false);
  const [importResults, setImportResults] = useState<Map<string, MiroImportDTO>>(new Map());
  const [importingBoards, setImportingBoards] = useState<Set<string>>(new Set());

  // ─── File tab handlers ───

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(true);
  }, []);

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(false);
  }, []);

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(false);
    const file = e.dataTransfer.files[0];
    if (file && file.name.endsWith('.json')) {
      setSelectedFile(file);
      setError(null);
    } else {
      setError(t('miro.invalid_format'));
    }
  }, [t]);

  const handleFileSelect = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      if (file.size > 50 * 1024 * 1024) {
        setError(t('miro.file_too_large'));
        return;
      }
      setSelectedFile(file);
      setError(null);
    }
  }, [t]);

  const handleFileUpload = async () => {
    if (!selectedFile) return;
    setLoading(true);
    setError(null);
    try {
      const res = await miroApi.importFromFile(workspaceId, selectedFile);
      setFileResult(res.data);
      onImported?.();
    } catch (err: any) {
      const msg = err.response?.data?.error || err.message;
      setError(msg || t('miro.invalid_format'));
    } finally {
      setLoading(false);
    }
  };

  // ─── API tab handlers ───

  const handleConnect = async () => {
    if (!accessToken.trim()) return;
    setLoading(true);
    setError(null);
    try {
      const res = await miroApi.listBoards(accessToken.trim());
      setBoards(res.data || []);
      setConnected(true);
      setSelectedBoards(new Set());
      setImportResults(new Map());
    } catch (err: any) {
      const msg = err.response?.data?.error || err.message;
      setError(msg || t('miro.error_connecting'));
      setConnected(false);
    } finally {
      setLoading(false);
    }
  };

  const toggleBoard = (boardId: string) => {
    setSelectedBoards((prev) => {
      const next = new Set(prev);
      if (next.has(boardId)) {
        next.delete(boardId);
      } else {
        next.add(boardId);
      }
      return next;
    });
  };

  const handleImportSelected = async () => {
    if (selectedBoards.size === 0) return;
    setError(null);

    for (const boardId of selectedBoards) {
      setImportingBoards((prev) => new Set(prev).add(boardId));
      try {
        const res = await miroApi.importFromAPI(workspaceId, accessToken.trim(), boardId);
        setImportResults((prev) => new Map(prev).set(boardId, res.data));
      } catch (err: any) {
        const msg = err.response?.data?.error || err.message;
        setError(msg);
      } finally {
        setImportingBoards((prev) => {
          const next = new Set(prev);
          next.delete(boardId);
          return next;
        });
      }
    }
    onImported?.();
  };

  const allImported = connected && importResults.size === selectedBoards.size && selectedBoards.size > 0 && importingBoards.size === 0;

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal fade-in" onClick={(e) => e.stopPropagation()} style={{ maxWidth: 560, width: '100%' }}>
        {/* Header */}
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 }}>
          <h2 className="modal-title" style={{ margin: 0 }}>{t('miro.title')}</h2>
          <button
            onClick={onClose}
            style={{
              display: 'flex', alignItems: 'center', justifyContent: 'center',
              padding: 4, minWidth: 0, background: 'transparent',
              border: 'none', color: 'var(--color-text-secondary)', cursor: 'pointer',
            }}
          >
            <X size={18} />
          </button>
        </div>

        {/* Tabs */}
        <div style={{ display: 'flex', gap: 0, marginBottom: 20, borderBottom: '2px solid var(--color-border)' }}>
          {(['file', 'api'] as Tab[]).map((tab) => (
            <button
              key={tab}
              onClick={() => { setActiveTab(tab); setError(null); }}
              style={{
                flex: 1, padding: '10px 16px', border: 'none', cursor: 'pointer',
                background: activeTab === tab ? 'var(--color-primary-light)' : 'transparent',
                color: activeTab === tab ? 'var(--color-primary)' : 'var(--color-text-secondary)',
                fontWeight: activeTab === tab ? 600 : 400, fontSize: 14,
                borderBottom: activeTab === tab ? '2px solid var(--color-primary)' : '2px solid transparent',
                marginBottom: -2, display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 8,
              }}
            >
              {tab === 'file' ? <Upload size={16} /> : <Link size={16} />}
              {tab === 'file' ? t('miro.file_tab') : t('miro.api_tab')}
            </button>
          ))}
        </div>

        {/* Error */}
        {error && (
          <div style={{
            padding: '10px 14px', marginBottom: 16, borderRadius: 'var(--radius)',
            background: '#FEE2E2', color: '#991B1B', fontSize: 14,
          }}>
            {error}
          </div>
        )}

        {/* File Tab */}
        {activeTab === 'file' && !fileResult && (
          <>
            <div
              onDragOver={handleDragOver}
              onDragLeave={handleDragLeave}
              onDrop={handleDrop}
              onClick={() => fileInputRef.current?.click()}
              style={{
                border: `2px dashed ${dragOver ? 'var(--color-primary)' : 'var(--color-border)'}`,
                borderRadius: 'var(--radius)', padding: 40, textAlign: 'center',
                cursor: 'pointer', transition: 'all 0.2s',
                background: dragOver ? 'var(--color-primary-light)' : 'var(--color-bg-secondary)',
              }}
            >
              <FileJson size={40} style={{ color: 'var(--color-text-secondary)', marginBottom: 12 }} />
              <p style={{ color: 'var(--color-text-secondary)', fontSize: 14, margin: 0 }}>
                {t('miro.dropzone')}
              </p>
              {selectedFile && (
                <p style={{ color: 'var(--color-primary)', fontSize: 13, marginTop: 8, fontWeight: 500 }}>
                  {selectedFile.name} ({(selectedFile.size / 1024).toFixed(1)} KB)
                </p>
              )}
              <input
                ref={fileInputRef}
                type="file"
                accept=".json"
                onChange={handleFileSelect}
                style={{ display: 'none' }}
              />
            </div>

            <div className="modal-actions" style={{ marginTop: 20 }}>
              <button className="btn btn-secondary" onClick={onClose}>
                {t('common.cancel')}
              </button>
              <button
                className="btn btn-primary"
                onClick={handleFileUpload}
                disabled={!selectedFile || loading}
              >
                {loading ? <Loader2 size={16} className="spin" /> : <Upload size={16} />}
                {loading ? t('miro.importing') : t('miro.upload')}
              </button>
            </div>
          </>
        )}

        {/* File success */}
        {activeTab === 'file' && fileResult && (
          <div style={{ textAlign: 'center', padding: '20px 0' }}>
            <div style={{
              width: 56, height: 56, borderRadius: '50%', background: '#D1FAE5',
              display: 'flex', alignItems: 'center', justifyContent: 'center',
              margin: '0 auto 16px',
            }}>
              <Check size={28} style={{ color: '#059669' }} />
            </div>
            <p style={{ fontSize: 16, fontWeight: 600, margin: '0 0 4px' }}>
              {t('miro.import_success', { count: fileResult.items_imported })}
            </p>
            <p style={{ color: 'var(--color-text-secondary)', fontSize: 14, margin: '8px 0 20px' }}>
              {fileResult.miro_board_name || 'Miro Board'}
            </p>
            <div style={{ display: 'flex', gap: 8, justifyContent: 'center' }}>
              <button className="btn btn-secondary" onClick={onClose}>
                {t('common.close')}
              </button>
              <button className="btn btn-primary" onClick={() => navigate(`/board/${fileResult.board_id}`)}>
                {t('miro.open_board')}
              </button>
            </div>
          </div>
        )}

        {/* API Tab */}
        {activeTab === 'api' && !connected && (
          <>
            <div className="input-group">
              <label className="input-label">{t('miro.access_token')}</label>
              <input
                className="input"
                type="password"
                value={accessToken}
                onChange={(e) => setAccessToken(e.target.value)}
                placeholder={t('miro.access_token')}
                onKeyDown={(e) => e.key === 'Enter' && handleConnect()}
              />
              <p style={{ fontSize: 12, color: 'var(--color-text-secondary)', margin: '4px 0 0' }}>
                {t('miro.access_token_help')}
              </p>
            </div>

            <div className="modal-actions" style={{ marginTop: 20 }}>
              <button className="btn btn-secondary" onClick={onClose}>
                {t('common.cancel')}
              </button>
              <button
                className="btn btn-primary"
                onClick={handleConnect}
                disabled={!accessToken.trim() || loading}
              >
                {loading ? <Loader2 size={16} className="spin" /> : <Link size={16} />}
                {loading ? t('miro.connecting') : t('miro.connect')}
              </button>
            </div>
          </>
        )}

        {/* API Tab — board list */}
        {activeTab === 'api' && connected && (
          <>
            <p style={{ fontSize: 14, fontWeight: 600, marginBottom: 12 }}>
              {t('miro.select_boards')}
            </p>

            {boards.length === 0 ? (
              <div style={{ textAlign: 'center', padding: 24, color: 'var(--color-text-secondary)' }}>
                {t('miro.no_boards')}
              </div>
            ) : (
              <div style={{ maxHeight: 280, overflowY: 'auto', border: '1px solid var(--color-border)', borderRadius: 'var(--radius)' }}>
                {boards.map((board) => {
                  const result = importResults.get(board.id);
                  const importing = importingBoards.has(board.id);
                  return (
                    <label
                      key={board.id}
                      style={{
                        display: 'flex', alignItems: 'center', gap: 10,
                        padding: '10px 14px', cursor: 'pointer',
                        borderBottom: '1px solid var(--color-border)',
                        background: result ? '#F0FDF4' : 'transparent',
                      }}
                    >
                      <input
                        type="checkbox"
                        checked={selectedBoards.has(board.id)}
                        onChange={() => toggleBoard(board.id)}
                        disabled={!!result || importing}
                      />
                      <div style={{ flex: 1 }}>
                        <div style={{ fontSize: 14, fontWeight: 500 }}>{board.name}</div>
                        {board.description && (
                          <div style={{ fontSize: 12, color: 'var(--color-text-secondary)' }}>{board.description}</div>
                        )}
                      </div>
                      {importing && <Loader2 size={16} className="spin" style={{ color: 'var(--color-primary)' }} />}
                      {result && <Check size={16} style={{ color: '#059669' }} />}
                    </label>
                  );
                })}
              </div>
            )}

            <div className="modal-actions" style={{ marginTop: 20 }}>
              <button className="btn btn-secondary" onClick={onClose}>
                {allImported ? t('common.close') : t('common.cancel')}
              </button>
              {!allImported && (
                <button
                  className="btn btn-primary"
                  onClick={handleImportSelected}
                  disabled={selectedBoards.size === 0 || importingBoards.size > 0}
                >
                  {importingBoards.size > 0 ? (
                    <><Loader2 size={16} className="spin" /> {t('miro.importing')}</>
                  ) : (
                    <><Upload size={16} /> {t('miro.import_selected')}</>
                  )}
                </button>
              )}
            </div>
          </>
        )}
      </div>
    </div>
  );
};

export default MiroImportDialog;

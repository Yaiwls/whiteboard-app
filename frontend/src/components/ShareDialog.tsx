import React, { useEffect, useState, useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { shareApi } from '@/api/share';
import type { ShareLink, CreateShareLinkRequest } from '@/types';
import { Link, Copy, Check, Trash2, Lock, Globe, Clock, X } from 'lucide-react';

interface ShareDialogProps {
  boardId: string;
  onClose: () => void;
}

const ShareDialog: React.FC<ShareDialogProps> = ({ boardId, onClose }) => {
  const { t } = useTranslation();

  const [links, setLinks] = useState<ShareLink[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Form state
  const [permission, setPermission] = useState<'viewer' | 'editor'>('viewer');
  const [password, setPassword] = useState('');
  const [expiresAt, setExpiresAt] = useState('');
  const [creating, setCreating] = useState(false);

  // Copy state per link
  const [copiedId, setCopiedId] = useState<string | null>(null);

  const fetchLinks = useCallback(async () => {
    try {
      const response = await shareApi.listShareLinks(boardId);
      setLinks(response.data);
    } catch {
      setError(t('common.error'));
    } finally {
      setLoading(false);
    }
  }, [boardId, t]);

  useEffect(() => {
    fetchLinks();
  }, [fetchLinks]);

  const handleCreate = async () => {
    setError('');
    setCreating(true);
    try {
      const data: CreateShareLinkRequest = {
        permission,
      };
      if (password.trim()) {
        data.password = password.trim();
      }
      if (expiresAt) {
        data.expires_at = new Date(expiresAt).toISOString();
      }
      await shareApi.createShareLink(boardId, data);
      await fetchLinks();
      setPassword('');
      setExpiresAt('');
    } catch (err: any) {
      const message = err.response?.data?.message || err.message || t('common.error');
      setError(message);
    } finally {
      setCreating(false);
    }
  };

  const handleDelete = async (shareId: string) => {
    setError('');
    try {
      await shareApi.deleteShareLink(boardId, shareId);
      setLinks((prev) => prev.filter((l) => l.id !== shareId));
    } catch (err: any) {
      const message = err.response?.data?.message || err.message || t('common.error');
      setError(message);
    }
  };

  const handleCopy = async (link: ShareLink) => {
    try {
      await navigator.clipboard.writeText(link.url);
      setCopiedId(link.id);
      setTimeout(() => setCopiedId(null), 2000);
    } catch {
      // Fallback
      const textArea = document.createElement('textarea');
      textArea.value = link.url;
      document.body.appendChild(textArea);
      textArea.select();
      document.execCommand('copy');
      document.body.removeChild(textArea);
      setCopiedId(link.id);
      setTimeout(() => setCopiedId(null), 2000);
    }
  };

  const isExpired = (expiresAt?: string): boolean => {
    if (!expiresAt) return false;
    return new Date(expiresAt).getTime() < Date.now();
  };

  const formatDate = (dateStr: string): string => {
    return new Date(dateStr).toLocaleDateString(undefined, {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal fade-in" onClick={(e) => e.stopPropagation()} style={{ width: 480 }}>
        {/* Header */}
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 16 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <Link size={20} style={{ color: 'var(--color-primary)' }} />
            <h2 className="modal-title" style={{ margin: 0 }}>{t('share.title')}</h2>
          </div>
          <button
            onClick={onClose}
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              width: 28,
              height: 28,
              border: 'none',
              borderRadius: 'var(--radius)',
              background: 'transparent',
              cursor: 'pointer',
              color: 'var(--color-text-secondary)',
            }}
          >
            <X size={18} />
          </button>
        </div>

        {error && (
          <div style={{ color: 'var(--color-danger)', fontSize: 14, marginBottom: 12, padding: '8px 12px', background: '#FEF2F2', borderRadius: 'var(--radius)' }}>
            {error}
          </div>
        )}

        {/* Create form */}
        <div style={{ marginBottom: 20 }}>
          <div className="input-group">
            <label className="input-label">{t('share.permission')}</label>
            <select
              className="input"
              value={permission}
              onChange={(e) => setPermission(e.target.value as 'viewer' | 'editor')}
            >
              <option value="viewer">{t('share.viewer')}</option>
              <option value="editor">{t('share.editor')}</option>
            </select>
          </div>

          <div className="input-group">
            <label className="input-label">{t('share.password_optional')}</label>
            <input
              className="input"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder={t('share.password')}
            />
          </div>

          <div className="input-group">
            <label className="input-label">{t('share.expiration')}</label>
            <input
              className="input"
              type="datetime-local"
              value={expiresAt}
              onChange={(e) => setExpiresAt(e.target.value)}
              min={new Date().toISOString().slice(0, 16)}
            />
            {!expiresAt && (
              <span style={{ fontSize: 12, color: 'var(--color-text-secondary)', marginTop: 4 }}>
                {t('share.no_expiration')}
              </span>
            )}
          </div>

          <button
            className="btn btn-primary"
            onClick={handleCreate}
            disabled={creating}
            style={{ width: '100%', justifyContent: 'center' }}
          >
            <Link size={16} />
            {creating ? t('common.loading') : t('share.create_link')}
          </button>
        </div>

        {/* Active links */}
        <div style={{ borderTop: '1px solid var(--color-border)', paddingTop: 16 }}>
          <h4 style={{ fontSize: 14, fontWeight: 600, marginBottom: 8 }}>{t('share.active_links')}</h4>

          {loading ? (
            <div style={{ display: 'flex', justifyContent: 'center', padding: 24 }}>
              <div className="spinner" />
            </div>
          ) : links.length === 0 ? (
            <p style={{ color: 'var(--color-text-secondary)', fontSize: 14, textAlign: 'center', padding: 16 }}>
              —
            </p>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              {links.map((link) => {
                const expired = isExpired(link.expires_at);
                return (
                  <div
                    key={link.id}
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      gap: 8,
                      padding: '8px 12px',
                      borderRadius: 'var(--radius)',
                      background: 'var(--color-bg)',
                      opacity: expired ? 0.5 : 1,
                    }}
                  >
                    <div style={{ flex: 1, minWidth: 0 }}>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 2 }}>
                        <Globe size={14} style={{ color: 'var(--color-text-secondary)', flexShrink: 0 }} />
                        <span
                          style={{
                            fontSize: 13,
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                            whiteSpace: 'nowrap',
                          }}
                        >
                          {link.url}
                        </span>
                      </div>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12, color: 'var(--color-text-secondary)' }}>
                        <span
                          style={{
                            padding: '1px 6px',
                            borderRadius: 4,
                            background: 'var(--color-primary-light)',
                            color: 'var(--color-primary)',
                            fontWeight: 500,
                          }}
                        >
                          {link.permission === 'viewer' ? t('share.view_only') : t('share.can_edit')}
                        </span>
                        {link.has_password && (
                          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 2 }} title={t('share.protected')}>
                            <Lock size={12} />
                          </span>
                        )}
                        {link.expires_at && (
                          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 2 }}>
                            <Clock size={12} />
                            {expired ? t('share.expired') : `${t('share.expires')} ${formatDate(link.expires_at)}`}
                          </span>
                        )}
                      </div>
                    </div>
                    <button
                      className="btn btn-secondary btn-sm"
                      onClick={() => handleCopy(link)}
                      title={t('share.copy_link')}
                      style={{ display: 'flex', alignItems: 'center', flexShrink: 0 }}
                    >
                      {copiedId === link.id ? <Check size={14} style={{ color: 'var(--color-success)' }} /> : <Copy size={14} />}
                    </button>
                    <button
                      className="btn btn-secondary btn-sm"
                      onClick={() => handleDelete(link.id)}
                      title={t('share.delete_link')}
                      style={{ display: 'flex', alignItems: 'center', flexShrink: 0, color: 'var(--color-danger)' }}
                    >
                      <Trash2 size={14} />
                    </button>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default ShareDialog;

import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { boardsApi } from '@/api/boards';
import type { BoardPermissionDTO, GrantBoardPermissionRequest } from '@/types';
import { ROLE_IDS } from '@/utils/constants';
import { X, Plus, Trash2, Shield } from 'lucide-react';

interface PermissionsDialogProps {
  boardId: string;
  onClose: () => void;
}

const PermissionsDialog: React.FC<PermissionsDialogProps> = ({ boardId, onClose }) => {
  const { t } = useTranslation();

  const [permissions, setPermissions] = useState<BoardPermissionDTO[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [userId, setUserId] = useState('');
  const [role, setRole] = useState<string>(String(ROLE_IDS.viewer));
  const [adding, setAdding] = useState(false);

  const fetchPermissions = async () => {
    try {
      const response = await boardsApi.getPermissions(boardId);
      setPermissions(response.data);
    } catch {
      setError(t('common.error'));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchPermissions();
  }, [boardId]);

  const handleAddPermission = async () => {
    if (!userId.trim()) return;
    setError('');
    setAdding(true);
    try {
      const data: GrantBoardPermissionRequest = {
        user_id: userId.trim(),
        role_id: role,
      };
      await boardsApi.setPermission(boardId, data);
      await fetchPermissions();
      setUserId('');
    } catch (err: any) {
      const message = err.response?.data?.message || err.message || t('common.error');
      setError(message);
    } finally {
      setAdding(false);
    }
  };

  const handleRemovePermission = async (permUserId: string) => {
    setError('');
    try {
      // Remove permission by setting role to 'none'
      await boardsApi.setPermission(boardId, { user_id: permUserId, role_id: 'none' });
      setPermissions((prev) => prev.filter((p) => p.user_id !== permUserId));
    } catch (err: any) {
      const message = err.response?.data?.message || err.message || t('common.error');
      setError(message);
    }
  };

  const getRoleName = (roleId: string): string => {
    const numId = Number(roleId);
    if (numId === ROLE_IDS.admin) return t('workspace.role.admin');
    if (numId === ROLE_IDS.editor) return t('workspace.role.editor');
    if (numId === ROLE_IDS.viewer) return t('workspace.role.viewer');
    return roleId;
  };

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal fade-in" onClick={(e) => e.stopPropagation()}>
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 16 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <Shield size={20} style={{ color: 'var(--color-primary)' }} />
            <h2 className="modal-title" style={{ margin: 0 }}>{t('board.permissions')}</h2>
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

        {loading ? (
          <div style={{ display: 'flex', justifyContent: 'center', padding: 24 }}>
            <div className="spinner" />
          </div>
        ) : (
          <>
            {/* Current permissions list */}
            <div style={{ marginBottom: 16 }}>
              {permissions.length === 0 && (
                <p style={{ color: 'var(--color-text-secondary)', fontSize: 14, textAlign: 'center', padding: 16 }}>
                  No permissions set
                </p>
              )}
              {permissions.map((perm) => (
                <div
                  key={perm.id}
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    padding: '8px 12px',
                    borderRadius: 'var(--radius)',
                    marginBottom: 4,
                    background: 'var(--color-bg)',
                  }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    <span style={{ fontSize: 14, fontWeight: 500 }}>
                      {perm.user_name || perm.user_id}
                    </span>
                    <span
                      style={{
                        fontSize: 12,
                        padding: '2px 8px',
                        borderRadius: 4,
                        background: 'var(--color-primary-light)',
                        color: 'var(--color-primary)',
                        fontWeight: 500,
                      }}
                    >
                      {perm.role_name || getRoleName(perm.role_id)}
                    </span>
                  </div>
                  <button
                    className="btn btn-secondary btn-sm"
                    onClick={() => handleRemovePermission(perm.user_id)}
                    style={{ display: 'flex', alignItems: 'center', gap: 4, color: 'var(--color-danger)' }}
                  >
                    <Trash2 size={12} />
                  </button>
                </div>
              ))}
            </div>

            {/* Add new permission */}
            <div
              style={{
                paddingTop: 12,
                borderTop: '1px solid var(--color-border)',
              }}
            >
              <h4 style={{ fontSize: 14, fontWeight: 600, marginBottom: 8 }}>{t('board.grantPermission')}</h4>
              <div style={{ display: 'flex', gap: 8 }}>
                <input
                  className="input"
                  placeholder="User ID"
                  value={userId}
                  onChange={(e) => setUserId(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && handleAddPermission()}
                  style={{ flex: 1 }}
                />
                <select
                  className="input"
                  value={role}
                  onChange={(e) => setRole(e.target.value)}
                  style={{ width: 120 }}
                >
                  <option value={String(ROLE_IDS.viewer)}>{t('workspace.role.viewer')}</option>
                  <option value={String(ROLE_IDS.editor)}>{t('workspace.role.editor')}</option>
                  <option value={String(ROLE_IDS.admin)}>{t('workspace.role.admin')}</option>
                </select>
                <button
                  className="btn btn-primary btn-sm"
                  onClick={handleAddPermission}
                  disabled={adding || !userId.trim()}
                  style={{ display: 'flex', alignItems: 'center', gap: 4 }}
                >
                  <Plus size={14} />
                  {t('board.grantPermission')}
                </button>
              </div>
            </div>
          </>
        )}
      </div>
    </div>
  );
};

export default PermissionsDialog;

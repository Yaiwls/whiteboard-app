import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useWorkspaceStore } from '@/store/workspaceStore';
import { workspacesApi } from '@/api/workspaces';
import type { WorkspaceDTO, CreateWorkspaceRequest } from '@/types';
import { Plus, Briefcase, X } from 'lucide-react';

const DashboardPage: React.FC = () => {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { workspaces, fetchWorkspaces } = useWorkspaceStore();

  const [showCreateModal, setShowCreateModal] = useState(false);
  const [newName, setNewName] = useState('');
  const [newDesc, setNewDesc] = useState('');
  const [creating, setCreating] = useState(false);

  useEffect(() => {
    fetchWorkspaces();
  }, [fetchWorkspaces]);

  const handleCreateWorkspace = async () => {
    if (!newName.trim()) return;
    setCreating(true);
    try {
      const data: CreateWorkspaceRequest = {
        name: newName.trim(),
        description: newDesc.trim() || undefined,
      };
      await workspacesApi.create(data);
      setShowCreateModal(false);
      setNewName('');
      setNewDesc('');
      await fetchWorkspaces();
    } catch {
      // Ignore — user can retry
    } finally {
      setCreating(false);
    }
  };

  return (
    <div>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h1 style={{ fontSize: 24, fontWeight: 700, margin: 0 }}>{t('workspace.title')}</h1>
          <p style={{ color: 'var(--color-text-secondary)', margin: '4px 0 0' }}>{t('app.tagline')}</p>
        </div>
        <button className="btn btn-primary" onClick={() => setShowCreateModal(true)}>
          <Plus size={16} />
          {t('workspace.create')}
        </button>
      </div>

      {workspaces.length === 0 ? (
        <div className="card" style={{ textAlign: 'center', padding: 48 }}>
          <Briefcase size={48} style={{ color: 'var(--color-text-secondary)', marginBottom: 16 }} />
          <p style={{ color: 'var(--color-text-secondary)', marginBottom: 16 }}>{t('workspace.noWorkspaces')}</p>
          <button className="btn btn-primary" onClick={() => setShowCreateModal(true)}>
            <Plus size={16} />
            {t('workspace.create')}
          </button>
        </div>
      ) : (
        <div className="grid grid-3">
          {workspaces.map((ws: WorkspaceDTO) => (
            <div
              key={ws.id}
              className="card card-clickable"
              onClick={() => navigate(`/workspace/${ws.id}`)}
              role="button"
              tabIndex={0}
              onKeyDown={(e) => e.key === 'Enter' && navigate(`/workspace/${ws.id}`)}
            >
              <div style={{ display: 'flex', alignItems: 'flex-start', gap: 12 }}>
                <div
                  style={{
                    width: 40,
                    height: 40,
                    borderRadius: 'var(--radius)',
                    background: 'var(--color-primary-light)',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    flexShrink: 0,
                  }}
                >
                  <Briefcase size={20} style={{ color: 'var(--color-primary)' }} />
                </div>
                <div style={{ flex: 1, minWidth: 0 }}>
                  <h3 style={{ fontSize: 15, fontWeight: 600, margin: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {ws.name}
                  </h3>
                  {ws.description && (
                    <p style={{ fontSize: 13, color: 'var(--color-text-secondary)', marginTop: 4, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {ws.description}
                    </p>
                  )}
                </div>
              </div>
            </div>
          ))}

          {/* Create workspace card */}
          <div
            className="card card-clickable"
            onClick={() => setShowCreateModal(true)}
            role="button"
            tabIndex={0}
            onKeyDown={(e) => e.key === 'Enter' && setShowCreateModal(true)}
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              minHeight: 88,
              border: '2px dashed var(--color-border)',
              background: 'transparent',
            }}
          >
            <div style={{ textAlign: 'center', color: 'var(--color-text-secondary)' }}>
              <Plus size={24} style={{ marginBottom: 4 }} />
              <p style={{ fontSize: 13, margin: 0 }}>{t('workspace.create')}</p>
            </div>
          </div>
        </div>
      )}

      {/* Create Workspace Dialog */}
      {showCreateModal && (
        <div className="modal-overlay" onClick={() => setShowCreateModal(false)}>
          <div className="modal fade-in" onClick={(e) => e.stopPropagation()}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 16 }}>
              <h2 className="modal-title" style={{ margin: 0 }}>{t('workspace.create')}</h2>
              <button
                onClick={() => setShowCreateModal(false)}
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  padding: 4,
                  minWidth: 0,
                  background: 'transparent',
                  border: 'none',
                  color: 'var(--color-text-secondary)',
                  cursor: 'pointer',
                }}
              >
                <X size={18} />
              </button>
            </div>

            <div className="input-group">
              <label className="input-label">{t('workspace.name')}</label>
              <input
                className="input"
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                placeholder={t('workspace.name')}
                onKeyDown={(e) => e.key === 'Enter' && handleCreateWorkspace()}
                autoFocus
              />
            </div>

            <div className="input-group">
              <label className="input-label">{t('workspace.description')}</label>
              <textarea
                className="input"
                value={newDesc}
                onChange={(e) => setNewDesc(e.target.value)}
                placeholder={t('workspace.description')}
                rows={3}
                style={{ resize: 'vertical' }}
              />
            </div>

            <div className="modal-actions">
              <button className="btn btn-secondary" onClick={() => setShowCreateModal(false)}>
                {t('common.cancel')}
              </button>
              <button className="btn btn-primary" onClick={handleCreateWorkspace} disabled={creating || !newName.trim()}>
                <Plus size={16} />
                {creating ? t('common.loading') : t('workspace.create')}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default DashboardPage;

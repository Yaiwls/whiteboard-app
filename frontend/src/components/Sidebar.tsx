import React, { useState, useEffect } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useWorkspaceStore } from '@/store/workspaceStore';
import { foldersApi } from '@/api/folders';
import FolderTree from './FolderTree';
import UserAvatar from './UserAvatar';
import type { FolderDTO } from '@/types';
import {
  Plus,
  LayoutDashboard,
  FolderPlus,
  ChevronDown,
  ChevronRight,
  Settings,
  LogOut,
} from 'lucide-react';
import { useAuth } from '@/auth/AuthContext';

const Sidebar: React.FC = () => {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { id: workspaceId } = useParams<{ id: string }>();
  const { user, logout } = useAuth();
  const { workspaces, currentWorkspace, fetchWorkspaces } = useWorkspaceStore();
  const [folders, setFolders] = useState<FolderDTO[]>([]);
  const [expandedWorkspaces, setExpandedWorkspaces] = useState<Set<string>>(new Set());
  const [showNewFolder, setShowNewFolder] = useState(false);
  const [newFolderName, setNewFolderName] = useState('');
  const [selectedFolderId, setSelectedFolderId] = useState<string | null>(null);

  useEffect(() => {
    fetchWorkspaces();
  }, [fetchWorkspaces]);

  useEffect(() => {
    if (workspaceId) {
      loadFolders(workspaceId);
      setExpandedWorkspaces((prev) => new Set(prev).add(workspaceId));
    }
  }, [workspaceId]);

  const displayName = user ? (user.display_name || user.username) : '';

  const loadFolders = async (wsId: string) => {
    try {
      const response = await foldersApi.list(wsId);
      setFolders(response.data);
    } catch {
      // Ignore
    }
  };

  const toggleWorkspace = (wsId: string) => {
    setExpandedWorkspaces((prev) => {
      const next = new Set(prev);
      if (next.has(wsId)) {
        next.delete(wsId);
      } else {
        next.add(wsId);
        loadFolders(wsId);
      }
      return next;
    });
    navigate(`/workspace/${wsId}`);
  };

  const handleCreateFolder = async (parentId: string | null) => {
    if (!workspaceId) return;
    const name = parentId === null && showNewFolder ? newFolderName : t('folder.name');
    if (!name.trim()) return;
    try {
      await foldersApi.create(workspaceId, { name: name.trim(), parent_id: parentId });
      await loadFolders(workspaceId);
      setShowNewFolder(false);
      setNewFolderName('');
    } catch {
      // Ignore
    }
  };

  const handleDeleteFolder = async (folderId: string) => {
    if (!window.confirm(t('folder.deleteConfirm'))) return;
    try {
      await foldersApi.delete(folderId);
      if (workspaceId) await loadFolders(workspaceId);
      if (selectedFolderId === folderId) setSelectedFolderId(null);
    } catch {
      // Ignore
    }
  };

  const handleRenameFolder = async (folderId: string, name: string) => {
    try {
      await foldersApi.update(folderId, { name });
      if (workspaceId) await loadFolders(workspaceId);
    } catch {
      // Ignore
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
      {/* Brand */}
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: 10,
          padding: '14px 16px',
          cursor: 'pointer',
          borderBottom: '1px solid var(--color-border)',
        }}
        onClick={() => navigate('/')}
      >
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
          <rect x="2" y="2" width="20" height="20" rx="4" fill="#3B82F6" />
          <path d="M8 12H16M12 8V16" stroke="white" strokeWidth="2" strokeLinecap="round" />
        </svg>
        <span style={{ fontSize: 16, fontWeight: 700, color: 'var(--color-text)' }}>
          {t('app.name')}
        </span>
      </div>

      {/* Dashboard nav */}
      <nav style={{ padding: '8px 8px' }}>
        <button
          className="btn btn-secondary"
          style={{
            width: '100%',
            justifyContent: 'flex-start',
            gap: 10,
            background: !workspaceId ? 'var(--color-primary-light)' : undefined,
            color: !workspaceId ? 'var(--color-primary)' : undefined,
            borderColor: !workspaceId ? 'var(--color-primary)' : undefined,
          }}
          onClick={() => navigate('/')}
        >
          <LayoutDashboard size={18} />
          <span>{t('workspace.title')}</span>
        </button>
      </nav>

      {/* Workspace list */}
      <div style={{ flex: 1, overflowY: 'auto', padding: '0 8px' }}>
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            padding: '8px 8px 4px',
          }}
        >
          <span style={{ fontSize: 12, fontWeight: 600, textTransform: 'uppercase', color: 'var(--color-text-secondary)', letterSpacing: '0.05em' }}>
            {t('workspace.title')}
          </span>
        </div>

        {workspaces.length === 0 && (
          <p style={{ fontSize: 13, color: 'var(--color-text-secondary)', padding: '8px 12px' }}>
            {t('workspace.noWorkspaces')}
          </p>
        )}

        {workspaces.map((ws) => (
          <div key={ws.id}>
            <button
              className="btn btn-secondary"
              style={{
                width: '100%',
                justifyContent: 'flex-start',
                gap: 6,
                background: currentWorkspace?.id === ws.id ? 'var(--color-primary-light)' : 'transparent',
                color: currentWorkspace?.id === ws.id ? 'var(--color-primary)' : 'var(--color-text)',
                borderColor: 'transparent',
                boxShadow: 'none',
                padding: '8px 10px',
                fontSize: 14,
              }}
              onClick={() => toggleWorkspace(ws.id)}
            >
              {expandedWorkspaces.has(ws.id) ? (
                <ChevronDown size={14} style={{ flexShrink: 0 }} />
              ) : (
                <ChevronRight size={14} style={{ flexShrink: 0 }} />
              )}
              <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                {ws.name}
              </span>
            </button>

            {expandedWorkspaces.has(ws.id) && (
              <div style={{ paddingLeft: 8 }}>
                <FolderTree
                  folders={folders}
                  workspaceId={ws.id}
                  onCreateFolder={handleCreateFolder}
                  onDeleteFolder={handleDeleteFolder}
                  onRenameFolder={handleRenameFolder}
                  selectedFolderId={selectedFolderId}
                  onSelectFolder={(folderId) => setSelectedFolderId(folderId)}
                />
                <button
                  className="btn btn-sm"
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 6,
                    marginLeft: 16,
                    marginTop: 4,
                    marginBottom: 4,
                    fontSize: 13,
                    color: 'var(--color-text-secondary)',
                    background: 'transparent',
                    border: 'none',
                    boxShadow: 'none',
                    padding: '4px 8px',
                  }}
                  onClick={() => {
                    setShowNewFolder(true);
                    setNewFolderName('');
                  }}
                >
                  <FolderPlus size={14} />
                  <span>{t('folder.create')}</span>
                </button>
                {showNewFolder && (
                  <div style={{ marginLeft: 16, marginBottom: 4 }}>
                    <input
                      className="input"
                      value={newFolderName}
                      onChange={(e) => setNewFolderName(e.target.value)}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') handleCreateFolder(null);
                        if (e.key === 'Escape') setShowNewFolder(false);
                      }}
                      onBlur={() => {
                        if (newFolderName.trim()) {
                          handleCreateFolder(null);
                        } else {
                          setShowNewFolder(false);
                        }
                      }}
                      placeholder={t('folder.name')}
                      autoFocus
                      style={{ height: 28, fontSize: 13 }}
                    />
                  </div>
                )}
              </div>
            )}
          </div>
        ))}
      </div>

      {/* Footer */}
      <div
        style={{
          borderTop: '1px solid var(--color-border)',
          padding: '8px 8px',
        }}
      >
        <button
          className="btn btn-secondary"
          style={{ width: '100%', justifyContent: 'flex-start', gap: 10 }}
          onClick={() => navigate('/settings')}
        >
          <Settings size={16} />
          <span>{t('settings.title')}</span>
        </button>
        {user && (
          <button
            className="btn btn-secondary"
            style={{
              width: '100%',
              justifyContent: 'flex-start',
              gap: 10,
              marginTop: 4,
            }}
            onClick={logout}
          >
            <UserAvatar name={displayName} avatarUrl={user.avatar_url} size={28} userId={user.id} />
            <div style={{ flex: 1, minWidth: 0, textAlign: 'left' }}>
              <div style={{ fontSize: 13, fontWeight: 500, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                {displayName}
              </div>
              <div style={{ fontSize: 11, color: 'var(--color-text-secondary)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                {user.email}
              </div>
            </div>
            <LogOut size={14} style={{ color: 'var(--color-text-secondary)', flexShrink: 0 }} />
          </button>
        )}
      </div>
    </div>
  );
};

export default Sidebar;

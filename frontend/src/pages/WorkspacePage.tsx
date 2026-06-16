import React, { useEffect, useState, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useWorkspaceStore } from '@/store/workspaceStore';
import { boardsApi } from '@/api/boards';
import { foldersApi } from '@/api/folders';
import BoardCard from '@/components/BoardCard';
import FolderTree from '@/components/FolderTree';
import InviteDialog from '@/components/InviteDialog';
import MiroImportDialog from '@/components/MiroImportDialog';
import type { BoardDTO, FolderDTO, CreateBoardRequest, CreateFolderRequest } from '@/types';
import { Plus, FolderPlus, Users, Upload, X } from 'lucide-react';

const WorkspacePage: React.FC = () => {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { id: workspaceId } = useParams<{ id: string }>();
  const { currentWorkspace, fetchWorkspace } = useWorkspaceStore();

  const [boards, setBoards] = useState<BoardDTO[]>([]);
  const [folders, setFolders] = useState<FolderDTO[]>([]);
  const [selectedFolderId, setSelectedFolderId] = useState<string | null>(null);
  const [showCreateBoard, setShowCreateBoard] = useState(false);
  const [showCreateFolder, setShowCreateFolder] = useState(false);
  const [showInvite, setShowInvite] = useState(false);
  const [showMiroImport, setShowMiroImport] = useState(false);
  const [newBoardName, setNewBoardName] = useState('');
  const [newBoardDesc, setNewBoardDesc] = useState('');
  const [newFolderName, setNewFolderName] = useState('');
  const [creating, setCreating] = useState(false);

  const loadData = useCallback(async () => {
    if (!workspaceId) return;
    try {
      await fetchWorkspace(workspaceId);
      const [boardsRes, foldersRes] = await Promise.all([
        boardsApi.list(workspaceId, selectedFolderId),
        foldersApi.list(workspaceId),
      ]);
      setBoards(boardsRes.data);
      setFolders(foldersRes.data);
    } catch {
      // Ignore — user can retry
    }
  }, [workspaceId, selectedFolderId, fetchWorkspace]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const handleCreateBoard = async () => {
    if (!workspaceId || !newBoardName.trim()) return;
    setCreating(true);
    try {
      const data: CreateBoardRequest = {
        title: newBoardName.trim(),
        description: newBoardDesc.trim() || undefined,
        folder_id: selectedFolderId,
      };
      await boardsApi.create(workspaceId, data);
      setShowCreateBoard(false);
      setNewBoardName('');
      setNewBoardDesc('');
      await loadData();
    } catch {
      // Ignore
    } finally {
      setCreating(false);
    }
  };

  const handleCreateFolder = async (parentId: string | null) => {
    if (!workspaceId) return;
    const name = parentId === null ? newFolderName : t('folder.name');
    if (!name.trim()) return;
    setCreating(true);
    try {
      const data: CreateFolderRequest = {
        name: name.trim(),
        parent_id: parentId,
      };
      await foldersApi.create(workspaceId, data);
      if (parentId === null) {
        setShowCreateFolder(false);
        setNewFolderName('');
      }
      await loadData();
    } catch {
      // Ignore
    } finally {
      setCreating(false);
    }
  };

  const handleDeleteFolder = async (folderId: string) => {
    if (!window.confirm(t('folder.deleteConfirm'))) return;
    try {
      await foldersApi.delete(folderId);
      if (selectedFolderId === folderId) setSelectedFolderId(null);
      await loadData();
    } catch {
      // Ignore
    }
  };

  const handleRenameFolder = async (folderId: string, name: string) => {
    try {
      await foldersApi.update(folderId, { name });
      await loadData();
    } catch {
      // Ignore
    }
  };

  const handleSelectFolder = (folderId: string) => {
    setSelectedFolderId((prev) => (prev === folderId ? null : folderId));
  };

  return (
    <div>
      {/* Workspace Header */}
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h1 style={{ fontSize: 24, fontWeight: 700, margin: 0 }}>
            {currentWorkspace?.name || t('common.loading')}
          </h1>
          {currentWorkspace?.description && (
            <p style={{ color: 'var(--color-text-secondary)', margin: '4px 0 0', fontSize: 14 }}>
              {currentWorkspace.description}
            </p>
          )}
        </div>
        <div style={{ display: 'flex', gap: 8 }}>
          <button className="btn btn-secondary" onClick={() => setShowInvite(true)}>
            <Users size={16} />
            {t('workspace.invite')}
          </button>
        </div>
      </div>

      {/* Two-column layout */}
      <div style={{ display: 'flex', gap: 24 }}>
        {/* Left: Folder Tree */}
        <div style={{ width: 240, flexShrink: 0 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 8 }}>
            <h2 style={{ fontSize: 14, fontWeight: 600, margin: 0 }}>{t('folder.create')}</h2>
            <button
              className="btn btn-sm btn-secondary"
              onClick={() => setShowCreateFolder(true)}
              style={{ padding: '4px 8px' }}
            >
              <FolderPlus size={14} />
            </button>
          </div>

          {/* All boards (root) */}
          <div
            onClick={() => setSelectedFolderId(null)}
            style={{
              padding: '6px 8px',
              borderRadius: 'var(--radius)',
              cursor: 'pointer',
              fontSize: 14,
              background: selectedFolderId === null ? 'var(--color-primary-light)' : 'transparent',
              color: selectedFolderId === null ? 'var(--color-primary)' : 'var(--color-text)',
              marginBottom: 4,
            }}
          >
            {t('board.title')}
          </div>

          <FolderTree
            folders={folders}
            workspaceId={workspaceId!}
            onCreateFolder={handleCreateFolder}
            onDeleteFolder={handleDeleteFolder}
            onRenameFolder={handleRenameFolder}
            selectedFolderId={selectedFolderId}
            onSelectFolder={handleSelectFolder}
          />
        </div>

        {/* Right: Board Cards Grid */}
        <div style={{ flex: 1 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 16 }}>
            <h2 style={{ fontSize: 18, fontWeight: 600, margin: 0 }}>{t('board.title')}</h2>
            <div style={{ display: 'flex', gap: 8 }}>
              <button className="btn btn-secondary btn-sm" onClick={() => setShowMiroImport(true)}>
                <Upload size={16} />
                {t('miro.title')}
              </button>
              <button className="btn btn-primary btn-sm" onClick={() => setShowCreateBoard(true)}>
                <Plus size={16} />
                {t('board.create')}
              </button>
            </div>
          </div>

          {boards.length === 0 ? (
            <div className="card" style={{ textAlign: 'center', padding: 40 }}>
              <p style={{ color: 'var(--color-text-secondary)', marginBottom: 16 }}>{t('board.noBoards')}</p>
              <button className="btn btn-primary btn-sm" onClick={() => setShowCreateBoard(true)}>
                <Plus size={16} />
                {t('board.create')}
              </button>
            </div>
          ) : (
            <div className="grid grid-3">
              {boards.map((board) => (
                <BoardCard
                  key={board.id}
                  board={board}
                  onClick={() => navigate(`/board/${board.id}`)}
                />
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Create Board Dialog */}
      {showCreateBoard && (
        <div className="modal-overlay" onClick={() => setShowCreateBoard(false)}>
          <div className="modal fade-in" onClick={(e) => e.stopPropagation()}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 16 }}>
              <h2 className="modal-title" style={{ margin: 0 }}>{t('board.create')}</h2>
              <button
                onClick={() => setShowCreateBoard(false)}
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
              <label className="input-label">{t('board.name')}</label>
              <input
                className="input"
                value={newBoardName}
                onChange={(e) => setNewBoardName(e.target.value)}
                placeholder={t('board.name')}
                onKeyDown={(e) => e.key === 'Enter' && handleCreateBoard()}
                autoFocus
              />
            </div>

            <div className="input-group">
              <label className="input-label">{t('workspace.description')}</label>
              <textarea
                className="input"
                value={newBoardDesc}
                onChange={(e) => setNewBoardDesc(e.target.value)}
                placeholder={t('workspace.description')}
                rows={2}
                style={{ resize: 'vertical' }}
              />
            </div>

            <div className="modal-actions">
              <button className="btn btn-secondary" onClick={() => setShowCreateBoard(false)}>
                {t('common.cancel')}
              </button>
              <button className="btn btn-primary" onClick={handleCreateBoard} disabled={creating || !newBoardName.trim()}>
                <Plus size={16} />
                {creating ? t('common.loading') : t('board.create')}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Create Folder Dialog */}
      {showCreateFolder && (
        <div className="modal-overlay" onClick={() => setShowCreateFolder(false)}>
          <div className="modal fade-in" onClick={(e) => e.stopPropagation()}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 16 }}>
              <h2 className="modal-title" style={{ margin: 0 }}>{t('folder.create')}</h2>
              <button
                onClick={() => setShowCreateFolder(false)}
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
              <label className="input-label">{t('folder.name')}</label>
              <input
                className="input"
                value={newFolderName}
                onChange={(e) => setNewFolderName(e.target.value)}
                placeholder={t('folder.name')}
                onKeyDown={(e) => e.key === 'Enter' && handleCreateFolder(null)}
                autoFocus
              />
            </div>

            <div className="modal-actions">
              <button className="btn btn-secondary" onClick={() => setShowCreateFolder(false)}>
                {t('common.cancel')}
              </button>
              <button className="btn btn-primary" onClick={() => handleCreateFolder(null)} disabled={creating || !newFolderName.trim()}>
                <FolderPlus size={16} />
                {creating ? t('common.loading') : t('folder.create')}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Invite Dialog */}
      {showInvite && workspaceId && (
        <InviteDialog
          workspaceId={workspaceId}
          onClose={() => setShowInvite(false)}
        />
      )}

      {/* Miro Import Dialog */}
      {showMiroImport && workspaceId && (
        <MiroImportDialog
          workspaceId={workspaceId}
          onClose={() => setShowMiroImport(false)}
          onImported={() => loadData()}
        />
      )}
    </div>
  );
};

export default WorkspacePage;

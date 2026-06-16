import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  ChevronRight,
  ChevronDown,
  Folder,
  FolderOpen,
  FolderPlus,
  Trash2,
  Pencil,
  Check,
  X,
} from 'lucide-react';
import type { FolderDTO } from '@/types';

interface FolderTreeProps {
  folders: FolderDTO[];
  workspaceId: string;
  onCreateFolder: (parentId: string | null) => void;
  onDeleteFolder: (folderId: string) => void;
  onRenameFolder: (folderId: string, name: string) => void;
  selectedFolderId: string | null;
  onSelectFolder?: (folderId: string) => void;
}

const FolderTreeItem: React.FC<{
  folder: FolderDTO;
  workspaceId: string;
  depth: number;
  selectedFolderId: string | null;
  onCreateFolder: (parentId: string | null) => void;
  onDeleteFolder: (folderId: string) => void;
  onRenameFolder: (folderId: string, name: string) => void;
  onSelectFolder?: (folderId: string) => void;
}> = ({ folder, workspaceId, depth, selectedFolderId, onCreateFolder, onDeleteFolder, onRenameFolder, onSelectFolder }) => {
  const { t } = useTranslation();
  const [expanded, setExpanded] = useState(false);
  const [isRenaming, setIsRenaming] = useState(false);
  const [renameValue, setRenameValue] = useState(folder.name);
  const [showActions, setShowActions] = useState(false);
  const hasChildren = folder.children && folder.children.length > 0;
  const isSelected = selectedFolderId === folder.id;

  const handleRenameSubmit = () => {
    const trimmed = renameValue.trim();
    if (trimmed && trimmed !== folder.name) {
      onRenameFolder(folder.id, trimmed);
    }
    setIsRenaming(false);
  };

  const handleRenameKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') handleRenameSubmit();
    if (e.key === 'Escape') {
      setRenameValue(folder.name);
      setIsRenaming(false);
    }
  };

  return (
    <div>
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: 4,
          paddingLeft: depth * 16 + 8,
          paddingRight: 8,
          height: 32,
          cursor: 'pointer',
          borderRadius: 'var(--radius)',
          fontSize: 14,
          background: isSelected ? 'var(--color-primary-light)' : 'transparent',
          color: isSelected ? 'var(--color-primary)' : 'var(--color-text)',
          transition: 'background var(--transition)',
        }}
        onClick={() => {
          setExpanded(!expanded);
          onSelectFolder?.(folder.id);
        }}
        onMouseEnter={(e) => {
          if (!isSelected) {
            (e.currentTarget as HTMLElement).style.background = 'var(--color-bg)';
          }
          setShowActions(true);
        }}
        onMouseLeave={(e) => {
          if (!isSelected) {
            (e.currentTarget as HTMLElement).style.background = 'transparent';
          }
          setShowActions(false);
        }}
      >
        <span
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            width: 20,
            height: 20,
            flexShrink: 0,
          }}
          onClick={(e) => {
            e.stopPropagation();
            setExpanded(!expanded);
          }}
        >
          {hasChildren ? (
            expanded ? (
              <ChevronDown size={14} style={{ color: 'var(--color-text-secondary)' }} />
            ) : (
              <ChevronRight size={14} style={{ color: 'var(--color-text-secondary)' }} />
            )
          ) : (
            <span style={{ width: 14 }} />
          )}
        </span>

        {expanded ? (
          <FolderOpen size={14} style={{ color: 'var(--color-text-secondary)', flexShrink: 0 }} />
        ) : (
          <Folder size={14} style={{ color: 'var(--color-text-secondary)', flexShrink: 0 }} />
        )}

        {isRenaming ? (
          <div style={{ display: 'flex', alignItems: 'center', gap: 2, flex: 1 }}>
            <input
              className="input"
              value={renameValue}
              onChange={(e) => setRenameValue(e.target.value)}
              onKeyDown={handleRenameKeyDown}
              onBlur={handleRenameSubmit}
              autoFocus
              style={{ height: 24, padding: '0 6px', fontSize: 13 }}
              onClick={(e) => e.stopPropagation()}
            />
            <button
              className="btn btn-sm"
              onClick={(e) => { e.stopPropagation(); handleRenameSubmit(); }}
              style={{ padding: '2px 4px', minWidth: 0 }}
            >
              <Check size={12} />
            </button>
            <button
              className="btn btn-sm"
              onClick={(e) => { e.stopPropagation(); setIsRenaming(false); setRenameValue(folder.name); }}
              style={{ padding: '2px 4px', minWidth: 0 }}
            >
              <X size={12} />
            </button>
          </div>
        ) : (
          <span
            style={{
              flex: 1,
              overflow: 'hidden',
              textOverflow: 'ellipsis',
              whiteSpace: 'nowrap',
            }}
          >
            {folder.name}
          </span>
        )}

        {showActions && !isRenaming && (
          <div style={{ display: 'flex', gap: 2, flexShrink: 0 }}>
            <button
              className="btn btn-sm"
              title={t('folder.create')}
              onClick={(e) => { e.stopPropagation(); onCreateFolder(folder.id); }}
              style={{ padding: '2px 4px', minWidth: 0, color: 'var(--color-text-secondary)' }}
            >
              <FolderPlus size={12} />
            </button>
            <button
              className="btn btn-sm"
              title={t('folder.rename')}
              onClick={(e) => { e.stopPropagation(); setIsRenaming(true); setRenameValue(folder.name); }}
              style={{ padding: '2px 4px', minWidth: 0, color: 'var(--color-text-secondary)' }}
            >
              <Pencil size={12} />
            </button>
            <button
              className="btn btn-sm"
              title={t('folder.delete')}
              onClick={(e) => { e.stopPropagation(); onDeleteFolder(folder.id); }}
              style={{ padding: '2px 4px', minWidth: 0, color: 'var(--color-danger)' }}
            >
              <Trash2 size={12} />
            </button>
          </div>
        )}
      </div>

      {expanded && hasChildren && (
        <div>
          {folder.children!.map((child) => (
            <FolderTreeItem
              key={child.id}
              folder={child}
              workspaceId={workspaceId}
              depth={depth + 1}
              selectedFolderId={selectedFolderId}
              onCreateFolder={onCreateFolder}
              onDeleteFolder={onDeleteFolder}
              onRenameFolder={onRenameFolder}
              onSelectFolder={onSelectFolder}
            />
          ))}
        </div>
      )}
    </div>
  );
};

const FolderTree: React.FC<FolderTreeProps> = ({
  folders,
  workspaceId,
  onCreateFolder,
  onDeleteFolder,
  onRenameFolder,
  selectedFolderId,
  onSelectFolder,
}) => {
  const { t } = useTranslation();

  if (folders.length === 0) {
    return (
      <p style={{ fontSize: 13, color: 'var(--color-text-secondary)', padding: '8px 12px' }}>
        {t('board.noBoards')}
      </p>
    );
  }

  return (
    <div>
      {folders.map((folder) => (
        <FolderTreeItem
          key={folder.id}
          folder={folder}
          workspaceId={workspaceId}
          depth={0}
          selectedFolderId={selectedFolderId}
          onCreateFolder={onCreateFolder}
          onDeleteFolder={onDeleteFolder}
          onRenameFolder={onRenameFolder}
          onSelectFolder={onSelectFolder}
        />
      ))}
    </div>
  );
};

export default FolderTree;

import React from 'react';
import { useTranslation } from 'react-i18next';
import { Layout } from 'lucide-react';
import type { BoardDTO } from '@/types';

interface BoardCardProps {
  board: BoardDTO;
  onClick: () => void;
}

const BoardCard: React.FC<BoardCardProps> = ({ board, onClick }) => {
  const { t } = useTranslation();

  const formatTimeAgo = (dateStr: string): string => {
    const date = new Date(dateStr);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMins = Math.floor(diffMs / 60000);
    const diffHours = Math.floor(diffMs / 3600000);
    const diffDays = Math.floor(diffMs / 86400000);

    if (diffMins < 1) return t('board.saved');
    if (diffMins < 60) return `${diffMins}m ago`;
    if (diffHours < 24) return `${diffHours}h ago`;
    if (diffDays < 7) return `${diffDays}d ago`;
    return date.toLocaleDateString();
  };

  return (
    <div
      className="card card-clickable"
      onClick={onClick}
      role="button"
      tabIndex={0}
      onKeyDown={(e) => e.key === 'Enter' && onClick()}
      style={{
        display: 'flex',
        flexDirection: 'column',
        gap: 12,
        minHeight: 120,
      }}
    >
      <div style={{ display: 'flex', alignItems: 'flex-start', gap: 12 }}>
        <Layout
          size={20}
          style={{ color: 'var(--color-text-secondary)', flexShrink: 0, marginTop: 2 }}
        />
        <div style={{ flex: 1, minWidth: 0 }}>
          <h3
            style={{
              fontSize: 15,
              fontWeight: 600,
              color: 'var(--color-text)',
              overflow: 'hidden',
              textOverflow: 'ellipsis',
              whiteSpace: 'nowrap',
            }}
          >
            {board.title}
          </h3>
          {board.description && (
            <p
              style={{
                fontSize: 13,
                color: 'var(--color-text-secondary)',
                marginTop: 4,
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap',
              }}
            >
              {board.description}
            </p>
          )}
          <p
            style={{
              fontSize: 12,
              color: 'var(--color-text-secondary)',
              marginTop: 6,
            }}
          >
            {t('board.lastModified')}: {formatTimeAgo(board.updated_at)}
          </p>
        </div>
      </div>

      {board.is_public && (
        <div style={{ marginTop: 'auto', paddingTop: 8 }}>
          <span
            style={{
              fontSize: 11,
              padding: '2px 8px',
              borderRadius: 4,
              background: 'var(--color-primary-light)',
              color: 'var(--color-primary)',
              fontWeight: 500,
            }}
          >
            {t('board.isPublic')}
          </span>
        </div>
      )}
    </div>
  );
};

export default BoardCard;

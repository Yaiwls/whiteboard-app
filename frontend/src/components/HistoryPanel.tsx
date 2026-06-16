import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { historyApi } from '@/api/history';
import type { BoardHistoryDTO } from '@/types';
import { Clock, RotateCcw, User } from 'lucide-react';

interface HistoryPanelProps {
  boardId: string;
  onRestore?: (revision: number) => void;
}

const HistoryPanel: React.FC<HistoryPanelProps> = ({ boardId, onRestore }) => {
  const { t } = useTranslation();
  const [entries, setEntries] = useState<BoardHistoryDTO[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [restoring, setRestoring] = useState<number | null>(null);

  useEffect(() => {
    const fetchHistory = async () => {
      setLoading(true);
      setError('');
      try {
        const response = await historyApi.getHistory(boardId, 50, 0);
        setEntries(response.data);
      } catch (err: any) {
        setError(err.response?.data?.message || t('common.error'));
      } finally {
        setLoading(false);
      }
    };
    fetchHistory();
  }, [boardId, t]);

  const handleRestore = async (revision: number) => {
    if (!window.confirm(t('history.restoreConfirm'))) return;
    setRestoring(revision);
    try {
      await historyApi.restoreRevision(boardId, revision);
      onRestore?.(revision);
      // Refresh history after restore
      const response = await historyApi.getHistory(boardId, 50, 0);
      setEntries(response.data);
    } catch (err: any) {
      setError(err.response?.data?.message || t('common.error'));
    } finally {
      setRestoring(null);
    }
  };

  const formatDateTime = (dateStr: string): string => {
    const date = new Date(dateStr);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMins = Math.floor(diffMs / 60000);
    const diffHours = Math.floor(diffMs / 3600000);
    const diffDays = Math.floor(diffMs / 86400000);

    if (diffMins < 1) return t('board.saved');
    if (diffMins < 60) return `${diffMins}m ago`;
    if (diffHours < 24) return `${diffHours}h ago`;
    if (diffDays < 7) return date.toLocaleDateString(undefined, { weekday: 'short', hour: '2-digit', minute: '2-digit' });
    return date.toLocaleDateString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });
  };

  const groupByDate = (items: BoardHistoryDTO[]): Map<string, BoardHistoryDTO[]> => {
    const groups = new Map<string, BoardHistoryDTO[]>();
    for (const item of items) {
      const dateKey = new Date(item.created_at).toLocaleDateString(undefined, {
        year: 'numeric',
        month: 'long',
        day: 'numeric',
      });
      if (!groups.has(dateKey)) {
        groups.set(dateKey, []);
      }
      groups.get(dateKey)!.push(item);
    }
    return groups;
  };

  return (
    <div className="history-panel">
      <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 16 }}>
        <Clock size={18} style={{ color: 'var(--color-text-secondary)' }} />
        <h3 style={{ fontSize: 15, fontWeight: 600, margin: 0 }}>{t('history.title')}</h3>
      </div>

      {error && (
        <div style={{ color: 'var(--color-danger)', fontSize: 13, marginBottom: 12 }}>
          {error}
        </div>
      )}

      {loading ? (
        <div style={{ display: 'flex', justifyContent: 'center', padding: 24 }}>
          <div className="spinner" />
        </div>
      ) : entries.length === 0 ? (
        <p style={{ fontSize: 13, color: 'var(--color-text-secondary)', textAlign: 'center', padding: 24 }}>
          {t('history.noHistory')}
        </p>
      ) : (
        <div>
          {Array.from(groupByDate(entries)).map(([dateKey, items]) => (
            <div key={dateKey}>
              <div
                style={{
                  fontSize: 11,
                  fontWeight: 600,
                  textTransform: 'uppercase',
                  color: 'var(--color-text-secondary)',
                  padding: '8px 10px 4px',
                  letterSpacing: '0.05em',
                }}
              >
                {dateKey}
              </div>
              {items.map((entry, idx) => (
                <div
                  key={entry.id}
                  className="history-item"
                  style={{ display: 'flex', alignItems: 'center', gap: 8, position: 'relative' }}
                >
                  {/* Timeline dot */}
                  <div
                    style={{
                      width: 8,
                      height: 8,
                      borderRadius: '50%',
                      background: idx === 0 ? 'var(--color-primary)' : 'var(--color-border)',
                      flexShrink: 0,
                    }}
                  />

                  <div style={{ flex: 1, minWidth: 0 }}>
                    <div className="history-item-user" style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                      <User size={12} style={{ color: 'var(--color-text-secondary)' }} />
                      <span>{entry.user_name || entry.user_id}</span>
                    </div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <span
                        style={{
                          fontSize: 13,
                          color: 'var(--color-text)',
                          fontWeight: 500,
                        }}
                      >
                        {entry.action}
                      </span>
                      <span className="history-item-date">
                        {formatDateTime(entry.created_at)}
                      </span>
                    </div>
                  </div>

                  <button
                    className="btn btn-sm btn-secondary"
                    title={t('history.restore')}
                    disabled={restoring !== null}
                    onClick={() => handleRestore(idx)}
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      gap: 4,
                      flexShrink: 0,
                      padding: '4px 8px',
                    }}
                  >
                    <RotateCcw size={12} />
                    {restoring === idx ? t('common.loading') : t('history.restore')}
                  </button>
                </div>
              ))}
            </div>
          ))}
        </div>
      )}
    </div>
  );
};

export default HistoryPanel;

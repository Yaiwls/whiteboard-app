import React, { useEffect, useState, useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { useAuth } from '@/auth/AuthContext';
import { commentsApi } from '@/api/comments';
import { Comment } from '@/types';
import {
  MessageSquare,
  Reply,
  Check,
  Trash2,
  X,
} from 'lucide-react';

interface CommentsPanelProps {
  boardId: string;
  onClose: () => void;
}

const CommentsPanel: React.FC<CommentsPanelProps> = ({ boardId, onClose }) => {
  const { t } = useTranslation();
  const { user } = useAuth();
  const [comments, setComments] = useState<Comment[]>([]);
  const [loading, setLoading] = useState(true);
  const [newContent, setNewContent] = useState('');
  const [replyTo, setReplyTo] = useState<string | null>(null);
  const [replyContent, setReplyContent] = useState('');

  const fetchComments = useCallback(async () => {
    try {
      const res = await commentsApi.listComments(boardId);
      setComments(res.data || []);
    } catch {
      // Failed to load comments
    } finally {
      setLoading(false);
    }
  }, [boardId]);

  useEffect(() => {
    fetchComments();
  }, [fetchComments]);

  const handleAddComment = async () => {
    if (!newContent.trim()) return;
    try {
      await commentsApi.createComment(boardId, {
        shape_id: '__general__',
        content: newContent.trim(),
      });
      setNewContent('');
      fetchComments();
    } catch {
      // Failed to create comment
    }
  };

  const handleReply = async (parentId: string) => {
    if (!replyContent.trim()) return;
    try {
      await commentsApi.createComment(boardId, {
        shape_id: '__general__',
        parent_id: parentId,
        content: replyContent.trim(),
      });
      setReplyTo(null);
      setReplyContent('');
      fetchComments();
    } catch {
      // Failed to reply
    }
  };

  const handleToggleResolve = async (comment: Comment) => {
    try {
      await commentsApi.updateComment(boardId, comment.id, {
        resolved: !comment.resolved,
      });
      fetchComments();
    } catch {
      // Failed to update
    }
  };

  const handleDelete = async (comment: Comment) => {
    try {
      await commentsApi.deleteComment(boardId, comment.id);
      fetchComments();
    } catch {
      // Failed to delete
    }
  };

  // Build nested structure: top-level comments with their replies
  const topLevel = comments.filter((c) => !c.parent_id);
  const getReplies = (parentId: string) => comments.filter((c) => c.parent_id === parentId);

  const formatTime = (dateStr: string) => {
    try {
      const d = new Date(dateStr);
      return d.toLocaleString();
    } catch {
      return dateStr;
    }
  };

  const renderComment = (comment: Comment, isReply: boolean = false) => {
    const replies = getReplies(comment.id);
    const isOwn = user?.id === comment.user_id;

    return (
      <div
        key={comment.id}
        style={{
          padding: '10px 12px',
          borderBottom: '1px solid var(--color-border)',
          marginLeft: isReply ? 24 : 0,
          opacity: comment.resolved ? 0.6 : 1,
        }}
      >
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 8 }}>
          <div style={{ flex: 1, minWidth: 0 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 4 }}>
              <div
                style={{
                  width: 24,
                  height: 24,
                  borderRadius: '50%',
                  background: 'var(--color-primary)',
                  color: '#fff',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  fontSize: 11,
                  fontWeight: 600,
                  flexShrink: 0,
                }}
              >
                {comment.user_name?.charAt(0)?.toUpperCase() || '?'}
              </div>
              <span style={{ fontSize: 13, fontWeight: 600 }}>{comment.user_name}</span>
              <span style={{ fontSize: 11, color: 'var(--color-text-secondary)' }}>{formatTime(comment.created_at)}</span>
              {comment.resolved && (
                <span style={{ fontSize: 11, color: 'var(--color-success, #10B981)', fontWeight: 600 }}>
                  {t('comments.resolved')}
                </span>
              )}
            </div>
            <p style={{ margin: 0, fontSize: 13, lineHeight: 1.5, wordBreak: 'break-word' }}>{comment.content}</p>
          </div>

          <div style={{ display: 'flex', gap: 4, flexShrink: 0 }}>
            {!isReply && (
              <button
                className="btn btn-secondary btn-sm"
                onClick={() => setReplyTo(replyTo === comment.id ? null : comment.id)}
                title={t('comments.reply')}
                style={{ padding: 4 }}
              >
                <Reply size={14} />
              </button>
            )}
            {isOwn && (
              <>
                <button
                  className="btn btn-secondary btn-sm"
                  onClick={() => handleToggleResolve(comment)}
                  title={comment.resolved ? t('comments.unresolve') : t('comments.resolve')}
                  style={{ padding: 4 }}
                >
                  <Check size={14} />
                </button>
                <button
                  className="btn btn-secondary btn-sm"
                  onClick={() => handleDelete(comment)}
                  title={t('comments.delete')}
                  style={{ padding: 4, color: 'var(--color-danger)' }}
                >
                  <Trash2 size={14} />
                </button>
              </>
            )}
          </div>
        </div>

        {/* Reply form */}
        {replyTo === comment.id && (
          <div style={{ marginTop: 8, display: 'flex', gap: 6 }}>
            <input
              className="input"
              type="text"
              placeholder={t('comments.placeholder')}
              value={replyContent}
              onChange={(e) => setReplyContent(e.target.value)}
              onKeyDown={(e) => { if (e.key === 'Enter') handleReply(comment.id); }}
              style={{ flex: 1, height: 32, fontSize: 13 }}
              autoFocus
            />
            <button
              className="btn btn-primary btn-sm"
              onClick={() => handleReply(comment.id)}
              disabled={!replyContent.trim()}
              style={{ height: 32 }}
            >
              <Reply size={14} />
            </button>
          </div>
        )}

        {/* Nested replies */}
        {replies.length > 0 && (
          <div style={{ marginTop: 4 }}>
            {replies.map((r) => renderComment(r, true))}
          </div>
        )}
      </div>
    );
  };

  return (
    <div
      style={{
        width: 340,
        height: '100%',
        background: 'var(--color-surface)',
        borderLeft: '1px solid var(--color-border)',
        display: 'flex',
        flexDirection: 'column',
      }}
    >
      {/* Header */}
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          padding: '12px 16px',
          borderBottom: '1px solid var(--color-border)',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <MessageSquare size={18} />
          <span style={{ fontWeight: 600, fontSize: 15 }}>{t('comments.title')}</span>
        </div>
        <button className="btn btn-secondary btn-sm" onClick={onClose} style={{ padding: 4 }}>
          <X size={16} />
        </button>
      </div>

      {/* Comments list */}
      <div style={{ flex: 1, overflowY: 'auto' }}>
        {loading ? (
          <div style={{ padding: 24, textAlign: 'center', color: 'var(--color-text-secondary)', fontSize: 13 }}>
            {t('common.loading')}
          </div>
        ) : topLevel.length === 0 ? (
          <div style={{ padding: 24, textAlign: 'center', color: 'var(--color-text-secondary)', fontSize: 13 }}>
            {t('comments.no_comments')}
          </div>
        ) : (
          topLevel.map((c) => renderComment(c))
        )}
      </div>

      {/* Add comment form */}
      <div style={{ padding: 12, borderTop: '1px solid var(--color-border)' }}>
        <div style={{ display: 'flex', gap: 6 }}>
          <input
            className="input"
            type="text"
            placeholder={t('comments.placeholder')}
            value={newContent}
            onChange={(e) => setNewContent(e.target.value)}
            onKeyDown={(e) => { if (e.key === 'Enter') handleAddComment(); }}
            style={{ flex: 1, height: 36, fontSize: 13 }}
          />
          <button
            className="btn btn-primary btn-sm"
            onClick={handleAddComment}
            disabled={!newContent.trim()}
            style={{ height: 36 }}
          >
            {t('comments.add')}
          </button>
        </div>
      </div>
    </div>
  );
};

export default CommentsPanel;

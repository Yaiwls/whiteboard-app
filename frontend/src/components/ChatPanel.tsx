import React, { useEffect, useState, useCallback, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { chatApi } from '@/api/chat';
import { ChatMessage } from '@/types';
import {
  Send,
  X,
} from 'lucide-react';

interface ChatPanelProps {
  boardId: string;
  onClose: () => void;
}

const ChatPanel: React.FC<ChatPanelProps> = ({ boardId, onClose }) => {
  const { t } = useTranslation();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [loading, setLoading] = useState(true);
  const [input, setInput] = useState('');
  const messagesEndRef = useRef<HTMLDivElement>(null);

  const fetchMessages = useCallback(async () => {
    try {
      const res = await chatApi.listMessages(boardId);
      setMessages(res.data || []);
    } catch {
      // Failed to load messages
    } finally {
      setLoading(false);
    }
  }, [boardId]);

  useEffect(() => {
    fetchMessages();
  }, [fetchMessages]);

  // Auto-scroll to bottom when messages change
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  const handleSend = async () => {
    if (!input.trim()) return;
    const content = input.trim();
    setInput('');
    try {
      await chatApi.sendMessage(boardId, content);
      fetchMessages();
    } catch {
      // Failed to send
    }
  };

  const formatTime = (dateStr: string) => {
    try {
      const d = new Date(dateStr);
      return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    } catch {
      return dateStr;
    }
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
        <span style={{ fontWeight: 600, fontSize: 15 }}>{t('chat.title')}</span>
        <button className="btn btn-secondary btn-sm" onClick={onClose} style={{ padding: 4 }}>
          <X size={16} />
        </button>
      </div>

      {/* Messages */}
      <div style={{ flex: 1, overflowY: 'auto', padding: '8px 0' }}>
        {loading ? (
          <div style={{ padding: 24, textAlign: 'center', color: 'var(--color-text-secondary)', fontSize: 13 }}>
            {t('common.loading')}
          </div>
        ) : messages.length === 0 ? (
          <div style={{ padding: 24, textAlign: 'center', color: 'var(--color-text-secondary)', fontSize: 13 }}>
            {t('chat.no_messages')}
          </div>
        ) : (
          messages.map((msg) => (
            <div
              key={msg.id}
              style={{
                padding: '6px 16px',
                display: 'flex',
                gap: 8,
                alignItems: 'flex-start',
              }}
            >
              <div
                style={{
                  width: 28,
                  height: 28,
                  borderRadius: '50%',
                  background: 'var(--color-primary)',
                  color: '#fff',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  fontSize: 12,
                  fontWeight: 600,
                  flexShrink: 0,
                }}
              >
                {msg.user_name?.charAt(0)?.toUpperCase() || '?'}
              </div>
              <div style={{ flex: 1, minWidth: 0 }}>
                <div style={{ display: 'flex', alignItems: 'baseline', gap: 6 }}>
                  <span style={{ fontSize: 13, fontWeight: 600 }}>{msg.user_name}</span>
                  <span style={{ fontSize: 11, color: 'var(--color-text-secondary)' }}>{formatTime(msg.created_at)}</span>
                </div>
                <p style={{ margin: '2px 0 0', fontSize: 13, lineHeight: 1.4, wordBreak: 'break-word' }}>
                  {msg.content}
                </p>
              </div>
            </div>
          ))
        )}
        <div ref={messagesEndRef} />
      </div>

      {/* Input */}
      <div style={{ padding: 12, borderTop: '1px solid var(--color-border)' }}>
        <div style={{ display: 'flex', gap: 6 }}>
          <input
            className="input"
            type="text"
            placeholder={t('chat.placeholder')}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => { if (e.key === 'Enter') handleSend(); }}
            style={{ flex: 1, height: 36, fontSize: 13 }}
            autoFocus
          />
          <button
            className="btn btn-primary btn-sm"
            onClick={handleSend}
            disabled={!input.trim()}
            style={{ height: 36, padding: '0 12px' }}
          >
            <Send size={14} />
          </button>
        </div>
      </div>
    </div>
  );
};

export default ChatPanel;

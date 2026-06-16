import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { workspacesApi } from '@/api/workspaces';
import type { InvitationDTO } from '@/types';
import { ROLE_IDS } from '@/utils/constants';
import { X, Send, Mail, Check } from 'lucide-react';

interface InviteDialogProps {
  workspaceId: string;
  onClose: () => void;
}

const InviteDialog: React.FC<InviteDialogProps> = ({ workspaceId, onClose }) => {
  const { t } = useTranslation();
  const [email, setEmail] = useState('');
  const [role, setRole] = useState<string>(String(ROLE_IDS.editor));
  const [sending, setSending] = useState(false);
  const [error, setError] = useState('');
  const [invitations, setInvitations] = useState<InvitationDTO[]>([]);

  const handleInvite = async () => {
    if (!email.trim()) return;
    setError('');
    setSending(true);
    try {
      const response = await workspacesApi.invite(workspaceId, {
        email: email.trim(),
        role_id: role,
      });
      setInvitations((prev) => [...prev, response.data]);
      setEmail('');
    } catch (err: any) {
      const message = err.response?.data?.message || err.message || t('common.error');
      setError(message);
    } finally {
      setSending(false);
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && email.trim() && !sending) {
      handleInvite();
    }
  };

  const getRoleName = (roleId: string): string => {
    switch (roleId) {
      case String(ROLE_IDS.admin):
        return t('workspace.role.admin');
      case String(ROLE_IDS.editor):
        return t('workspace.role.editor');
      case String(ROLE_IDS.viewer):
        return t('workspace.role.viewer');
      default:
        return roleId;
    }
  };

  const isExpired = (expiresAt: string): boolean => {
    return new Date(expiresAt).getTime() < Date.now();
  };

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal fade-in" onClick={(e) => e.stopPropagation()}>
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 16 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <Send size={20} style={{ color: 'var(--color-primary)' }} />
            <h2 className="modal-title" style={{ margin: 0 }}>{t('workspace.invite')}</h2>
          </div>
          <button
            className="btn btn-sm"
            onClick={onClose}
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

        {error && (
          <div style={{ color: 'var(--color-danger)', fontSize: 14, marginBottom: 12 }}>
            {error}
          </div>
        )}

        <div className="input-group">
          <label className="input-label">{t('workspace.inviteEmail')}</label>
          <input
            className="input"
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="user@example.com"
          />
        </div>

        <div className="input-group">
          <label className="input-label">{t('workspace.inviteRole')}</label>
          <select
            className="input"
            value={role}
            onChange={(e) => setRole(e.target.value)}
          >
            <option value={String(ROLE_IDS.viewer)}>{t('workspace.role.viewer')}</option>
            <option value={String(ROLE_IDS.editor)}>{t('workspace.role.editor')}</option>
            <option value={String(ROLE_IDS.admin)}>{t('workspace.role.admin')}</option>
          </select>
        </div>

        <button
          className="btn btn-primary"
          onClick={handleInvite}
          disabled={sending || !email.trim()}
          style={{ width: '100%', justifyContent: 'center' }}
        >
          <Send size={16} />
          {sending ? t('common.loading') : t('workspace.invite')}
        </button>

        {invitations.length > 0 && (
          <div style={{ marginTop: 20, borderTop: '1px solid var(--color-border)', paddingTop: 16 }}>
            <h4 style={{ fontSize: 14, fontWeight: 600, marginBottom: 8 }}>{t('workspace.members')}</h4>
            {invitations.map((inv) => (
              <div
                key={inv.id}
                className="card"
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  gap: 8,
                  padding: '8px 12px',
                  marginBottom: 4,
                }}
              >
                <Mail size={14} style={{ color: 'var(--color-text-secondary)', flexShrink: 0 }} />
                <span style={{ flex: 1, fontSize: 14, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  {inv.email}
                </span>
                <span
                  style={{
                    fontSize: 12,
                    padding: '2px 8px',
                    borderRadius: 4,
                    background: 'var(--color-primary-light)',
                    color: 'var(--color-primary)',
                    fontWeight: 500,
                    flexShrink: 0,
                  }}
                >
                  {getRoleName(inv.role_id)}
                </span>
                {inv.accepted_at ? (
                  <span style={{ fontSize: 14, color: 'var(--color-success)', flexShrink: 0 }} title={t('invite.accept')}>
                    <Check size={16} />
                  </span>
                ) : isExpired(inv.expires_at) ? (
                  <span style={{ fontSize: 11, color: 'var(--color-danger)', flexShrink: 0 }}>
                    {t('invite.expired')}
                  </span>
                ) : null}
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
};

export default InviteDialog;

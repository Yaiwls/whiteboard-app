import React, { useState, useEffect, useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { adminApi } from '@/api/admin';
import type { AdminUserDTO, AdminStatsDTO, SMTPSettings } from '@/types';
import {
  LayoutDashboard,
  Users,
  Mail,
  ShieldCheck,
  ToggleLeft,
  ToggleRight,
  KeyRound,
  Trash2,
  Send,
  RefreshCw,
  Save,
  CheckCircle,
  XCircle,
} from 'lucide-react';

type Tab = 'dashboard' | 'users' | 'smtp';

const StatCard: React.FC<{ icon: React.ReactNode; label: string; value: number | string; color: string }> = ({
  icon,
  label,
  value,
  color,
}) => (
  <div
    className="card"
    style={{
      padding: 20,
      display: 'flex',
      alignItems: 'center',
      gap: 16,
      minWidth: 180,
    }}
  >
    <div
      style={{
        width: 48,
        height: 48,
        borderRadius: 'var(--radius)',
        background: color,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        color: '#fff',
        flexShrink: 0,
      }}
    >
      {icon}
    </div>
    <div>
      <div style={{ fontSize: 24, fontWeight: 700, lineHeight: 1.2 }}>{value}</div>
      <div style={{ fontSize: 13, color: 'var(--color-text-secondary)' }}>{label}</div>
    </div>
  </div>
);

const AdminPage: React.FC = () => {
  const { t } = useTranslation();
  const [activeTab, setActiveTab] = useState<Tab>('dashboard');

  // Dashboard
  const [stats, setStats] = useState<AdminStatsDTO | null>(null);
  const [statsLoading, setStatsLoading] = useState(true);

  // Users
  const [users, setUsers] = useState<AdminUserDTO[]>([]);
  const [totalUsers, setTotalUsers] = useState(0);
  const [usersLoading, setUsersLoading] = useState(true);
  const [userError, setUserError] = useState('');
  const [resetPwdId, setResetPwdId] = useState<string | null>(null);
  const [newPwd, setNewPwd] = useState('');
  const [resetPwdLoading, setResetPwdLoading] = useState(false);
  const [resetPwdSuccess, setResetPwdSuccess] = useState('');

  // SMTP
  const [smtp, setSmtp] = useState<SMTPSettings>({ host: '', port: 587, user: '', password: '', from: '', use_tls: true });
  const [smtpLoading, setSmtpLoading] = useState(true);
  const [smtpSaving, setSmtpSaving] = useState(false);
  const [smtpError, setSmtpError] = useState('');
  const [smtpSuccess, setSmtpSuccess] = useState('');
  const [testEmailTo, setTestEmailTo] = useState('');
  const [testEmailSending, setTestEmailSending] = useState(false);
  const [testEmailResult, setTestEmailResult] = useState<{ ok: boolean; msg: string } | null>(null);

  const loadStats = useCallback(async () => {
    setStatsLoading(true);
    try {
      const res = await adminApi.getStats();
      setStats(res.data);
    } catch {
      // ignore
    } finally {
      setStatsLoading(false);
    }
  }, []);

  const loadUsers = useCallback(async () => {
    setUsersLoading(true);
    setUserError('');
    try {
      const res = await adminApi.listUsers(100, 0);
      setUsers(res.data.data || []);
      setTotalUsers(res.data.total);
    } catch {
      setUserError(t('common.error'));
    } finally {
      setUsersLoading(false);
    }
  }, [t]);

  const loadSmtp = useCallback(async () => {
    setSmtpLoading(true);
    try {
      const res = await adminApi.getSMTPSettings();
      setSmtp(res.data);
    } catch {
      // ignore
    } finally {
      setSmtpLoading(false);
    }
  }, []);

  useEffect(() => {
    loadStats();
  }, [loadStats]);

  useEffect(() => {
    if (activeTab === 'users') loadUsers();
    if (activeTab === 'smtp') loadSmtp();
  }, [activeTab, loadUsers, loadSmtp]);

  // User actions
  const handleRoleChange = async (userId: string, role: string) => {
    try {
      await adminApi.updateUser(userId, { role });
      setUsers((prev) => prev.map((u) => (u.id === userId ? { ...u, role } : u)));
    } catch {
      setUserError(t('common.error'));
    }
  };

  const handleToggleActive = async (userId: string) => {
    try {
      const res = await adminApi.toggleActive(userId);
      setUsers((prev) => prev.map((u) => (u.id === userId ? { ...u, is_active: res.data.is_active } : u)));
    } catch {
      setUserError(t('common.error'));
    }
  };

  const handleDeleteUser = async (userId: string) => {
    if (!window.confirm(t('admin.deleteUserConfirm'))) return;
    try {
      await adminApi.deleteUser(userId);
      setUsers((prev) => prev.filter((u) => u.id !== userId));
      setTotalUsers((p) => p - 1);
    } catch {
      setUserError(t('common.error'));
    }
  };

  const handleResetPassword = async () => {
    if (!resetPwdId || !newPwd) return;
    setResetPwdLoading(true);
    setResetPwdSuccess('');
    setUserError('');
    try {
      await adminApi.resetPassword(resetPwdId, newPwd);
      setResetPwdSuccess(t('admin.passwordResetOk'));
      setResetPwdId(null);
      setNewPwd('');
    } catch {
      setUserError(t('common.error'));
    } finally {
      setResetPwdLoading(false);
    }
  };

  // SMTP actions
  const handleSaveSmtp = async () => {
    setSmtpSaving(true);
    setSmtpError('');
    setSmtpSuccess('');
    try {
      await adminApi.updateSMTPSettings({
        host: smtp.host,
        port: smtp.port,
        user: smtp.user,
        password: smtp.password,
        from: smtp.from,
        use_tls: smtp.use_tls,
      });
      setSmtpSuccess(t('common.success'));
    } catch {
      setSmtpError(t('common.error'));
    } finally {
      setSmtpSaving(false);
    }
  };

  const handleTestEmail = async () => {
    if (!testEmailTo) return;
    setTestEmailSending(true);
    setTestEmailResult(null);
    try {
      await adminApi.testEmail(testEmailTo);
      setTestEmailResult({ ok: true, msg: t('admin.testEmailSent') });
    } catch (err: any) {
      const msg = err.response?.data?.error || t('common.error');
      setTestEmailResult({ ok: false, msg });
    } finally {
      setTestEmailSending(false);
    }
  };

  const tabs: { key: Tab; icon: React.ReactNode; label: string }[] = [
    { key: 'dashboard', icon: <LayoutDashboard size={16} />, label: t('admin.dashboard') },
    { key: 'users', icon: <Users size={16} />, label: t('admin.users') },
    { key: 'smtp', icon: <Mail size={16} />, label: t('admin.smtp') },
  ];

  return (
    <div>
      <h1 style={{ fontSize: 24, fontWeight: 700, margin: '0 0 24px' }}>
        <ShieldCheck size={24} style={{ verticalAlign: 'middle', marginRight: 8 }} />
        {t('admin.title')}
      </h1>

      <div style={{ display: 'flex', gap: 24 }}>
        {/* Sidebar tabs */}
        <nav style={{ width: 200, flexShrink: 0 }}>
          {tabs.map((tab) => (
            <button
              key={tab.key}
              className="btn btn-secondary"
              onClick={() => setActiveTab(tab.key)}
              style={{
                width: '100%',
                justifyContent: 'flex-start',
                gap: 10,
                marginBottom: 4,
                background: activeTab === tab.key ? 'var(--color-primary-light)' : undefined,
                color: activeTab === tab.key ? 'var(--color-primary)' : undefined,
                borderColor: activeTab === tab.key ? 'var(--color-primary)' : undefined,
              }}
            >
              {tab.icon}
              {tab.label}
            </button>
          ))}
        </nav>

        {/* Content */}
        <div style={{ flex: 1, maxWidth: 900 }}>
          {/* ─── Dashboard Tab ─── */}
          {activeTab === 'dashboard' && (
            <div>
              {statsLoading ? (
                <div style={{ color: 'var(--color-text-secondary)' }}>{t('common.loading')}</div>
              ) : stats ? (
                <div style={{ display: 'flex', flexWrap: 'wrap', gap: 16 }}>
                  <StatCard icon={<Users size={22} />} label={t('admin.totalUsers')} value={stats.total_users} color="#6366F1" />
                  <StatCard icon={<CheckCircle size={22} />} label={t('admin.activeUsers')} value={stats.active_users} color="#10B981" />
                  <StatCard icon={<LayoutDashboard size={22} />} label={t('admin.totalWorkspaces')} value={stats.total_workspaces} color="#F59E0B" />
                  <StatCard icon={<Mail size={22} />} label={t('admin.totalBoards')} value={stats.total_boards} color="#3B82F6" />
                </div>
              ) : null}
            </div>
          )}

          {/* ─── Users Tab ─── */}
          {activeTab === 'users' && (
            <div>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
                <span style={{ fontSize: 14, color: 'var(--color-text-secondary)' }}>
                  {t('admin.totalUsers')}: {totalUsers}
                </span>
                <button className="btn btn-secondary btn-sm" onClick={loadUsers}>
                  <RefreshCw size={14} />
                  {t('common.edit')}
                </button>
              </div>

              {userError && (
                <div style={{ color: 'var(--color-danger)', fontSize: 14, marginBottom: 12, padding: '8px 12px', background: '#FEF2F2', borderRadius: 'var(--radius)' }}>
                  {userError}
                </div>
              )}
              {resetPwdSuccess && (
                <div style={{ color: 'var(--color-success)', fontSize: 14, marginBottom: 12, padding: '8px 12px', background: '#ECFDF5', borderRadius: 'var(--radius)' }}>
                  {resetPwdSuccess}
                </div>
              )}

              {usersLoading ? (
                <div style={{ color: 'var(--color-text-secondary)' }}>{t('common.loading')}</div>
              ) : (
                <div style={{ overflowX: 'auto' }}>
                  <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 14 }}>
                    <thead>
                      <tr style={{ borderBottom: '2px solid var(--color-border)' }}>
                        <th style={{ textAlign: 'left', padding: '8px 12px', fontWeight: 600 }}>{t('auth.email')}</th>
                        <th style={{ textAlign: 'left', padding: '8px 12px', fontWeight: 600 }}>{t('auth.username')}</th>
                        <th style={{ textAlign: 'left', padding: '8px 12px', fontWeight: 600 }}>{t('admin.role')}</th>
                        <th style={{ textAlign: 'center', padding: '8px 12px', fontWeight: 600 }}>{t('admin.active')}</th>
                        <th style={{ textAlign: 'center', padding: '8px 12px', fontWeight: 600 }}>2FA</th>
                        <th style={{ textAlign: 'left', padding: '8px 12px', fontWeight: 600 }}>{t('admin.createdAt')}</th>
                        <th style={{ textAlign: 'center', padding: '8px 12px', fontWeight: 600 }}>{t('admin.actions')}</th>
                      </tr>
                    </thead>
                    <tbody>
                      {users.map((u) => (
                        <tr key={u.id} style={{ borderBottom: '1px solid var(--color-border)' }}>
                          <td style={{ padding: '8px 12px' }}>{u.email}</td>
                          <td style={{ padding: '8px 12px' }}>{u.username}</td>
                          <td style={{ padding: '8px 12px' }}>
                            <select
                              className="input"
                              value={u.role}
                              onChange={(e) => handleRoleChange(u.id, e.target.value)}
                              style={{ height: 32, fontSize: 13, padding: '0 8px', minWidth: 100 }}
                            >
                              <option value="admin">Admin</option>
                              <option value="editor">Editor</option>
                              <option value="viewer">Viewer</option>
                            </select>
                          </td>
                          <td style={{ padding: '8px 12px', textAlign: 'center' }}>
                            <button
                              onClick={() => handleToggleActive(u.id)}
                              style={{
                                background: 'transparent',
                                border: 'none',
                                cursor: 'pointer',
                                color: u.is_active ? 'var(--color-success)' : 'var(--color-danger)',
                                display: 'inline-flex',
                                alignItems: 'center',
                              }}
                              title={u.is_active ? t('admin.deactivate') : t('admin.activate')}
                            >
                              {u.is_active ? <ToggleRight size={22} /> : <ToggleLeft size={22} />}
                            </button>
                          </td>
                          <td style={{ padding: '8px 12px', textAlign: 'center' }}>
                            {u.totp_enabled ? (
                              <CheckCircle size={16} style={{ color: 'var(--color-success)' }} />
                            ) : (
                              <XCircle size={16} style={{ color: 'var(--color-text-secondary)' }} />
                            )}
                          </td>
                          <td style={{ padding: '8px 12px', fontSize: 12, color: 'var(--color-text-secondary)' }}>
                            {new Date(u.created_at).toLocaleDateString()}
                          </td>
                          <td style={{ padding: '8px 12px', textAlign: 'center', whiteSpace: 'nowrap' }}>
                            <button
                              className="btn btn-secondary btn-sm"
                              onClick={() => { setResetPwdId(u.id); setNewPwd(''); setResetPwdSuccess(''); }}
                              style={{ gap: 4, marginRight: 4 }}
                            >
                              <KeyRound size={13} />
                            </button>
                            <button
                              className="btn btn-secondary btn-sm"
                              onClick={() => handleDeleteUser(u.id)}
                              style={{ gap: 4, color: 'var(--color-danger)' }}
                            >
                              <Trash2 size={13} />
                            </button>
                          </td>
                        </tr>
                      ))}
                      {users.length === 0 && (
                        <tr>
                          <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: 'var(--color-text-secondary)' }}>
                            {t('common.noResults')}
                          </td>
                        </tr>
                      )}
                    </tbody>
                  </table>
                </div>
              )}

              {/* Reset password dialog */}
              {resetPwdId && (
                <div
                  style={{
                    position: 'fixed',
                    inset: 0,
                    background: 'rgba(0,0,0,0.4)',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    zIndex: 200,
                  }}
                  onClick={() => setResetPwdId(null)}
                >
                  <div
                    className="card"
                    style={{ padding: 24, width: 360, zIndex: 201 }}
                    onClick={(e) => e.stopPropagation()}
                  >
                    <h3 style={{ fontSize: 16, fontWeight: 600, margin: '0 0 16px' }}>{t('admin.resetPassword')}</h3>
                    <div className="input-group">
                      <label className="input-label">{t('auth.newPassword')}</label>
                      <input
                        className="input"
                        type="password"
                        value={newPwd}
                        onChange={(e) => setNewPwd(e.target.value)}
                        minLength={6}
                      />
                    </div>
                    <div style={{ display: 'flex', gap: 8, marginTop: 12 }}>
                      <button className="btn btn-primary" onClick={handleResetPassword} disabled={resetPwdLoading || !newPwd}>
                        <KeyRound size={16} />
                        {resetPwdLoading ? t('common.loading') : t('admin.resetPassword')}
                      </button>
                      <button className="btn btn-secondary" onClick={() => setResetPwdId(null)}>
                        {t('common.cancel')}
                      </button>
                    </div>
                  </div>
                </div>
              )}
            </div>
          )}

          {/* ─── SMTP Tab ─── */}
          {activeTab === 'smtp' && (
            <div className="card" style={{ padding: 24 }}>
              <h2 style={{ fontSize: 18, fontWeight: 600, margin: '0 0 20px' }}>{t('admin.smtpSettings')}</h2>

              {smtpLoading ? (
                <div style={{ color: 'var(--color-text-secondary)' }}>{t('common.loading')}</div>
              ) : (
                <>
                  {smtpError && (
                    <div style={{ color: 'var(--color-danger)', fontSize: 14, marginBottom: 12, padding: '8px 12px', background: '#FEF2F2', borderRadius: 'var(--radius)' }}>
                      {smtpError}
                    </div>
                  )}
                  {smtpSuccess && (
                    <div style={{ color: 'var(--color-success)', fontSize: 14, marginBottom: 12, padding: '8px 12px', background: '#ECFDF5', borderRadius: 'var(--radius)' }}>
                      {smtpSuccess}
                    </div>
                  )}

                  <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16 }}>
                    <div className="input-group">
                      <label className="input-label">SMTP Host</label>
                      <input
                        className="input"
                        type="text"
                        value={smtp.host}
                        onChange={(e) => setSmtp({ ...smtp, host: e.target.value })}
                        placeholder="smtp.example.com"
                      />
                    </div>
                    <div className="input-group">
                      <label className="input-label">Port</label>
                      <input
                        className="input"
                        type="number"
                        value={smtp.port}
                        onChange={(e) => setSmtp({ ...smtp, port: parseInt(e.target.value) || 587 })}
                        min={1}
                        max={65535}
                      />
                    </div>
                    <div className="input-group">
                      <label className="input-label">{t('auth.username')}</label>
                      <input
                        className="input"
                        type="text"
                        value={smtp.user}
                        onChange={(e) => setSmtp({ ...smtp, user: e.target.value })}
                      />
                    </div>
                    <div className="input-group">
                      <label className="input-label">{t('auth.password')}</label>
                      <input
                        className="input"
                        type="password"
                        value={smtp.password}
                        onChange={(e) => setSmtp({ ...smtp, password: e.target.value })}
                        placeholder="••••••••"
                      />
                    </div>
                    <div className="input-group">
                      <label className="input-label">From</label>
                      <input
                        className="input"
                        type="email"
                        value={smtp.from}
                        onChange={(e) => setSmtp({ ...smtp, from: e.target.value })}
                      />
                    </div>
                    <div className="input-group" style={{ display: 'flex', alignItems: 'flex-end', gap: 8 }}>
                      <label style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer', fontSize: 14 }}>
                        <input
                          type="checkbox"
                          checked={smtp.use_tls}
                          onChange={(e) => setSmtp({ ...smtp, use_tls: e.target.checked })}
                        />
                        Use TLS
                      </label>
                    </div>
                  </div>

                  <button
                    className="btn btn-primary"
                    onClick={handleSaveSmtp}
                    disabled={smtpSaving}
                    style={{ marginTop: 20 }}
                  >
                    <Save size={16} />
                    {smtpSaving ? t('common.loading') : t('common.save')}
                  </button>

                  {/* Test Email */}
                  <div style={{ marginTop: 32, borderTop: '1px solid var(--color-border)', paddingTop: 20 }}>
                    <h3 style={{ fontSize: 16, fontWeight: 600, margin: '0 0 12px' }}>{t('admin.testEmail')}</h3>
                    <div style={{ display: 'flex', gap: 8, alignItems: 'flex-end' }}>
                      <div className="input-group" style={{ flex: 1, marginBottom: 0 }}>
                        <input
                          className="input"
                          type="email"
                          value={testEmailTo}
                          onChange={(e) => setTestEmailTo(e.target.value)}
                          placeholder="test@example.com"
                        />
                      </div>
                      <button
                        className="btn btn-secondary"
                        onClick={handleTestEmail}
                        disabled={testEmailSending || !testEmailTo}
                      >
                        <Send size={16} />
                        {testEmailSending ? t('common.loading') : t('admin.sendTest')}
                      </button>
                    </div>
                    {testEmailResult && (
                      <div
                        style={{
                          marginTop: 8,
                          fontSize: 14,
                          color: testEmailResult.ok ? 'var(--color-success)' : 'var(--color-danger)',
                          padding: '6px 10px',
                          background: testEmailResult.ok ? '#ECFDF5' : '#FEF2F2',
                          borderRadius: 'var(--radius)',
                        }}
                      >
                        {testEmailResult.msg}
                      </div>
                    )}
                  </div>
                </>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default AdminPage;

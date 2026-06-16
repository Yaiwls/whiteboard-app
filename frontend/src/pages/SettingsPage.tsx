import React, { useState, useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { useAuth } from '@/auth/AuthContext';
import { authApi } from '@/api/auth';
import TwoFASetup from '@/components/TwoFASetup';
import UserAvatar from '@/components/UserAvatar';
import type { UpdateProfileRequest, ChangePasswordRequest } from '@/types';
import { User, Shield, KeyRound, Save } from 'lucide-react';

const SettingsPage: React.FC = () => {
  const { t } = useTranslation();
  const { user } = useAuth();

  const [activeTab, setActiveTab] = useState<'profile' | 'security'>('profile');

  // Profile fields
  const [displayName, setDisplayName] = useState(user?.display_name || '');
  const [email, setEmail] = useState(user?.email || '');
  const [avatarUrl, setAvatarUrl] = useState(user?.avatar_url || '');
  const [profileLoading, setProfileLoading] = useState(false);
  const [profileError, setProfileError] = useState('');
  const [profileSuccess, setProfileSuccess] = useState('');

  // Password fields
  const [oldPassword, setOldPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmNewPassword, setConfirmNewPassword] = useState('');
  const [passwordLoading, setPasswordLoading] = useState(false);
  const [passwordError, setPasswordError] = useState('');
  const [passwordSuccess, setPasswordSuccess] = useState('');

  const [twoFAEnabled, setTwoFAEnabled] = useState(false);

  useEffect(() => {
    if (user) {
      setDisplayName(user.display_name || '');
      setEmail(user.email);
      setAvatarUrl(user.avatar_url || '');
    }
  }, [user]);

  const handleSaveProfile = async () => {
    setProfileLoading(true);
    setProfileError('');
    setProfileSuccess('');
    try {
      const data: UpdateProfileRequest = {
        display_name: displayName || undefined,
        avatar_url: avatarUrl || undefined,
      };
      await authApi.updateProfile(data);
      setProfileSuccess(t('common.success'));
    } catch (err: any) {
      const message = err.response?.data?.message || err.message || t('common.error');
      setProfileError(message);
    } finally {
      setProfileLoading(false);
    }
  };

  const handleChangePassword = async () => {
    if (newPassword !== confirmNewPassword) {
      setPasswordError(t('auth.passwordMismatch'));
      return;
    }
    if (!oldPassword || !newPassword) {
      setPasswordError(t('common.error'));
      return;
    }
    setPasswordLoading(true);
    setPasswordError('');
    setPasswordSuccess('');
    try {
      const data: ChangePasswordRequest = {
        old_password: oldPassword,
        new_password: newPassword,
      };
      await authApi.changePassword(data);
      setPasswordSuccess(t('common.success'));
      setOldPassword('');
      setNewPassword('');
      setConfirmNewPassword('');
    } catch (err: any) {
      const message = err.response?.data?.message || err.message || t('common.error');
      setPasswordError(message);
    } finally {
      setPasswordLoading(false);
    }
  };

  const handle2FAComplete = () => {
    setTwoFAEnabled(true);
  };

  const handle2FADisable = () => {
    setTwoFAEnabled(false);
  };

  const displayNameStr = user ? (user.display_name || user.username) : '';
  const userId = user?.id || '';

  return (
    <div>
      <h1 style={{ fontSize: 24, fontWeight: 700, margin: '0 0 24px' }}>{t('settings.title')}</h1>

      <div style={{ display: 'flex', gap: 24 }}>
        {/* Sidebar tabs */}
        <nav style={{ width: 200, flexShrink: 0 }}>
          <button
            className="btn btn-secondary"
            onClick={() => setActiveTab('profile')}
            style={{
              width: '100%',
              justifyContent: 'flex-start',
              gap: 10,
              marginBottom: 4,
              background: activeTab === 'profile' ? 'var(--color-primary-light)' : undefined,
              color: activeTab === 'profile' ? 'var(--color-primary)' : undefined,
              borderColor: activeTab === 'profile' ? 'var(--color-primary)' : undefined,
            }}
          >
            <User size={16} />
            {t('settings.profile')}
          </button>
          <button
            className="btn btn-secondary"
            onClick={() => setActiveTab('security')}
            style={{
              width: '100%',
              justifyContent: 'flex-start',
              gap: 10,
              background: activeTab === 'security' ? 'var(--color-primary-light)' : undefined,
              color: activeTab === 'security' ? 'var(--color-primary)' : undefined,
              borderColor: activeTab === 'security' ? 'var(--color-primary)' : undefined,
            }}
          >
            <Shield size={16} />
            {t('settings.security')}
          </button>
        </nav>

        {/* Content */}
        <div style={{ flex: 1, maxWidth: 560 }}>
          {activeTab === 'profile' && (
            <div className="card" style={{ padding: 24 }}>
              <h2 style={{ fontSize: 18, fontWeight: 600, margin: '0 0 20px' }}>{t('settings.profile')}</h2>

              {profileError && (
                <div style={{ color: 'var(--color-danger)', fontSize: 14, marginBottom: 16, padding: '8px 12px', background: '#FEF2F2', borderRadius: 'var(--radius)' }}>
                  {profileError}
                </div>
              )}
              {profileSuccess && (
                <div style={{ color: 'var(--color-success)', fontSize: 14, marginBottom: 16, padding: '8px 12px', background: '#ECFDF5', borderRadius: 'var(--radius)' }}>
                  {profileSuccess}
                </div>
              )}

              {/* Avatar preview */}
              <div style={{ display: 'flex', alignItems: 'center', gap: 16, marginBottom: 20 }}>
                <UserAvatar name={displayNameStr} avatarUrl={avatarUrl || null} size={64} userId={userId} />
                <div style={{ flex: 1 }}>
                  <div className="input-group" style={{ marginBottom: 0 }}>
                    <label className="input-label">{t('settings.avatar')} URL</label>
                    <input
                      className="input"
                      type="url"
                      value={avatarUrl}
                      onChange={(e) => setAvatarUrl(e.target.value)}
                      placeholder="https://example.com/avatar.png"
                    />
                  </div>
                </div>
              </div>

              <div className="input-group">
                <label className="input-label">{t('auth.displayName')}</label>
                <input
                  className="input"
                  type="text"
                  value={displayName}
                  onChange={(e) => setDisplayName(e.target.value)}
                  placeholder={t('auth.displayName')}
                />
              </div>

              <div className="input-group">
                <label className="input-label">{t('auth.email')}</label>
                <input
                  className="input"
                  type="email"
                  value={email}
                  disabled
                  style={{ opacity: 0.6, cursor: 'not-allowed' }}
                />
              </div>

              <button
                className="btn btn-primary"
                onClick={handleSaveProfile}
                disabled={profileLoading}
              >
                <Save size={16} />
                {profileLoading ? t('common.loading') : t('settings.save')}
              </button>
            </div>
          )}

          {activeTab === 'security' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
              {/* Change Password */}
              <div className="card" style={{ padding: 24 }}>
                <h2 style={{ fontSize: 18, fontWeight: 600, margin: '0 0 20px' }}>{t('settings.changePassword')}</h2>

                {passwordError && (
                  <div style={{ color: 'var(--color-danger)', fontSize: 14, marginBottom: 16, padding: '8px 12px', background: '#FEF2F2', borderRadius: 'var(--radius)' }}>
                    {passwordError}
                  </div>
                )}
                {passwordSuccess && (
                  <div style={{ color: 'var(--color-success)', fontSize: 14, marginBottom: 16, padding: '8px 12px', background: '#ECFDF5', borderRadius: 'var(--radius)' }}>
                    {passwordSuccess}
                  </div>
                )}

                <div className="input-group">
                  <label className="input-label">{t('settings.currentPassword')}</label>
                  <input
                    className="input"
                    type="password"
                    value={oldPassword}
                    onChange={(e) => setOldPassword(e.target.value)}
                    autoComplete="current-password"
                  />
                </div>

                <div className="input-group">
                  <label className="input-label">{t('settings.newPassword')}</label>
                  <input
                    className="input"
                    type="password"
                    value={newPassword}
                    onChange={(e) => setNewPassword(e.target.value)}
                    autoComplete="new-password"
                    minLength={8}
                  />
                </div>

                <div className="input-group">
                  <label className="input-label">{t('settings.confirmNewPassword')}</label>
                  <input
                    className="input"
                    type="password"
                    value={confirmNewPassword}
                    onChange={(e) => setConfirmNewPassword(e.target.value)}
                    autoComplete="new-password"
                    minLength={8}
                  />
                </div>

                <button
                  className="btn btn-primary"
                  onClick={handleChangePassword}
                  disabled={passwordLoading || !oldPassword || !newPassword}
                >
                  <KeyRound size={16} />
                  {passwordLoading ? t('common.loading') : t('settings.changePassword')}
                </button>
              </div>

              {/* Two-Factor Authentication */}
              <TwoFASetup
                isEnabled={twoFAEnabled}
                onComplete={handle2FAComplete}
                onDisable={handle2FADisable}
              />
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default SettingsPage;

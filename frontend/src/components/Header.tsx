import React, { useState, useRef, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useAuth } from '@/auth/AuthContext';
import { useWorkspaceStore } from '@/store/workspaceStore';
import UserAvatar from './UserAvatar';
import NotificationBell from './NotificationBell';
import {
  Search,
  Settings,
  LogOut,
  User,
  ChevronDown,
  Globe,
  ShieldCheck,
} from 'lucide-react';
import i18n from '@/i18n';

const Header: React.FC = () => {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { user, logout } = useAuth();
  const { currentWorkspace } = useWorkspaceStore();
  const [showUserMenu, setShowUserMenu] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const menuRef = useRef<HTMLDivElement>(null);

  const displayName = user ? (user.display_name || user.username) : '';

  useEffect(() => {
    const handleClickOutside = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setShowUserMenu(false);
      }
    };
    document.addEventListener('mousedown', handleClickOutside);
    return () => document.removeEventListener('mousedown', handleClickOutside);
  }, []);

  const toggleLanguage = () => {
    const newLng = i18n.language === 'ru' ? 'en' : 'ru';
    i18n.changeLanguage(newLng);
  };

  return (
    <div style={{ display: 'flex', alignItems: 'center', width: '100%', height: '100%', gap: 16 }}>
      {/* Left: Workspace name */}
      <div style={{ flex: 1, minWidth: 0 }}>
        {currentWorkspace && (
          <h1 style={{ fontSize: 16, fontWeight: 600, margin: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
            {currentWorkspace.name}
          </h1>
        )}
      </div>

      {/* Center: Search */}
      <div style={{ position: 'relative', width: 280 }}>
        <Search
          size={16}
          style={{
            position: 'absolute',
            left: 10,
            top: '50%',
            transform: 'translateY(-50%)',
            color: 'var(--color-text-secondary)',
            pointerEvents: 'none',
          }}
        />
        <input
          className="input"
          type="text"
          placeholder={t('common.search')}
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          style={{ paddingLeft: 32, height: 36, fontSize: 14 }}
        />
      </div>

      {/* Right: Notification + Language + User menu */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
        <NotificationBell />

        <button
          className="btn btn-secondary btn-sm"
          onClick={toggleLanguage}
          title="Language"
          style={{ gap: 4 }}
        >
          <Globe size={16} />
          <span>{i18n.language.toUpperCase()}</span>
        </button>

        <div style={{ position: 'relative' }} ref={menuRef}>
          <button
            className="btn btn-secondary btn-sm"
            onClick={() => setShowUserMenu(!showUserMenu)}
            style={{ gap: 6, paddingRight: 8 }}
          >
            {user && (
              <UserAvatar name={displayName} avatarUrl={user.avatar_url} size={28} userId={user.id} />
            )}
            <ChevronDown size={14} />
          </button>

          {showUserMenu && (
            <div
              className="fade-in"
              style={{
                position: 'absolute',
                right: 0,
                top: '100%',
                marginTop: 4,
                background: 'var(--color-surface)',
                border: '1px solid var(--color-border)',
                borderRadius: 'var(--radius)',
                boxShadow: 'var(--shadow-lg)',
                minWidth: 220,
                zIndex: 100,
                overflow: 'hidden',
              }}
            >
              {user && (
                <div
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 12,
                    padding: '12px 16px',
                    borderBottom: '1px solid var(--color-border)',
                  }}
                >
                  <UserAvatar name={displayName} avatarUrl={user.avatar_url} size={40} userId={user.id} />
                  <div style={{ minWidth: 0 }}>
                    <div style={{ fontSize: 14, fontWeight: 600, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {displayName}
                    </div>
                    <div style={{ fontSize: 12, color: 'var(--color-text-secondary)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {user.email}
                    </div>
                  </div>
                </div>
              )}

              <div style={{ padding: '4px 0' }}>
                <button
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 10,
                    width: '100%',
                    padding: '8px 16px',
                    border: 'none',
                    background: 'transparent',
                    cursor: 'pointer',
                    fontSize: 14,
                    color: 'var(--color-text)',
                    textAlign: 'left',
                  }}
                  onClick={() => {
                    navigate('/settings');
                    setShowUserMenu(false);
                  }}
                  onMouseEnter={(e) => { (e.currentTarget as HTMLElement).style.background = 'var(--color-bg)'; }}
                  onMouseLeave={(e) => { (e.currentTarget as HTMLElement).style.background = 'transparent'; }}
                >
                  <User size={16} />
                  {t('settings.profile')}
                </button>
                <button
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 10,
                    width: '100%',
                    padding: '8px 16px',
                    border: 'none',
                    background: 'transparent',
                    cursor: 'pointer',
                    fontSize: 14,
                    color: 'var(--color-text)',
                    textAlign: 'left',
                  }}
                  onClick={() => {
                    navigate('/settings');
                    setShowUserMenu(false);
                  }}
                  onMouseEnter={(e) => { (e.currentTarget as HTMLElement).style.background = 'var(--color-bg)'; }}
                  onMouseLeave={(e) => { (e.currentTarget as HTMLElement).style.background = 'transparent'; }}
                >
                  <Settings size={16} />
                  {t('settings.title')}
                </button>
                {user?.role === 'admin' && (
                  <button
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      gap: 10,
                      width: '100%',
                      padding: '8px 16px',
                      border: 'none',
                      background: 'transparent',
                      cursor: 'pointer',
                      fontSize: 14,
                      color: 'var(--color-text)',
                      textAlign: 'left',
                    }}
                    onClick={() => {
                      navigate('/admin');
                      setShowUserMenu(false);
                    }}
                    onMouseEnter={(e) => { (e.currentTarget as HTMLElement).style.background = 'var(--color-bg)'; }}
                    onMouseLeave={(e) => { (e.currentTarget as HTMLElement).style.background = 'transparent'; }}
                  >
                    <ShieldCheck size={16} />
                    {t('admin.title')}
                  </button>
                )}
              </div>

              <div style={{ borderTop: '1px solid var(--color-border)', padding: '4px 0' }}>
                <button
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 10,
                    width: '100%',
                    padding: '8px 16px',
                    border: 'none',
                    background: 'transparent',
                    cursor: 'pointer',
                    fontSize: 14,
                    color: 'var(--color-danger)',
                    textAlign: 'left',
                  }}
                  onClick={() => {
                    logout();
                    setShowUserMenu(false);
                  }}
                  onMouseEnter={(e) => { (e.currentTarget as HTMLElement).style.background = 'var(--color-bg)'; }}
                  onMouseLeave={(e) => { (e.currentTarget as HTMLElement).style.background = 'transparent'; }}
                >
                  <LogOut size={16} />
                  {t('auth.logout')}
                </button>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default Header;

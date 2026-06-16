import React, { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useAuth } from '@/auth/AuthContext';
import { LogIn, Building2 } from 'lucide-react';

const LoginPage: React.FC = () => {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { login, loginLDAP } = useAuth();

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showLDAP, setShowLDAP] = useState(false);
  const [ldapUsername, setLdapUsername] = useState('');
  const [ldapPassword, setLdapPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      const data = await login(email, password);
      // @ts-expect-error requires_2fa may exist on response
      if (data.requires_2fa && data.temp_token) {
        // @ts-expect-error temp_token may exist on response
        navigate('/2fa', { state: { tempToken: data.temp_token } });
      } else {
        navigate('/');
      }
    } catch {
      setError(t('auth.invalidCredentials'));
    } finally {
      setLoading(false);
    }
  };

  const handleLDAPLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await loginLDAP(ldapUsername, ldapPassword);
      navigate('/');
    } catch {
      setError(t('auth.invalidCredentials'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="auth-page">
      <div className="card auth-card">
        <h1 className="auth-title">{t('auth.login')}</h1>
        <p className="auth-subtitle">{t('app.tagline')}</p>

        {!showLDAP ? (
          <form onSubmit={handleLogin}>
            <div className="input-group">
              <label className="input-label">{t('auth.email')}</label>
              <input
                className="input"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="email@example.com"
                required
                autoComplete="email"
              />
            </div>

            <div className="input-group">
              <label className="input-label">{t('auth.password')}</label>
              <input
                className="input"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="••••••••"
                required
                autoComplete="current-password"
              />
            </div>

            {error && (
              <div style={{ color: 'var(--color-danger)', fontSize: 14, marginBottom: 16 }}>
                {error}
              </div>
            )}

            <button className="btn btn-primary" type="submit" disabled={loading} style={{ width: '100%', justifyContent: 'center' }}>
              <LogIn size={16} />
              {loading ? t('common.loading') : t('auth.loginButton')}
            </button>

            <div style={{ marginTop: 12, textAlign: 'right' }}>
              <Link to="/forgot-password" style={{ fontSize: 14 }}>
                {t('auth.forgotPassword')}
              </Link>
            </div>

            <div className="auth-divider">
              <span>или</span>
            </div>

            <button
              className="btn btn-secondary"
              type="button"
              onClick={() => setShowLDAP(true)}
              style={{ width: '100%', justifyContent: 'center' }}
            >
              <Building2 size={16} />
              {t('auth.loginLDAP')}
            </button>

            <div className="auth-footer">
              <span>{t('auth.noAccount')}</span>{' '}
              <Link to="/register">{t('auth.register')}</Link>
            </div>
          </form>
        ) : (
          <form onSubmit={handleLDAPLogin}>
            <div className="input-group">
              <label className="input-label">{t('auth.ldapUsername')}</label>
              <input
                className="input"
                type="text"
                value={ldapUsername}
                onChange={(e) => setLdapUsername(e.target.value)}
                placeholder="username"
                required
              />
            </div>

            <div className="input-group">
              <label className="input-label">{t('auth.ldapPassword')}</label>
              <input
                className="input"
                type="password"
                value={ldapPassword}
                onChange={(e) => setLdapPassword(e.target.value)}
                placeholder="••••••••"
                required
              />
            </div>

            {error && (
              <div style={{ color: 'var(--color-danger)', fontSize: 14, marginBottom: 16 }}>
                {error}
              </div>
            )}

            <button className="btn btn-primary" type="submit" disabled={loading} style={{ width: '100%', justifyContent: 'center' }}>
              <Building2 size={16} />
              {loading ? t('common.loading') : t('auth.loginLDAP')}
            </button>

            <button
              className="btn btn-secondary"
              type="button"
              onClick={() => { setShowLDAP(false); setError(''); }}
              style={{ width: '100%', justifyContent: 'center', marginTop: 8 }}
            >
              {t('common.back')}
            </button>
          </form>
        )}
      </div>
    </div>
  );
};

export default LoginPage;

import React, { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { authApi } from '@/api/auth';
import { useAuth } from '@/auth/AuthContext';
import type { RegisterRequest } from '@/types';
import { UserPlus } from 'lucide-react';

const RegisterPage: React.FC = () => {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { login } = useAuth();

  const [displayName, setDisplayName] = useState('');
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleRegister = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');

    if (password !== confirmPassword) {
      setError(t('auth.passwordMismatch'));
      return;
    }

    setLoading(true);
    try {
      const reqData: RegisterRequest = {
        email,
        username,
        password,
        display_name: displayName || undefined,
      };
      await authApi.register(reqData);
      // Auto-login after registration
      await login(email, password);
      navigate('/');
    } catch (err: any) {
      const message = err.response?.data?.message || err.message || t('common.error');
      setError(message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="auth-page">
      <div className="card auth-card">
        <h1 className="auth-title">{t('auth.register')}</h1>
        <p className="auth-subtitle">{t('app.tagline')}</p>

        <form onSubmit={handleRegister}>
          <div className="input-group">
            <label className="input-label">{t('auth.displayName')}</label>
            <input
              className="input"
              type="text"
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
              placeholder="Ivan Ivanov"
              autoComplete="name"
            />
          </div>

          <div className="input-group">
            <label className="input-label">{t('auth.username')}</label>
            <input
              className="input"
              type="text"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              placeholder="ivan"
              required
              autoComplete="username"
            />
          </div>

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
              autoComplete="new-password"
              minLength={8}
            />
          </div>

          <div className="input-group">
            <label className="input-label">{t('auth.confirmPassword')}</label>
            <input
              className="input"
              type="password"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              placeholder="••••••••"
              required
              autoComplete="new-password"
              minLength={8}
            />
          </div>

          {error && (
            <div style={{ color: 'var(--color-danger)', fontSize: 14, marginBottom: 16 }}>
              {error}
            </div>
          )}

          <button className="btn btn-primary" type="submit" disabled={loading} style={{ width: '100%', justifyContent: 'center' }}>
            <UserPlus size={16} />
            {loading ? t('common.loading') : t('auth.registerButton')}
          </button>

          <div className="auth-footer">
            <span>{t('auth.haveAccount')}</span>{' '}
            <Link to="/login">{t('auth.login')}</Link>
          </div>
        </form>
      </div>
    </div>
  );
};

export default RegisterPage;

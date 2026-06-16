import React, { useState } from 'react';
import { Link } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { authApi } from '@/api/auth';
import { Mail, ArrowLeft, CheckCircle } from 'lucide-react';

const ForgotPasswordPage: React.FC = () => {
  const { t } = useTranslation();

  const [email, setEmail] = useState('');
  const [sent, setSent] = useState(false);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await authApi.forgotPassword({ email });
      setSent(true);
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
        <h1 className="auth-title">{t('auth.resetPassword')}</h1>
        <p className="auth-subtitle">
          {sent ? t('common.success') : t('auth.forgotPassword')}
        </p>

        {sent ? (
          <div style={{ textAlign: 'center' }}>
            <div style={{ display: 'flex', justifyContent: 'center', marginBottom: 16 }}>
              <CheckCircle size={48} style={{ color: 'var(--color-success)' }} />
            </div>
            <p style={{ fontSize: 14, color: 'var(--color-text-secondary)', marginBottom: 8 }}>
              Check your email
            </p>
            <p style={{ fontSize: 14, marginBottom: 24 }}>
              A password reset link has been sent to <strong>{email}</strong>
            </p>
            <Link to="/login" className="btn btn-primary" style={{ display: 'inline-flex', justifyContent: 'center', width: '100%' }}>
              <ArrowLeft size={16} />
              {t('auth.login')}
            </Link>
          </div>
        ) : (
          <form onSubmit={handleSubmit}>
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

            {error && (
              <div style={{ color: 'var(--color-danger)', fontSize: 14, marginBottom: 16 }}>
                {error}
              </div>
            )}

            <button className="btn btn-primary" type="submit" disabled={loading} style={{ width: '100%', justifyContent: 'center' }}>
              <Mail size={16} />
              {loading ? t('common.loading') : t('auth.sendResetLink')}
            </button>

            <div className="auth-footer">
              <Link to="/login">
                <ArrowLeft size={14} style={{ verticalAlign: 'middle', marginRight: 4 }} />
                {t('auth.login')}
              </Link>
            </div>
          </form>
        )}
      </div>
    </div>
  );
};

export default ForgotPasswordPage;

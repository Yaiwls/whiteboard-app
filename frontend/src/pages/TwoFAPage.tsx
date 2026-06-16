import React, { useState, useRef, useEffect } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useAuth } from '@/auth/AuthContext';
import { Shield } from 'lucide-react';

const TwoFAPage: React.FC = () => {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const location = useLocation();
  const { verify2FA } = useAuth();

  const tempToken = (location.state as { tempToken?: string } | null)?.tempToken || '';
  const [code, setCode] = useState<string[]>(['', '', '', '', '', '']);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const inputRefs = useRef<(HTMLInputElement | null)[]>([]);

  useEffect(() => {
    if (!tempToken) {
      navigate('/login', { replace: true });
      return;
    }
    inputRefs.current[0]?.focus();
  }, [tempToken, navigate]);

  const handleChange = (index: number, value: string) => {
    if (!/^\d*$/.test(value)) return;
    const newCode = [...code];
    newCode[index] = value.slice(-1);
    setCode(newCode);

    if (value && index < 5) {
      inputRefs.current[index + 1]?.focus();
    }
  };

  const handleKeyDown = (index: number, e: React.KeyboardEvent) => {
    if (e.key === 'Backspace' && !code[index] && index > 0) {
      inputRefs.current[index - 1]?.focus();
    }
  };

  const handlePaste = (e: React.ClipboardEvent) => {
    e.preventDefault();
    const pasteData = e.clipboardData.getData('text').replace(/\D/g, '').slice(0, 6);
    if (pasteData.length > 0) {
      const newCode = [...code];
      for (let i = 0; i < pasteData.length && i < 6; i++) {
        newCode[i] = pasteData[i];
      }
      setCode(newCode);
      const focusIndex = Math.min(pasteData.length, 5);
      inputRefs.current[focusIndex]?.focus();
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const fullCode = code.join('');
    if (fullCode.length !== 6) return;

    setError('');
    setLoading(true);
    try {
      await verify2FA(tempToken, fullCode);
      navigate('/');
    } catch {
      setError(t('auth.invalidCredentials'));
      setCode(['', '', '', '', '', '']);
      inputRefs.current[0]?.focus();
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="auth-page">
      <div className="card auth-card">
        <div style={{ textAlign: 'center', marginBottom: 8 }}>
          <Shield size={40} style={{ color: 'var(--color-primary)' }} />
        </div>
        <h1 className="auth-title" style={{ textAlign: 'center' }}>{t('auth.twoFATitle')}</h1>
        <p className="auth-subtitle" style={{ textAlign: 'center' }}>{t('auth.twoFADescription')}</p>

        <form onSubmit={handleSubmit}>
          <div style={{ display: 'flex', gap: 8, justifyContent: 'center', margin: '24px 0' }}>
            {code.map((digit, index) => (
              <input
                key={index}
                ref={(el) => { inputRefs.current[index] = el; }}
                type="text"
                inputMode="numeric"
                maxLength={1}
                value={digit}
                onChange={(e) => handleChange(index, e.target.value)}
                onKeyDown={(e) => handleKeyDown(index, e)}
                onPaste={index === 0 ? handlePaste : undefined}
                style={{
                  width: 48,
                  height: 56,
                  textAlign: 'center',
                  fontSize: 24,
                  fontWeight: 600,
                  fontFamily: 'monospace',
                  border: '2px solid var(--color-border)',
                  borderRadius: 'var(--radius)',
                  outline: 'none',
                  transition: 'border-color var(--transition)',
                  caretColor: 'var(--color-primary)',
                }}
                onFocus={(e) => {
                  (e.target as HTMLElement).style.borderColor = 'var(--color-primary)';
                  (e.target as HTMLElement).style.boxShadow = '0 0 0 3px var(--color-primary-light)';
                }}
                onBlur={(e) => {
                  (e.target as HTMLElement).style.borderColor = 'var(--color-border)';
                  (e.target as HTMLElement).style.boxShadow = 'none';
                }}
              />
            ))}
          </div>

          {error && (
            <div style={{ color: 'var(--color-danger)', fontSize: 14, marginBottom: 16, textAlign: 'center' }}>
              {error}
            </div>
          )}

          <button className="btn btn-primary" type="submit" disabled={loading || code.join('').length !== 6} style={{ width: '100%', justifyContent: 'center' }}>
            <Shield size={16} />
            {loading ? t('common.loading') : t('auth.twoFAVerify')}
          </button>
        </form>
      </div>
    </div>
  );
};

export default TwoFAPage;

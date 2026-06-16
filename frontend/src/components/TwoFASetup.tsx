import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { authApi } from '@/api/auth';
import type { Setup2FAResponse, Enable2FAResponse } from '@/types';
import { Shield, Copy, Check, AlertTriangle } from 'lucide-react';

interface TwoFASetupProps {
  onComplete?: () => void;
  onDisable?: () => void;
  isEnabled?: boolean;
}

const TwoFASetup: React.FC<TwoFASetupProps> = ({ onComplete, onDisable, isEnabled = false }) => {
  const { t } = useTranslation();

  const [step, setStep] = useState<'setup' | 'verify' | 'codes' | 'disable'>(
    isEnabled ? 'disable' : 'setup'
  );
  const [setupData, setSetupData] = useState<Setup2FAResponse | null>(null);
  const [recoveryCodes, setRecoveryCodes] = useState<string[]>([]);
  const [code, setCode] = useState('');
  const [disableCode, setDisableCode] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [copied, setCopied] = useState<'codes' | 'secret' | null>(null);

  const handleSetup = async () => {
    setLoading(true);
    setError('');
    try {
      const response = await authApi.setup2FA();
      setSetupData(response.data);
      setStep('verify');
    } catch (err: any) {
      setError(err.response?.data?.message || t('common.error'));
    } finally {
      setLoading(false);
    }
  };

  const handleVerify = async () => {
    if (code.length !== 6) return;
    setLoading(true);
    setError('');
    try {
      const response = await authApi.enable2FA(code);
      setRecoveryCodes(response.data.recoveryCodes);
      setStep('codes');
      setCode('');
    } catch (err: any) {
      setError(err.response?.data?.message || t('common.error'));
    } finally {
      setLoading(false);
    }
  };

  const handleDisable = async () => {
    if (disableCode.length !== 6) return;
    setLoading(true);
    setError('');
    try {
      await authApi.disable2FA(disableCode);
      setDisableCode('');
      setStep('setup');
      onDisable?.();
    } catch (err: any) {
      setError(err.response?.data?.message || t('common.error'));
    } finally {
      setLoading(false);
    }
  };

  const handleCopyToClipboard = (text: string, type: 'codes' | 'secret') => {
    navigator.clipboard.writeText(text);
    setCopied(type);
    setTimeout(() => setCopied(null), 2000);
  };

  const handleDone = () => {
    onComplete?.();
  };

  return (
    <div className="card" style={{ padding: 20 }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 16 }}>
        <Shield size={20} style={{ color: 'var(--color-primary)' }} />
        <h3 style={{ fontSize: 16, fontWeight: 600, margin: 0 }}>{t('settings.twoFA')}</h3>
        {isEnabled && step !== 'codes' && (
          <span
            style={{
              fontSize: 11,
              padding: '2px 8px',
              borderRadius: 4,
              background: 'var(--color-primary-light)',
              color: 'var(--color-primary)',
              fontWeight: 500,
            }}
          >
            {t('settings.twoFAEnable')}
          </span>
        )}
      </div>

      {error && (
        <div
          style={{
            color: 'var(--color-danger)',
            fontSize: 14,
            marginBottom: 12,
            padding: '8px 12px',
            background: '#FEF2F2',
            borderRadius: 'var(--radius)',
            display: 'flex',
            alignItems: 'center',
            gap: 8,
          }}
        >
          <AlertTriangle size={14} />
          {error}
        </div>
      )}

      {/* Step: Setup — Enable 2FA */}
      {step === 'setup' && (
        <div>
          <p style={{ color: 'var(--color-text-secondary)', fontSize: 14, marginBottom: 16, lineHeight: 1.5 }}>
            {t('settings.twoFASetupDescription')}
          </p>
          <button
            className="btn btn-primary"
            onClick={handleSetup}
            disabled={loading}
          >
            <Shield size={16} />
            {loading ? t('common.loading') : t('settings.twoFAEnable')}
          </button>
        </div>
      )}

      {/* Step: Verify — Show secret + QR, enter TOTP code */}
      {step === 'verify' && setupData && (
        <div>
          <p style={{ color: 'var(--color-text-secondary)', fontSize: 14, marginBottom: 16, lineHeight: 1.5 }}>
            {t('settings.twoFASetupDescription')}
          </p>

          <div
            style={{
              background: 'var(--color-bg)',
              borderRadius: 'var(--radius)',
              padding: 16,
              marginBottom: 16,
            }}
          >
            <div className="input-group">
              <label className="input-label">Secret Key</label>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <code
                  style={{
                    flex: 1,
                    fontFamily: 'monospace',
                    fontSize: 14,
                    wordBreak: 'break-all',
                    background: 'var(--color-surface)',
                    padding: '8px 12px',
                    borderRadius: 'var(--radius)',
                    border: '1px solid var(--color-border)',
                  }}
                >
                  {setupData.secret}
                </code>
                <button
                  className="btn btn-secondary btn-sm"
                  onClick={() => handleCopyToClipboard(setupData.secret, 'secret')}
                  style={{ flexShrink: 0 }}
                >
                  {copied === 'secret' ? <Check size={14} /> : <Copy size={14} />}
                </button>
              </div>
            </div>

            {setupData.qrUri && (
              <div className="input-group">
                <label className="input-label">QR Code</label>
                <div
                  style={{
                    background: 'var(--color-surface)',
                    padding: 16,
                    borderRadius: 'var(--radius)',
                    border: '1px solid var(--color-border)',
                    textAlign: 'center',
                  }}
                >
                  {/* Render QR URI as an image if it's a data URI, otherwise show text */}
                  {setupData.qrUri.startsWith('data:') ? (
                    <img
                      src={setupData.qrUri}
                      alt="2FA QR Code"
                      style={{ maxWidth: 200, maxHeight: 200, imageRendering: 'pixelated' }}
                    />
                  ) : (
                    <p style={{ fontSize: 12, wordBreak: 'break-all', color: 'var(--color-text-secondary)' }}>
                      {setupData.qrUri}
                    </p>
                  )}
                </div>
              </div>
            )}
          </div>

          <div className="input-group">
            <label className="input-label">{t('settings.twoFACode')}</label>
            <input
              className="input"
              type="text"
              maxLength={6}
              value={code}
              onChange={(e) => setCode(e.target.value.replace(/\D/g, ''))}
              onKeyDown={(e) => e.key === 'Enter' && code.length === 6 && handleVerify()}
              placeholder="000000"
              autoComplete="one-time-code"
              style={{
                fontFamily: 'monospace',
                fontSize: 18,
                textAlign: 'center',
                letterSpacing: 8,
              }}
            />
          </div>

          <div style={{ display: 'flex', gap: 8 }}>
            <button
              className="btn btn-secondary"
              onClick={() => { setStep('setup'); setCode(''); setError(''); }}
              style={{ flex: 1, justifyContent: 'center' }}
            >
              {t('common.back')}
            </button>
            <button
              className="btn btn-primary"
              onClick={handleVerify}
              disabled={code.length !== 6 || loading}
              style={{ flex: 2, justifyContent: 'center' }}
            >
              {loading ? t('common.loading') : t('auth.twoFAVerify')}
            </button>
          </div>
        </div>
      )}

      {/* Step: Recovery codes */}
      {step === 'codes' && (
        <div>
          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              gap: 8,
              marginBottom: 16,
              color: 'var(--color-success)',
              fontWeight: 500,
            }}
          >
            <Check size={20} />
            <span>{t('common.success')}</span>
          </div>

          <div
            style={{
              display: 'flex',
              alignItems: 'flex-start',
              gap: 8,
              padding: 12,
              background: '#FFFBEB',
              borderRadius: 'var(--radius)',
              marginBottom: 16,
              fontSize: 13,
              color: '#92400E',
            }}
          >
            <AlertTriangle size={16} style={{ flexShrink: 0, marginTop: 1 }} />
            <span>
              Save these recovery codes in a safe place. Each code can only be used once.
            </span>
          </div>

          <div
            style={{
              background: 'var(--color-bg)',
              borderRadius: 'var(--radius)',
              padding: 16,
              marginBottom: 16,
            }}
          >
            <div
              style={{
                fontFamily: 'monospace',
                fontSize: 14,
                lineHeight: 2.2,
                columns: 2,
                columnGap: 16,
              }}
            >
              {recoveryCodes.map((rc, i) => (
                <div key={i} style={{ breakInside: 'avoid' }}>
                  {rc}
                </div>
              ))}
            </div>
          </div>

          <div style={{ display: 'flex', gap: 8 }}>
            <button
              className="btn btn-secondary"
              onClick={() => handleCopyToClipboard(recoveryCodes.join('
'), 'codes')}
              style={{ flex: 1, justifyContent: 'center' }}
            >
              {copied === 'codes' ? <Check size={16} /> : <Copy size={16} />}
              {copied === 'codes' ? t('common.success') : 'Copy Recovery Codes'}
            </button>
            <button
              className="btn btn-primary"
              onClick={handleDone}
              style={{ flex: 1, justifyContent: 'center' }}
            >
              {t('common.confirm')}
            </button>
          </div>
        </div>
      )}

      {/* Step: Disable 2FA */}
      {step === 'disable' && (
        <div>
          <p style={{ color: 'var(--color-text-secondary)', fontSize: 14, marginBottom: 16, lineHeight: 1.5 }}>
            {t('settings.twoFADisableDescription')}
          </p>

          <div className="input-group">
            <label className="input-label">{t('settings.twoFACode')}</label>
            <input
              className="input"
              type="text"
              maxLength={6}
              value={disableCode}
              onChange={(e) => setDisableCode(e.target.value.replace(/\D/g, ''))}
              onKeyDown={(e) => e.key === 'Enter' && disableCode.length === 6 && handleDisable()}
              placeholder="000000"
              autoComplete="one-time-code"
              style={{
                fontFamily: 'monospace',
                fontSize: 18,
                textAlign: 'center',
                letterSpacing: 8,
              }}
            />
          </div>

          <button
            className="btn btn-danger"
            onClick={handleDisable}
            disabled={disableCode.length !== 6 || loading}
            style={{ width: '100%', justifyContent: 'center' }}
          >
            <Shield size={16} />
            {loading ? t('common.loading') : t('settings.twoFADisable')}
          </button>
        </div>
      )}
    </div>
  );
};

export default TwoFASetup;

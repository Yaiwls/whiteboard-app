import React, { createContext, useContext, useState, useCallback, useEffect, useRef } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { authApi } from '@/api/auth';
import type { UserDTO, AuthResponse } from '@/types';

interface AuthContextValue {
  user: UserDTO | null;
  isAuthenticated: boolean;
  loading: boolean;
  login: (email: string, password: string) => Promise<AuthResponse>;
  loginLDAP: (username: string, password: string) => Promise<AuthResponse>;
  verify2FA: (tempToken: string, code: string) => Promise<AuthResponse>;
  logout: () => Promise<void>;
  refreshSession: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue | null>(null);

function storeTokens(data: AuthResponse) {
  localStorage.setItem('access_token', data.access_token);
  localStorage.setItem('refresh_token', data.refresh_token);
  localStorage.setItem('expires_at', data.expires_at);
}

function clearTokens() {
  localStorage.removeItem('access_token');
  localStorage.removeItem('refresh_token');
  localStorage.removeItem('expires_at');
}

function isTokenExpired(): boolean {
  const expiresAt = localStorage.getItem('expires_at');
  if (!expiresAt) return true;
  return new Date(expiresAt).getTime() - Date.now() < 30_000; // 30s buffer
}

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<UserDTO | null>(null);
  const [loading, setLoading] = useState(true);
  const queryClient = useQueryClient();
  const refreshTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const isAuthenticated = user !== null;

  const clearSession = useCallback(() => {
    setUser(null);
    clearTokens();
    queryClient.clear();
    if (refreshTimerRef.current) {
      clearTimeout(refreshTimerRef.current);
      refreshTimerRef.current = null;
    }
  }, [queryClient]);

  const scheduleRefresh = useCallback(() => {
    if (refreshTimerRef.current) {
      clearTimeout(refreshTimerRef.current);
    }

    const expiresAt = localStorage.getItem('expires_at');
    if (!expiresAt) return;

    const expiresIn = new Date(expiresAt).getTime() - Date.now() - 60_000; // refresh 1 min before expiry
    if (expiresIn <= 0) return;

    refreshTimerRef.current = setTimeout(async () => {
      try {
        await refreshSessionInternal();
      } catch {
        clearSession();
      }
    }, expiresIn);
  }, [clearSession]);

  const refreshSessionInternal = async () => {
    const refreshToken = localStorage.getItem('refresh_token');
    if (!refreshToken) {
      clearSession();
      return;
    }

    const response = await authApi.refreshToken(refreshToken);
    const data = response.data;
    storeTokens(data);
    setUser(data.user);
    scheduleRefresh();
  };

  const refreshSession = useCallback(async () => {
    try {
      await refreshSessionInternal();
    } catch {
      clearSession();
    }
  }, [clearSession, scheduleRefresh]);

  // Auto-refresh on mount and schedule periodic refreshes
  useEffect(() => {
    const init = async () => {
      const accessToken = localStorage.getItem('access_token');
      if (!accessToken) {
        setLoading(false);
        return;
      }

      try {
        const response = await authApi.getProfile();
        setUser(response.data);
        scheduleRefresh();
      } catch {
        // Try refreshing the token
        try {
          await refreshSessionInternal();
        } catch {
          clearSession();
        }
      } finally {
        setLoading(false);
      }
    };

    init();

    return () => {
      if (refreshTimerRef.current) {
        clearTimeout(refreshTimerRef.current);
      }
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const login = useCallback(async (email: string, password: string): Promise<AuthResponse> => {
    const response = await authApi.login({ email, password });
    const data = response.data;
    storeTokens(data);
    setUser(data.user);
    scheduleRefresh();
    return data;
  }, [scheduleRefresh]);

  const loginLDAP = useCallback(async (username: string, password: string): Promise<AuthResponse> => {
    const response = await authApi.loginLDAP({ username, password });
    const data = response.data;
    storeTokens(data);
    setUser(data.user);
    scheduleRefresh();
    return data;
  }, [scheduleRefresh]);

  const verify2FA = useCallback(async (tempToken: string, code: string): Promise<AuthResponse> => {
    const response = await authApi.verify2FA({ temp_token: tempToken, code });
    const data = response.data;
    storeTokens(data);
    setUser(data.user);
    scheduleRefresh();
    return data;
  }, [scheduleRefresh]);

  const logout = useCallback(async () => {
    const refreshToken = localStorage.getItem('refresh_token');
    try {
      if (refreshToken) {
        await authApi.logout(refreshToken);
      }
    } catch {
      // Ignore logout API errors — clear local state regardless
    }
    clearSession();
  }, [clearSession]);

  const value: AuthContextValue = {
    user,
    isAuthenticated,
    loading,
    login,
    loginLDAP,
    verify2FA,
    logout,
    refreshSession,
  };

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
};

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
}

export default AuthContext;

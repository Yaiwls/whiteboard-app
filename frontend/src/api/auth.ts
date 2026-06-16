import apiClient from './client';
import type {
  AuthResponse,
  LoginRequest,
  LDAPLoginRequest,
  Login2FARequest,
  RegisterRequest,
  ForgotPasswordRequest,
  ResetPasswordRequest,
  Setup2FAResponse,
  Enable2FAResponse,
  UpdateProfileRequest,
  ChangePasswordRequest,
  UserDTO,
} from '@/types';

export const authApi = {
  register: (data: RegisterRequest) =>
    apiClient.post<AuthResponse>('/auth/register', data),

  login: (data: LoginRequest) =>
    apiClient.post<AuthResponse>('/auth/login', data),

  loginLDAP: (data: LDAPLoginRequest) =>
    apiClient.post<AuthResponse>('/auth/login/ldap', data),

  verify2FA: (data: Login2FARequest) =>
    apiClient.post<AuthResponse>('/auth/login/2fa', data),

  refreshToken: (refresh_token: string) =>
    apiClient.post<AuthResponse>('/auth/refresh', { refresh_token }),

  logout: (refreshToken: string) =>
    apiClient.post('/auth/logout', { refreshToken }),

  forgotPassword: (data: ForgotPasswordRequest) =>
    apiClient.post('/auth/forgot-password', data),

  resetPassword: (data: ResetPasswordRequest) =>
    apiClient.post('/auth/reset-password', data),

  setup2FA: () =>
    apiClient.get<Setup2FAResponse>('/auth/2fa/setup'),

  enable2FA: (code: string) =>
    apiClient.post<Enable2FAResponse>('/auth/2fa/enable', { code }),

  disable2FA: (code: string) =>
    apiClient.post('/auth/2fa/disable', { code }),

  getProfile: () =>
    apiClient.get<UserDTO>('/users/me'),

  updateProfile: (data: UpdateProfileRequest) =>
    apiClient.patch<UserDTO>('/users/me', data),

  changePassword: (data: ChangePasswordRequest) =>
    apiClient.put('/users/me/password', data),
};

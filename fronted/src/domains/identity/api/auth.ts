import { deleteRequest, getRequest, patchRequest, postRequest } from '@/shared/api/request'
import type {
  AuthMenuItem,
  AuthBootstrap,
  AuthUser,
  ChangePasswordRequest,
  ConfirmTotpResponse,
  ConfirmTotpRequest,
  DisableTotpRequest,
  EmailSecurity,
  LoginRequest,
  LoginResponse,
  RecoveryCodesResponse,
  RegenerateRecoveryCodesRequest,
  PermissionResponse,
  RegisterRequest,
  ResetPasswordRequest,
  SendEmailCodeRequest,
  SendEmailCodeResponse,
  SessionItem,
  TotpSecurity,
  TotpSetup,
  TotpSetupRequest,
  UpdateProfileRequest,
  UpdateEmailSecondVerifyRequest,
  UserPreferences,
  VerifyCurrentUserEmailRequest,
  VerifyLoginEmailRequest,
  VerifyLoginRecoveryCodeRequest,
  VerifyLoginTotpRequest,
} from '@/types/auth'

export const login = async (payload: LoginRequest) => {
  return postRequest<LoginResponse>('/auth/login', payload)
}

export const verifyLoginEmail = async (payload: VerifyLoginEmailRequest) => {
  return postRequest<LoginResponse>('/auth/login/verification/email', payload)
}

export const verifyLoginTotp = async (payload: VerifyLoginTotpRequest) => {
  return postRequest<LoginResponse>('/auth/login/verification/totp', payload)
}

export const verifyLoginRecoveryCode = async (payload: VerifyLoginRecoveryCodeRequest) => {
  return postRequest<LoginResponse>('/auth/login/verification/recovery-code', payload)
}

export const sendEmailCode = async (payload: SendEmailCodeRequest) => {
  return postRequest<SendEmailCodeResponse>('/auth/email-codes', payload)
}

export const register = async (payload: RegisterRequest) => {
  return postRequest<AuthUser>('/auth/register', payload)
}

export const forgotPassword = async (email: string) => {
  return postRequest<SendEmailCodeResponse>('/auth/password-reset/email-codes', { email })
}

export const resetPassword = async (payload: ResetPasswordRequest) => {
  return postRequest<{ changed: boolean }>('/auth/password-reset/confirm', payload)
}

export const logout = async () => {
  return postRequest<{ logged_out: boolean }>('/auth/logout')
}

export const getCurrentUser = async () => {
  return getRequest<AuthUser>('/auth/me')
}

export const updateCurrentProfile = async (payload: UpdateProfileRequest) => {
  return patchRequest<AuthUser>('/auth/profile', payload)
}

export const getAuthBootstrap = async () => {
  return getRequest<AuthBootstrap>('/auth/bootstrap')
}

export const getCurrentPermissions = async () => {
  const data = await getRequest<PermissionResponse>('/auth/permissions')
  return data.permissions
}

export const getCurrentMenus = async () => {
  return getRequest<AuthMenuItem[]>('/auth/menus')
}

export const getSessions = async () => {
  return getRequest<SessionItem[]>('/auth/sessions')
}

export const changePassword = async (payload: ChangePasswordRequest) => {
  return postRequest<{ changed: boolean }>('/auth/password/change', payload)
}

export const getEmailSecurity = async () => {
  return getRequest<EmailSecurity>('/auth/security/email-second-verification')
}

export const sendCurrentUserEmailVerifyCode = async () => {
  return postRequest<SendEmailCodeResponse>('/auth/security/email/verification-code')
}

export const verifyCurrentUserEmail = async (payload: VerifyCurrentUserEmailRequest) => {
  return postRequest<EmailSecurity>('/auth/security/email/verification', payload)
}

export const updateEmailSecondVerify = async (payload: UpdateEmailSecondVerifyRequest) => {
  return patchRequest<EmailSecurity>('/auth/security/email-second-verification', payload)
}

export const getTotpSecurity = async () => {
  return getRequest<TotpSecurity>('/auth/security/totp')
}

export const setupTotp = async (payload: TotpSetupRequest) => {
  return postRequest<TotpSetup>('/auth/security/totp/setup', payload)
}

export const confirmTotp = async (payload: ConfirmTotpRequest) => {
  return postRequest<ConfirmTotpResponse>('/auth/security/totp/activation', payload)
}

export const disableTotp = async (payload: DisableTotpRequest) => {
  return postRequest<TotpSecurity>('/auth/security/totp/deactivation', payload)
}

export const regenerateRecoveryCodes = async (payload: RegenerateRecoveryCodesRequest) => {
  return postRequest<RecoveryCodesResponse>('/auth/security/totp/recovery-codes', payload)
}

export const getUserPreferences = async () => {
  return getRequest<UserPreferences>('/auth/preferences')
}

export const updateUserPreferences = async (payload: UserPreferences) => {
  return patchRequest<UserPreferences>('/auth/preferences', payload)
}

export const kickSession = async (sessionID: string) => {
  return deleteRequest<{ revoked: boolean }>(`/auth/sessions/${sessionID}`)
}



export interface AuthUser {
  id: number
  username: string
  email: string
  nickname: string
  roles: string[]
  email_verified: boolean
  email_second_verify: boolean
}

export type SecondVerifyMethod = 'email' | 'recovery_code' | 'totp'

export interface LoginRequest {
  username: string
  password: string
}

export interface SendEmailCodeRequest {
  email: string
  scene: 'change_email' | 'login_verify' | 'register' | 'reset_password'
}

export interface SendEmailCodeResponse {
  sent: boolean
  expires_in: number
  retry_after: number
}

export interface RegisterRequest {
  username: string
  email: string
  email_code: string
  password: string
  nickname: string
}

export interface ResetPasswordRequest {
  email: string
  email_code: string
  password: string
}

export interface VerifyLoginEmailRequest {
  challenge_token: string
  email_code: string
}

export interface VerifyLoginTotpRequest {
  challenge_token: string
  totp_code: string
}

export interface VerifyLoginRecoveryCodeRequest {
  challenge_token: string
  recovery_code: string
}

export interface VerifyCurrentUserEmailRequest {
  email_code: string
}

export interface EmailSecurity {
  email: string
  email_verified: boolean
  email_second_verify: boolean
}

export interface UpdateEmailSecondVerifyRequest {
  enabled: boolean
  current_password: string
}

export interface UpdateProfileRequest {
  nickname: string
  email: string
  email_code?: string
}

export interface TotpSecurity {
  enabled: boolean
  pending_setup: boolean
  account_name: string
  issuer: string
  recovery_codes_remaining: number
}

export interface TotpSetupRequest {
  current_password: string
}

export interface TotpSetup {
  secret: string
  otpauth_url: string
  account_name: string
  issuer: string
}

export interface ConfirmTotpRequest {
  totp_code: string
}

export interface DisableTotpRequest {
  current_password: string
  totp_code: string
}

export interface RegenerateRecoveryCodesRequest {
  current_password: string
  totp_code: string
}

export interface RecoveryCodesResponse {
  codes: string[]
}

export interface ConfirmTotpResponse {
  security: TotpSecurity
  recovery_codes: string[]
}

export interface UserPreferences {
  timezone: 'Asia/Shanghai' | 'UTC'
  list_density: 'comfortable' | 'compact'
  default_home: 'dashboard' | 'files' | 'shared-links' | 'recycle-bin'
}

export interface AuthBootstrap {
  user: AuthUser
  permissions: string[]
  menus: AuthMenuItem[]
  preferences: UserPreferences
}

export interface ChangePasswordRequest {
  old_password: string
  new_password: string
}

export interface LoginResponse {
  requires_second_verify: boolean
  second_verify_method?: SecondVerifyMethod
  challenge_token?: string
  masked_email?: string
  email_code_expires_in?: number
  email_code_retry_after?: number
  token?: string
  user?: AuthUser
}

export interface PermissionResponse {
  permissions: string[]
}

export interface SessionItem {
  id: string
  device_id: string
  user_agent: string
  ip: string
  expires_at: string
  created_at: string
  last_seen_at: string
  revoked_at?: string
  current: boolean
}

export interface AuthMenuItem {
  id: number
  parent_id: number
  name: string
  type: number
  route_name: string
  router_path: string
  component_path: string
  icon: string
  redirect: string
  permission_char: string
  sort: number
  keep_alive: boolean
  children?: AuthMenuItem[]
}



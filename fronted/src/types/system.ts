export interface SystemStatusInfo {
  enabled: boolean
  status: string
  message: string
}

export interface SystemInfoAppInfo {
  name: string
  gin_mode: string
  db_driver: string
  started_at: string
  server_time: string
  uptime_seconds: number
}

export interface SystemInfoRuntimeInfo {
  go_version: string
  goos: string
  goarch: string
  heap_alloc_mb: number
  runtime_system_mb: number
}

export interface SystemInfoHostInfo {
  hostname: string
  platform: string
  platform_version: string
  kernel_version: string
}

export interface SystemInfoResourceInfo {
  num_cpu: number
  cpu_usage_percent: string
  memory_total_mb: number
  memory_available_mb: number
  memory_used_mb: number
}

export interface SystemInfoPayload {
  app: SystemInfoAppInfo
  runtime: SystemInfoRuntimeInfo
  host: SystemInfoHostInfo
  resource: SystemInfoResourceInfo
  database: SystemStatusInfo
  redis: SystemStatusInfo
}

export interface StorageConfigPayload {
  default_driver: string
  default_quota_gb: number
  recycle_retention_days: number
  enable_auto_cleanup: boolean
}

export interface SecurityConfigPayload {
  allow_register: boolean
  allow_password_reset: boolean
  password_min_length: number
  require_uppercase: boolean
  require_lowercase: boolean
  require_digit: boolean
  session_max_devices: number
  session_idle_timeout_minutes: number
  notify_on_new_device_login: boolean
  verification_code_ttl_minutes: number
  email_code_rate_limit_seconds: number
  force_2fa_for_admins: boolean
  require_verified_email_for_login: boolean
  inactive_freeze_days: number
  enable_ip_whitelist: boolean
  ip_whitelist: string[]
  ip_blacklist: string[]
  login_max_failures: number
  login_lock_minutes: number
}

export interface UploadConfigPayload {
  max_file_size_mb: number
  chunk_size_mb: number
  chunk_threshold_mb: number
  enable_resume_upload: boolean
  user_upload_concurrency: number
  allowed_file_types: string[]
  blocked_file_types: string[]
  name_conflict_policy: string
  enable_instant_upload: boolean
  upload_session_ttl_minutes: number
  incomplete_upload_cleanup_hours: number
  batch_upload_file_limit: number
}

export interface SiteDisplayConfigPayload {
  site_name: string
  browser_title: string
  favicon_url: string
  copyright_text: string
  footer_extra_text: string
  login_title: string
  login_subtitle: string
  login_background_url: string
  logo_url: string
  primary_color: string
}

export interface SystemConfigPayload {
  storage: StorageConfigPayload
  security: SecurityConfigPayload
  upload: UploadConfigPayload
  site_display: SiteDisplayConfigPayload
}



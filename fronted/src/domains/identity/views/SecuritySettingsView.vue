<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'

import {
  changePassword,
  confirmTotp,
  disableTotp,
  getEmailSecurity,
  getTotpSecurity,
  regenerateRecoveryCodes,
  sendCurrentUserEmailVerifyCode,
  setupTotp,
  updateEmailSecondVerify,
  verifyCurrentUserEmail,
} from '@/domains/identity/api/auth'
import { isAppRequestError, resolveRequestErrorMessage } from '@/shared/api/error'
import { BIZ_CODE } from '@/shared/constants/biz-code'
import AppScrollbar from '@/shared/components/AppScrollbar.vue'
import PageHeader from '@/shared/components/PageHeader.vue'
import SectionCard from '@/shared/components/SectionCard.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseDialog from '@/shared/components/base/BaseDialog.vue'
import BaseInput from '@/shared/components/base/BaseInput.vue'
import FormField from '@/shared/components/FormField.vue'
import { notification } from '@/shared/utils/feedback'

type PasswordField = 'confirmPassword' | 'currentPassword' | 'newPassword'

const { t } = useI18n()

const submitting = ref(false)
const securityLoading = ref(false)
const emailSecurity = reactive({
  email: '',
  emailVerified: false,
  emailSecondVerify: false,
})
const totpSecurity = reactive({
  accountName: '',
  enabled: false,
  issuer: '',
  pendingSetup: false,
  recoveryCodesRemaining: 0,
})
const emailVerifyDialogOpen = ref(false)
const emailVerifyForm = reactive({
  emailCode: '',
})
const emailVerifySending = ref(false)
const emailVerifySubmitting = ref(false)
const emailVerifyError = ref('')
const emailVerifyCooldown = ref(0)
let emailVerifyCooldownTimer: ReturnType<typeof setInterval> | null = null
const totpSetupDialogOpen = ref(false)
const totpSetupLoading = ref(false)
const totpSetupStep = ref<'password' | 'confirm'>('password')
const totpSetupSecret = ref('')
const totpSetupOtpAuthURL = ref('')
const totpSetupQRCodeDataURL = ref('')
const totpSetupForm = reactive({
  currentPassword: '',
  totpCode: '',
})
const totpSetupError = ref('')
const recoveryCodesDialogOpen = ref(false)
const recoveryCodes = ref<string[]>([])
const totpDisableDialogOpen = ref(false)
const totpDisableLoading = ref(false)
const totpDisableForm = reactive({
  currentPassword: '',
  totpCode: '',
})
const totpDisableError = ref('')
const recoveryCodesDialogSubmitting = ref(false)
const recoveryCodesRegenerateDialogOpen = ref(false)
const recoveryCodesRegenerateLoading = ref(false)
const recoveryCodesRegenerateForm = reactive({
  currentPassword: '',
  totpCode: '',
})
const recoveryCodesRegenerateError = ref('')
const securityForm = reactive({
  currentPassword: '',
})
const securityDialogOpen = ref(false)
const securityTargetEnabled = ref(false)
const form = reactive({
  currentPassword: '',
  newPassword: '',
  confirmPassword: '',
})
const errors = reactive<Record<PasswordField, string>>({
  currentPassword: '',
  newPassword: '',
  confirmPassword: '',
})
const securityError = ref('')
const securityActionTitle = computed(() =>
  securityTargetEnabled.value
    ? t('accountPage.security.dialogEnableEmailSecondVerifyTitle')
    : t('accountPage.security.dialogDisableEmailSecondVerifyTitle'),
)
const emailStatusTone = computed(() => (emailSecurity.emailVerified ? 'is-success' : 'is-warning'))
const loginVerifyTone = computed(() => (emailSecurity.emailSecondVerify ? 'is-success' : 'is-muted'))
const totpStatusTone = computed(() => (totpSecurity.enabled ? 'is-success' : 'is-muted'))
const emailStatusText = computed(() => (emailSecurity.emailVerified ? t('accountPage.security.statusVerified') : t('accountPage.security.statusPending')))
const loginVerifyText = computed(() => (emailSecurity.emailSecondVerify ? t('accountPage.security.statusEnabled') : t('accountPage.security.statusDisabled')))
const totpStatusText = computed(() =>
  totpSecurity.enabled
    ? t('accountPage.security.statusEnabled')
    : totpSecurity.pendingSetup
      ? t('accountPage.security.statusPendingSetup')
      : t('accountPage.security.statusDisabled'),
)

const clearError = (field: PasswordField) => {
  errors[field] = ''
}

const resetErrors = () => {
  errors.currentPassword = ''
  errors.newPassword = ''
  errors.confirmPassword = ''
}

const resetForm = () => {
  form.currentPassword = ''
  form.newPassword = ''
  form.confirmPassword = ''
  resetErrors()
}

const validateForm = () => {
  resetErrors()

  if (form.currentPassword.length === 0) {
    errors.currentPassword = t('accountPage.password.validation.currentPasswordRequired')
    return false
  }

  if (form.currentPassword.length < 6) {
    errors.currentPassword = t('accountPage.password.validation.currentPasswordMin')
    return false
  }

  if (form.currentPassword.length > 72) {
    errors.currentPassword = t('accountPage.password.validation.currentPasswordMax')
    return false
  }

  if (form.newPassword.length === 0) {
    errors.newPassword = t('accountPage.password.validation.newPasswordRequired')
    return false
  }

  if (form.newPassword.length < 6) {
    errors.newPassword = t('accountPage.password.validation.newPasswordMin')
    return false
  }

  if (form.newPassword.length > 72) {
    errors.newPassword = t('accountPage.password.validation.newPasswordMax')
    return false
  }

  if (form.confirmPassword.length === 0) {
    errors.confirmPassword = t('accountPage.password.validation.confirmPasswordRequired')
    return false
  }

  if (form.confirmPassword !== form.newPassword) {
    errors.confirmPassword = t('accountPage.password.validation.passwordMismatch')
    return false
  }

  return true
}

const submit = async () => {
  if (!validateForm()) {
    return
  }

  submitting.value = true

  try {
    await changePassword({
      old_password: form.currentPassword,
      new_password: form.newPassword,
    })
    resetForm()
    notification.success(t('accountPage.password.successTitle'), t('accountPage.password.successDescription'))
  } catch (error) {
    if (isAppRequestError(error)) {
      if (error.code === BIZ_CODE.PASSWORD_MISMATCH) {
        errors.currentPassword = t('accountPage.password.bizError.passwordMismatch')
        return
      }

      if (error.code === BIZ_CODE.INVALID_PARAMS) {
        notification.error(t('accountPage.password.errorTitle'), t('accountPage.password.bizError.invalidParams'))
        return
      }
    }

    notification.error(
      t('accountPage.password.errorTitle'),
      resolveRequestErrorMessage(error, t('accountPage.password.errorTitle')),
    )
  } finally {
    submitting.value = false
  }
}

const loadEmailSecurity = async () => {
  securityLoading.value = true
  try {
    const data = await getEmailSecurity()
    emailSecurity.email = data.email
    emailSecurity.emailVerified = data.email_verified
    emailSecurity.emailSecondVerify = data.email_second_verify
  } finally {
    securityLoading.value = false
  }
}

const loadTotpSecurity = async () => {
  const data = await getTotpSecurity()
  totpSecurity.accountName = data.account_name
  totpSecurity.enabled = data.enabled
  totpSecurity.issuer = data.issuer
  totpSecurity.pendingSetup = data.pending_setup
  totpSecurity.recoveryCodesRemaining = data.recovery_codes_remaining
}

const startEmailVerifyCooldown = (seconds: number) => {
  emailVerifyCooldown.value = Math.max(0, seconds)
  if (emailVerifyCooldownTimer) {
    clearInterval(emailVerifyCooldownTimer)
  }
  if (emailVerifyCooldown.value === 0) {
    return
  }
  // 邮箱验证验证码与其他验证码共用冷却机制，避免重复发信。
  emailVerifyCooldownTimer = setInterval(() => {
    if (emailVerifyCooldown.value <= 1) {
      emailVerifyCooldown.value = 0
      if (emailVerifyCooldownTimer) {
        clearInterval(emailVerifyCooldownTimer)
        emailVerifyCooldownTimer = null
      }
      return
    }
    emailVerifyCooldown.value -= 1
  }, 1000)
}

const openEmailVerifyDialog = () => {
  emailVerifyDialogOpen.value = true
  emailVerifyForm.emailCode = ''
  emailVerifyError.value = ''
}

const closeEmailVerifyDialog = () => {
  if (emailVerifySending.value || emailVerifySubmitting.value) {
    return
  }
  emailVerifyDialogOpen.value = false
  emailVerifyForm.emailCode = ''
  emailVerifyError.value = ''
}

const sendEmailVerifyCode = async () => {
  if (emailVerifyCooldown.value > 0) {
    notification.info(t('accountPage.security.pleaseRetryLater'), t('accountPage.security.resendAfter', { count: emailVerifyCooldown.value }))
    return
  }
  emailVerifySending.value = true
  try {
    const data = await sendCurrentUserEmailVerifyCode()
    startEmailVerifyCooldown(data.retry_after)
    if (data.sent) {
      notification.success(
        t('accountPage.security.emailCodeSentTitle'),
        t('accountPage.security.emailCodeSentDescription', { count: data.expires_in }),
      )
      return
    }
    notification.info(t('accountPage.security.sendingTooFrequent'), t('accountPage.security.resendAfter', { count: data.retry_after }))
  } catch (error) {
    notification.error(t('accountPage.security.generateFailed'), resolveRequestErrorMessage(error, t('accountPage.security.sendEmailCodeFailed')))
  } finally {
    emailVerifySending.value = false
  }
}

const submitEmailVerify = async () => {
  emailVerifyError.value = ''
  if (emailVerifyForm.emailCode.trim().length !== 6) {
    emailVerifyError.value = t('accountPage.security.enterEmailCode')
    return
  }
  emailVerifySubmitting.value = true
  try {
    const data = await verifyCurrentUserEmail({
      email_code: emailVerifyForm.emailCode.trim(),
    })
    emailSecurity.email = data.email
    emailSecurity.emailVerified = data.email_verified
    emailSecurity.emailSecondVerify = data.email_second_verify
    emailVerifyDialogOpen.value = false
    emailVerifyForm.emailCode = ''
    notification.success(t('accountPage.security.emailVerifiedTitle'), t('accountPage.security.emailVerifiedDescription'))
  } catch (error) {
    if (isAppRequestError(error) && (error.code === BIZ_CODE.EMAIL_CODE_INVALID || error.code === BIZ_CODE.EMAIL_CODE_EXPIRED)) {
      emailVerifyError.value = t('accountPage.security.invalidEmailCode')
      return
    }
    notification.error(t('accountPage.security.verifyFailed'), resolveRequestErrorMessage(error, t('accountPage.security.verifyEmailFailed')))
  } finally {
    emailVerifySubmitting.value = false
  }
}

const openSecurityDialog = (enabled: boolean) => {
  if (enabled && !emailSecurity.emailVerified) {
    notification.error(t('accountPage.security.cannotEnableEmailSecondVerify'), t('accountPage.security.emailNotVerifiedFirst'))
    return
  }
  securityTargetEnabled.value = enabled
  securityForm.currentPassword = ''
  securityError.value = ''
  securityDialogOpen.value = true
}

const closeSecurityDialog = () => {
  if (securityLoading.value) {
    return
  }
  securityDialogOpen.value = false
  securityForm.currentPassword = ''
  securityError.value = ''
}

const toggleEmailSecondVerify = async () => {
  securityError.value = ''
  if (securityForm.currentPassword.length < 6) {
    securityError.value = t('accountPage.security.enterCurrentPasswordToUpdate')
    return
  }
  securityLoading.value = true
  try {
    const data = await updateEmailSecondVerify({
      enabled: securityTargetEnabled.value,
      current_password: securityForm.currentPassword,
    })
    emailSecurity.email = data.email
    emailSecurity.emailVerified = data.email_verified
    emailSecurity.emailSecondVerify = data.email_second_verify
    securityForm.currentPassword = ''
    securityDialogOpen.value = false
    notification.success(
      t('accountPage.security.securityUpdatedTitle'),
      securityTargetEnabled.value
        ? t('accountPage.security.emailSecondVerifyEnabledSuccess')
        : t('accountPage.security.emailSecondVerifyDisabledSuccess'),
    )
  } catch (error) {
    if (isAppRequestError(error) && error.code === BIZ_CODE.PASSWORD_MISMATCH) {
      securityError.value = t('accountPage.security.currentPasswordIncorrect')
      return
    }
    if (isAppRequestError(error) && error.code === BIZ_CODE.EMAIL_NOT_VERIFIED) {
      securityDialogOpen.value = false
      notification.error(t('accountPage.security.cannotEnableEmailSecondVerify'), t('accountPage.security.emailNotVerifiedFirst'))
      return
    }
    notification.error(t('accountPage.security.updateFailed'), resolveRequestErrorMessage(error, t('accountPage.security.updateSecurityFailed')))
  } finally {
    securityLoading.value = false
  }
}

const resetTotpSetupState = () => {
  totpSetupStep.value = 'password'
  totpSetupSecret.value = ''
  totpSetupOtpAuthURL.value = ''
  totpSetupQRCodeDataURL.value = ''
  totpSetupForm.currentPassword = ''
  totpSetupForm.totpCode = ''
  totpSetupError.value = ''
}

const openTotpSetupDialog = () => {
  resetTotpSetupState()
  totpSetupDialogOpen.value = true
}

const closeTotpSetupDialog = () => {
  if (totpSetupLoading.value) {
    return
  }
  totpSetupDialogOpen.value = false
  resetTotpSetupState()
}

const beginTotpSetup = async () => {
  totpSetupError.value = ''
  if (totpSetupForm.currentPassword.length < 6) {
    totpSetupError.value = t('accountPage.security.enterCurrentPasswordToSetupTotp')
    return
  }
  totpSetupLoading.value = true
  try {
    const data = await setupTotp({
      current_password: totpSetupForm.currentPassword,
    })
    totpSetupSecret.value = data.secret
    totpSetupOtpAuthURL.value = data.otpauth_url
    // 二维码在前端本地生成，避免后端承担纯展示资源的职责。
    totpSetupQRCodeDataURL.value = await QRCode.toDataURL(data.otpauth_url, {
      errorCorrectionLevel: 'M',
      margin: 1,
      width: 256,
    })
    totpSetupForm.totpCode = ''
    totpSetupStep.value = 'confirm'
    await loadTotpSecurity()
    notification.success(t('accountPage.security.totpSecretGeneratedTitle'), t('accountPage.security.totpSecretGeneratedDescription'))
  } catch (error) {
    if (isAppRequestError(error) && error.code === BIZ_CODE.PASSWORD_MISMATCH) {
      totpSetupError.value = t('accountPage.security.currentPasswordIncorrect')
      return
    }
    if (isAppRequestError(error) && error.code === BIZ_CODE.EMAIL_NOT_VERIFIED) {
      totpSetupDialogOpen.value = false
      notification.error(t('accountPage.security.cannotEnableTotp'), t('accountPage.security.verifyEmailBeforeTotp'))
      return
    }
    if (isAppRequestError(error) && error.code === BIZ_CODE.TOTP_ALREADY_ENABLED) {
      totpSetupDialogOpen.value = false
      notification.info(t('accountPage.security.totpAlreadyEnabledTitle'), t('accountPage.security.totpAlreadyEnabledDescription'))
      await loadTotpSecurity()
      return
    }
    notification.error(t('accountPage.security.generateFailed'), resolveRequestErrorMessage(error, t('accountPage.security.generateTotpSecretFailed')))
  } finally {
    totpSetupLoading.value = false
  }
}

const confirmTotpSetupAction = async () => {
  totpSetupError.value = ''
  if (totpSetupForm.totpCode.trim().length !== 6) {
    totpSetupError.value = t('accountPage.security.enterTotpCode')
    return
  }
  totpSetupLoading.value = true
  try {
    const data = await confirmTotp({
      totp_code: totpSetupForm.totpCode.trim(),
    })
    applyTotpSecurity(data.security)
    recoveryCodes.value = data.recovery_codes
    totpSetupDialogOpen.value = false
    recoveryCodesDialogOpen.value = true
    resetTotpSetupState()
    notification.success(
      t('accountPage.security.totpEnabledTitle'),
      t('accountPage.security.totpEnabledSuccessDescription'),
    )
  } catch (error) {
    if (isAppRequestError(error) && (error.code === BIZ_CODE.TOTP_CODE_INVALID || error.code === BIZ_CODE.TOTP_NOT_SETUP)) {
      totpSetupError.value = t('accountPage.security.invalidTotpCodeOrSecret')
      return
    }
    notification.error(t('accountPage.security.enableFailed'), resolveRequestErrorMessage(error, t('accountPage.security.enableTotpFailed')))
  } finally {
    totpSetupLoading.value = false
  }
}

const copyTotpSecret = async () => {
  if (!totpSetupSecret.value) {
    return
  }
  try {
    await navigator.clipboard.writeText(totpSetupSecret.value)
    notification.success(t('accountPage.security.secretCopiedTitle'), t('accountPage.security.secretCopiedDescription'))
  } catch {
    notification.error(t('accountPage.security.copyFailed'), t('accountPage.security.copySecretFallback'))
  }
}

const openTotpDisableDialog = () => {
  totpDisableForm.currentPassword = ''
  totpDisableForm.totpCode = ''
  totpDisableError.value = ''
  totpDisableDialogOpen.value = true
}

const closeTotpDisableDialog = () => {
  if (totpDisableLoading.value) {
    return
  }
  totpDisableDialogOpen.value = false
  totpDisableForm.currentPassword = ''
  totpDisableForm.totpCode = ''
  totpDisableError.value = ''
}

const disableTotpAction = async () => {
  totpDisableError.value = ''
  if (totpDisableForm.currentPassword.length < 6) {
    totpDisableError.value = t('accountPage.security.enterCurrentPassword')
    return
  }
  if (totpDisableForm.totpCode.trim().length !== 6) {
    totpDisableError.value = t('accountPage.security.enterTotpCode')
    return
  }
  totpDisableLoading.value = true
  try {
    const data = await disableTotp({
      current_password: totpDisableForm.currentPassword,
      totp_code: totpDisableForm.totpCode.trim(),
    })
    applyTotpSecurity(data)
    closeTotpDisableDialog()
    notification.success(t('accountPage.security.disableTotpTitle'), t('accountPage.security.disableTotpDescription'))
  } catch (error) {
    if (isAppRequestError(error) && error.code === BIZ_CODE.PASSWORD_MISMATCH) {
      totpDisableError.value = t('accountPage.security.currentPasswordIncorrect')
      return
    }
    if (isAppRequestError(error) && (error.code === BIZ_CODE.TOTP_CODE_INVALID || error.code === BIZ_CODE.TOTP_NOT_SETUP)) {
      totpDisableError.value = t('accountPage.security.invalidTotpCodeOrNotSetup')
      return
    }
    notification.error(t('accountPage.security.disableFailed'), resolveRequestErrorMessage(error, t('accountPage.security.disableTotpFailed')))
  } finally {
    totpDisableLoading.value = false
  }
}

const applyTotpSecurity = (data: {
  account_name: string
  enabled: boolean
  issuer: string
  pending_setup: boolean
  recovery_codes_remaining: number
}) => {
  totpSecurity.accountName = data.account_name
  totpSecurity.enabled = data.enabled
  totpSecurity.issuer = data.issuer
  totpSecurity.pendingSetup = data.pending_setup
  totpSecurity.recoveryCodesRemaining = data.recovery_codes_remaining
}

const closeRecoveryCodesDialog = () => {
  if (recoveryCodesDialogSubmitting.value) {
    return
  }
  recoveryCodesDialogOpen.value = false
}

const copyRecoveryCodes = async () => {
  if (recoveryCodes.value.length === 0) {
    return
  }
  try {
    await navigator.clipboard.writeText(recoveryCodes.value.join('\n'))
    notification.success(t('accountPage.security.recoveryCodesCopiedTitle'), t('accountPage.security.recoveryCodesCopiedDescription'))
  } catch {
    notification.error(t('accountPage.security.copyFailed'), t('accountPage.security.copyRecoveryCodesFallback'))
  }
}

const acknowledgeRecoveryCodes = () => {
  recoveryCodesDialogSubmitting.value = true
  // 恢复码只在展示阶段保留明文，关闭后仅保留剩余数量。
  recoveryCodes.value = []
  recoveryCodesDialogOpen.value = false
  recoveryCodesDialogSubmitting.value = false
}

const openRecoveryCodesRegenerateDialog = () => {
  recoveryCodesRegenerateForm.currentPassword = ''
  recoveryCodesRegenerateForm.totpCode = ''
  recoveryCodesRegenerateError.value = ''
  recoveryCodesRegenerateDialogOpen.value = true
}

const closeRecoveryCodesRegenerateDialog = () => {
  if (recoveryCodesRegenerateLoading.value) {
    return
  }
  recoveryCodesRegenerateDialogOpen.value = false
  recoveryCodesRegenerateForm.currentPassword = ''
  recoveryCodesRegenerateForm.totpCode = ''
  recoveryCodesRegenerateError.value = ''
}

const regenerateRecoveryCodesAction = async () => {
  recoveryCodesRegenerateError.value = ''
  if (recoveryCodesRegenerateForm.currentPassword.length < 6) {
    recoveryCodesRegenerateError.value = t('accountPage.security.enterCurrentPassword')
    return
  }
  if (recoveryCodesRegenerateForm.totpCode.trim().length !== 6) {
    recoveryCodesRegenerateError.value = t('accountPage.security.enterTotpCode')
    return
  }
  recoveryCodesRegenerateLoading.value = true
  try {
    const data = await regenerateRecoveryCodes({
      current_password: recoveryCodesRegenerateForm.currentPassword,
      totp_code: recoveryCodesRegenerateForm.totpCode.trim(),
    })
    recoveryCodes.value = data.codes
    totpSecurity.recoveryCodesRemaining = data.codes.length
    recoveryCodesRegenerateDialogOpen.value = false
    recoveryCodesDialogOpen.value = true
    notification.success(t('accountPage.security.recoveryCodesUpdatedTitle'), t('accountPage.security.recoveryCodesUpdatedDescription'))
  } catch (error) {
    if (isAppRequestError(error) && error.code === BIZ_CODE.PASSWORD_MISMATCH) {
      recoveryCodesRegenerateError.value = t('accountPage.security.currentPasswordIncorrect')
      return
    }
    if (isAppRequestError(error) && (error.code === BIZ_CODE.TOTP_CODE_INVALID || error.code === BIZ_CODE.TOTP_NOT_SETUP)) {
      recoveryCodesRegenerateError.value = t('accountPage.security.invalidTotpCodeOrNotSetup')
      return
    }
    notification.error(t('accountPage.security.regenerateFailed'), resolveRequestErrorMessage(error, t('accountPage.security.regenerateRecoveryCodesFailed')))
  } finally {
    recoveryCodesRegenerateLoading.value = false
  }
}

onMounted(() => {
  void Promise.all([loadEmailSecurity(), loadTotpSecurity()])
})

onBeforeUnmount(() => {
  if (emailVerifyCooldownTimer) {
    clearInterval(emailVerifyCooldownTimer)
  }
})
</script>

<template>
  <div class="page-content">
    <PageHeader :description="t('page.account.description')" :title="t('route.settingsSecurity')" />

    <AppScrollbar axis="y" class="page-content__scrollbar">
      <SectionCard class="security-shell">
        <section class="security-section">
          <div class="security-overview">
            <div class="security-overview__heading">
              <h2 class="security-overview__title">{{ t('accountPage.security.overviewTitle') }}</h2>
              <p class="security-overview__description">{{ t('accountPage.security.overviewDescription') }}</p>
            </div>
            <div class="security-overview__grid">
              <article class="security-summary-card">
                <span class="security-summary-card__label">{{ t('accountPage.security.currentEmail') }}</span>
                <strong class="security-summary-card__value">{{ emailSecurity.email || t('accountPage.security.noEmail') }}</strong>
                <span class="security-summary-card__meta" :class="emailStatusTone">{{ emailStatusText }}</span>
              </article>
              <article class="security-summary-card">
                <span class="security-summary-card__label">{{ t('accountPage.security.emailSecondVerify') }}</span>
                <strong class="security-summary-card__value">{{ loginVerifyText }}</strong>
                <span class="security-summary-card__meta" :class="loginVerifyTone">
                  {{
                    emailSecurity.emailSecondVerify
                      ? t('accountPage.security.emailSecondVerifyEnabledDescription')
                      : t('accountPage.security.emailSecondVerifyDisabledDescription')
                  }}
                </span>
              </article>
              <article class="security-summary-card">
                <span class="security-summary-card__label">{{ t('accountPage.security.totp') }}</span>
                <strong class="security-summary-card__value">{{ totpStatusText }}</strong>
                <span class="security-summary-card__meta" :class="totpStatusTone">
                  {{
                    totpSecurity.enabled
                      ? t('accountPage.security.totpEnabledDescription', { count: totpSecurity.recoveryCodesRemaining })
                      : t('accountPage.security.totpDisabledDescription')
                  }}
                </span>
              </article>
            </div>
          </div>
        </section>

        <section class="security-section">
          <div class="security-block">
            <div class="security-block__copy">
              <h2 class="security-block__title">{{ t('accountPage.security.emailVerify') }}</h2>
              <p class="security-block__description">
                {{ t('accountPage.security.emailVerifyDescription', { status: emailStatusText }) }}
              </p>
            </div>
            <div class="security-block__actions">
              <BaseButton v-if="!emailSecurity.emailVerified" type="primary" @click="openEmailVerifyDialog">{{ t('accountPage.security.verifyEmail') }}</BaseButton>
              <BaseButton v-else disabled type="default">{{ t('accountPage.security.emailVerifiedButton') }}</BaseButton>
            </div>
          </div>
        </section>

        <section class="security-section">
          <div class="security-block">
            <div class="security-block__copy">
              <h2 class="security-block__title">{{ t('accountPage.security.loginProtection') }}</h2>
              <p class="security-block__description">
                {{ emailSecurity.emailSecondVerify ? t('accountPage.security.loginProtectionEnabled') : t('accountPage.security.loginProtectionDisabled') }}
                {{ t('accountPage.security.loginProtectionDescription') }}
              </p>
              <p v-if="!emailSecurity.emailVerified" class="security-block__hint">{{ t('accountPage.security.loginProtectionHint') }}</p>
            </div>
            <div class="security-block__actions">
              <BaseButton
                :disabled="!emailSecurity.emailVerified && !emailSecurity.emailSecondVerify"
                :loading="securityLoading"
                :type="emailSecurity.emailSecondVerify ? 'default' : 'primary'"
                @click="openSecurityDialog(!emailSecurity.emailSecondVerify)"
              >
                {{ emailSecurity.emailSecondVerify ? t('accountPage.security.disableEmailSecondVerify') : t('accountPage.security.enableEmailSecondVerify') }}
              </BaseButton>
            </div>
          </div>
        </section>

        <section class="security-section">
          <div class="security-block">
            <div class="security-block__copy">
              <h2 class="security-block__title">{{ t('accountPage.security.totp') }}</h2>
              <p class="security-block__description">
                {{ t('accountPage.security.totpDescription') }}
              </p>
              <p class="security-block__hint">
                {{ t('accountPage.security.totpHint', { status: totpStatusText }) }}
                <template v-if="totpSecurity.enabled">{{ t('accountPage.security.recoveryCodesRemaining', { count: totpSecurity.recoveryCodesRemaining }) }}</template>
              </p>
            </div>
            <div class="security-block__actions">
              <BaseButton v-if="!totpSecurity.enabled" type="primary" @click="openTotpSetupDialog">
                {{ totpSecurity.pendingSetup ? t('accountPage.security.continueSetupTotp') : t('accountPage.security.enableTotp') }}
              </BaseButton>
              <template v-else>
                <BaseButton type="default" @click="openRecoveryCodesRegenerateDialog">{{ t('accountPage.security.regenerateRecoveryCodes') }}</BaseButton>
                <BaseButton type="default" @click="openTotpDisableDialog">{{ t('accountPage.security.disableTotp') }}</BaseButton>
              </template>
            </div>
          </div>
        </section>

        <section class="security-section">
          <form class="security-form" @submit.prevent="submit">
            <div class="security-form__heading">
              <h2 class="security-block__title">{{ t('accountPage.security.changePasswordTitle') }}</h2>
              <p class="security-block__description">{{ t('accountPage.security.changePasswordDescription') }}</p>
            </div>
            <FormField :error="errors.currentPassword" :label="t('accountPage.password.currentPassword')">
              <BaseInput
                v-model="form.currentPassword"
                autocomplete="current-password"
                :invalid="Boolean(errors.currentPassword)"
                :max-length="72"
                :placeholder="t('accountPage.password.placeholders.currentPassword')"
                type="password"
                @input="clearError('currentPassword')"
              />
            </FormField>

            <FormField :error="errors.newPassword" :label="t('accountPage.password.newPassword')">
              <BaseInput
                v-model="form.newPassword"
                autocomplete="new-password"
                :invalid="Boolean(errors.newPassword)"
                :max-length="72"
                :placeholder="t('accountPage.password.placeholders.newPassword')"
                type="password"
                @input="clearError('newPassword')"
              />
            </FormField>

            <FormField :error="errors.confirmPassword" :label="t('accountPage.password.confirmPassword')">
              <BaseInput
                v-model="form.confirmPassword"
                autocomplete="new-password"
                :invalid="Boolean(errors.confirmPassword)"
                :max-length="72"
                :placeholder="t('accountPage.password.placeholders.confirmPassword')"
                type="password"
                @input="clearError('confirmPassword')"
              />
            </FormField>

            <div class="security-form__actions">
              <BaseButton type="default" @click="resetForm">{{ t('common.reset') }}</BaseButton>
              <BaseButton :loading="submitting" native-type="submit" type="primary">
                {{ t('accountPage.password.submit') }}
              </BaseButton>
            </div>
          </form>
        </section>
      </SectionCard>
    </AppScrollbar>

    <BaseDialog v-model:open="securityDialogOpen" :title="securityActionTitle">
      <div class="security-dialog">
        <p class="security-dialog__description">
          {{
            securityTargetEnabled
              ? t('accountPage.security.dialogEnableEmailSecondVerifyDescription')
              : t('accountPage.security.dialogDisableEmailSecondVerifyDescription')
          }}
        </p>
        <FormField :error="securityError" :label="t('accountPage.security.currentPasswordLabel')">
          <BaseInput
            v-model="securityForm.currentPassword"
            autocomplete="current-password"
            :invalid="Boolean(securityError)"
            :max-length="72"
            :placeholder="t('accountPage.security.currentPasswordConfirmPlaceholder')"
            type="password"
            @input="securityError = ''"
          />
        </FormField>
      </div>
      <template #footer>
        <div class="security-dialog__footer">
          <BaseButton :disabled="securityLoading" type="default" @click="closeSecurityDialog">{{ t('common.cancel') }}</BaseButton>
          <BaseButton :loading="securityLoading" type="primary" @click="toggleEmailSecondVerify">
            {{ securityTargetEnabled ? t('accountPage.security.confirmEnable') : t('accountPage.security.confirmDisable') }}
          </BaseButton>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog v-model:open="emailVerifyDialogOpen" :title="t('accountPage.security.verifyEmailDialogTitle')">
      <div class="security-dialog">
        <p class="security-dialog__description">{{ t('accountPage.security.verifyEmailDialogDescription') }}</p>
        <FormField :error="emailVerifyError" :label="t('accountPage.security.emailCodeLabel')">
          <div class="security-dialog__code-row">
            <BaseInput
              v-model="emailVerifyForm.emailCode"
              :invalid="Boolean(emailVerifyError)"
              :max-length="6"
              :placeholder="t('accountPage.security.emailCodePlaceholder')"
              @input="emailVerifyError = ''"
            />
            <BaseButton :disabled="emailVerifyCooldown > 0" :loading="emailVerifySending" type="default" @click="sendEmailVerifyCode">
              {{ emailVerifyCooldown > 0 ? t('accountPage.security.resendAfter', { count: emailVerifyCooldown }) : t('accountPage.security.sendEmailCode') }}
            </BaseButton>
          </div>
        </FormField>
      </div>
      <template #footer>
        <div class="security-dialog__footer">
          <BaseButton :disabled="emailVerifySending || emailVerifySubmitting" type="default" @click="closeEmailVerifyDialog">{{ t('common.cancel') }}</BaseButton>
          <BaseButton :loading="emailVerifySubmitting" type="primary" @click="submitEmailVerify">{{ t('accountPage.security.confirmVerify') }}</BaseButton>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog
      v-model:open="totpSetupDialogOpen"
      :title="totpSetupStep === 'password' ? t('accountPage.security.setupTotpDialogTitle') : t('accountPage.security.confirmTotpDialogTitle')"
    >
      <div class="security-dialog">
        <template v-if="totpSetupStep === 'password'">
          <p class="security-dialog__description">{{ t('accountPage.security.setupTotpDialogDescription') }}</p>
          <FormField :error="totpSetupError" :label="t('accountPage.security.currentPasswordLabel')">
            <BaseInput
              v-model="totpSetupForm.currentPassword"
              autocomplete="current-password"
              :invalid="Boolean(totpSetupError)"
              :max-length="72"
              :placeholder="t('accountPage.security.currentPasswordActionPlaceholder')"
              type="password"
              @input="totpSetupError = ''"
            />
          </FormField>
        </template>

        <template v-else>
          <p class="security-dialog__description">
            {{ t('accountPage.security.confirmTotpDialogDescription') }}
          </p>
          <div v-if="totpSetupQRCodeDataURL" class="security-qr-block">
            <img :src="totpSetupQRCodeDataURL" alt="TOTP QR Code" class="security-qr-block__image" />
            <p class="security-qr-block__hint">{{ t('accountPage.security.qrHint') }}</p>
          </div>
          <div class="security-code-block">
            <strong>{{ t('accountPage.security.manualSecret') }}</strong>
            <code>{{ totpSetupSecret }}</code>
            <p>{{ totpSecurity.issuer || 'cowdisk-go' }} / {{ totpSecurity.accountName || emailSecurity.email }}</p>
            <p class="security-code-block__uri">{{ totpSetupOtpAuthURL }}</p>
          </div>
          <div class="security-dialog__footer security-dialog__footer--inline">
            <BaseButton type="default" @click="copyTotpSecret">{{ t('accountPage.security.copySecret') }}</BaseButton>
          </div>
          <FormField :error="totpSetupError" :label="t('accountPage.security.totpCodeLabel')">
            <BaseInput
              v-model="totpSetupForm.totpCode"
              :invalid="Boolean(totpSetupError)"
              :max-length="6"
              :placeholder="t('accountPage.security.enterTotpCode')"
              @input="totpSetupError = ''"
            />
          </FormField>
        </template>
      </div>
      <template #footer>
        <div class="security-dialog__footer">
          <BaseButton :disabled="totpSetupLoading" type="default" @click="closeTotpSetupDialog">{{ t('common.cancel') }}</BaseButton>
          <BaseButton
            :loading="totpSetupLoading"
            type="primary"
            @click="totpSetupStep === 'password' ? beginTotpSetup() : confirmTotpSetupAction()"
          >
            {{ totpSetupStep === 'password' ? t('accountPage.security.generateSecret') : t('accountPage.security.confirmEnableTotp') }}
          </BaseButton>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog v-model:open="totpDisableDialogOpen" :title="t('accountPage.security.disableTotpDialogTitle')">
      <div class="security-dialog">
        <p class="security-dialog__description">{{ t('accountPage.security.disableTotpDialogDescription') }}</p>
        <FormField :error="totpDisableError" :label="t('accountPage.security.currentPasswordLabel')">
          <BaseInput
            v-model="totpDisableForm.currentPassword"
            autocomplete="current-password"
            :invalid="Boolean(totpDisableError)"
            :max-length="72"
            :placeholder="t('accountPage.security.enterCurrentPassword')"
            type="password"
            @input="totpDisableError = ''"
          />
        </FormField>
        <FormField :error="totpDisableError" :label="t('accountPage.security.totpCodeLabel')">
          <BaseInput
            v-model="totpDisableForm.totpCode"
            :invalid="Boolean(totpDisableError)"
            :max-length="6"
            :placeholder="t('accountPage.security.enterTotpCode')"
            @input="totpDisableError = ''"
          />
        </FormField>
      </div>
      <template #footer>
        <div class="security-dialog__footer">
          <BaseButton :disabled="totpDisableLoading" type="default" @click="closeTotpDisableDialog">{{ t('common.cancel') }}</BaseButton>
          <BaseButton :loading="totpDisableLoading" type="primary" @click="disableTotpAction">{{ t('accountPage.security.confirmClose') }}</BaseButton>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog v-model:open="recoveryCodesDialogOpen" :title="t('accountPage.security.recoveryCodesDialogTitle')">
      <div class="security-dialog">
        <p class="security-dialog__description">
          {{ t('accountPage.security.recoveryCodesDialogDescription') }}
        </p>
        <div class="recovery-codes">
          <code v-for="code in recoveryCodes" :key="code" class="recovery-codes__item">{{ code }}</code>
        </div>
        <div class="security-dialog__footer security-dialog__footer--inline">
          <BaseButton type="default" @click="copyRecoveryCodes">{{ t('accountPage.security.copyRecoveryCodes') }}</BaseButton>
        </div>
      </div>
      <template #footer>
        <div class="security-dialog__footer">
          <BaseButton :disabled="recoveryCodesDialogSubmitting" type="primary" @click="acknowledgeRecoveryCodes">
            {{ t('accountPage.security.recoveryCodesSaved') }}
          </BaseButton>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog v-model:open="recoveryCodesRegenerateDialogOpen" :title="t('accountPage.security.regenerateRecoveryCodesDialogTitle')">
      <div class="security-dialog">
        <p class="security-dialog__description">
          {{ t('accountPage.security.regenerateRecoveryCodesDialogDescription') }}
        </p>
        <FormField :error="recoveryCodesRegenerateError" :label="t('accountPage.security.currentPasswordLabel')">
          <BaseInput
            v-model="recoveryCodesRegenerateForm.currentPassword"
            autocomplete="current-password"
            :invalid="Boolean(recoveryCodesRegenerateError)"
            :max-length="72"
            :placeholder="t('accountPage.security.enterCurrentPassword')"
            type="password"
            @input="recoveryCodesRegenerateError = ''"
          />
        </FormField>
        <FormField :error="recoveryCodesRegenerateError" :label="t('accountPage.security.totpCodeLabel')">
          <BaseInput
            v-model="recoveryCodesRegenerateForm.totpCode"
            :invalid="Boolean(recoveryCodesRegenerateError)"
            :max-length="6"
            :placeholder="t('accountPage.security.enterTotpCode')"
            @input="recoveryCodesRegenerateError = ''"
          />
        </FormField>
      </div>
      <template #footer>
        <div class="security-dialog__footer">
          <BaseButton :disabled="recoveryCodesRegenerateLoading" type="default" @click="closeRecoveryCodesRegenerateDialog">{{ t('common.cancel') }}</BaseButton>
          <BaseButton :loading="recoveryCodesRegenerateLoading" type="primary" @click="regenerateRecoveryCodesAction">{{ t('accountPage.security.confirmReset') }}</BaseButton>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>

<style scoped>
.page-content {
  display: flex;
  flex-direction: column;
  gap: 24px;
  height: 100%;
  min-height: 0;
  overflow: hidden;
}

.page-content__scrollbar {
  flex: 1;
  min-height: 0;
}

.security-shell {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.security-section {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.security-section + .security-section {
  margin-top: 26px;
  padding-top: 26px;
  border-top: 1px solid color-mix(in srgb, var(--color-border) 78%, transparent);
}

.security-overview {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.security-overview__heading {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.security-overview__title,
.security-block__title {
  font-size: 18px;
  font-weight: 700;
}

.security-overview__description,
.security-block__description {
  color: var(--color-text-muted);
  line-height: 1.7;
}

.security-overview__grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.security-summary-card {
  min-height: 136px;
  padding: 18px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: linear-gradient(180deg, var(--color-card-gradient-start) 0%, var(--color-card-gradient-end) 100%);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 10px;
}

.security-summary-card__label {
  color: var(--color-text-muted);
  font-size: 13px;
}

.security-summary-card__value {
  font-size: 18px;
  font-weight: 700;
  color: var(--color-text);
  word-break: break-word;
}

.security-summary-card__meta {
  width: fit-content;
  max-width: 100%;
  padding: 6px 10px;
  border-radius: 999px;
  font-size: 12px;
  line-height: 1.5;
}

.security-summary-card__meta.is-success {
  background: color-mix(in srgb, var(--color-success) 12%, transparent);
  color: var(--color-success);
}

.security-summary-card__meta.is-warning {
  background: color-mix(in srgb, var(--color-warning) 14%, transparent);
  color: color-mix(in srgb, var(--color-warning) 82%, var(--color-text) 18%);
}

.security-summary-card__meta.is-muted {
  background: var(--color-fill-soft);
  color: var(--color-text-muted);
}

.security-block {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.security-block__copy {
  max-width: 720px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.security-block__actions {
  flex: 0 0 auto;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
}

.security-block__hint {
  color: var(--color-text-muted);
  font-size: 13px;
  line-height: 1.6;
}

.security-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.security-form__heading {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.security-dialog {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.security-dialog__description {
  color: var(--color-text-muted);
  line-height: 1.7;
}

.security-dialog__code-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 12px;
}

.security-dialog__footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

.security-dialog__footer--inline {
  justify-content: flex-start;
}

.security-code-block {
  padding: 16px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface-soft);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.security-qr-block {
  padding: 16px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface-soft);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}

.security-qr-block__image {
  width: 192px;
  height: 192px;
  border-radius: 16px;
  background: #fff;
}

.security-qr-block__hint {
  margin: 0;
  color: var(--color-text-muted);
  font-size: 13px;
}

.recovery-codes {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.recovery-codes__item {
  padding: 12px 14px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface-soft);
  font-family: 'Courier New', monospace;
  font-size: 14px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-align: center;
}

.security-code-block strong {
  font-size: 13px;
  color: var(--color-text-muted);
}

.security-code-block code {
  font-family: 'Courier New', monospace;
  font-size: 14px;
  font-weight: 700;
  letter-spacing: 0.08em;
  word-break: break-all;
}

.security-code-block p {
  margin: 0;
  color: var(--color-text-muted);
  font-size: 13px;
  line-height: 1.6;
}

.security-code-block__uri {
  word-break: break-all;
}

.security-form__actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

@media (max-width: 768px) {
  .security-overview__grid {
    grid-template-columns: 1fr;
  }

  .security-block {
    flex-direction: column;
  }

  .security-block__actions {
    width: 100%;
    align-items: stretch;
  }

  .security-form__actions {
    flex-direction: column-reverse;
  }

  .recovery-codes {
    grid-template-columns: 1fr;
  }
}
</style>



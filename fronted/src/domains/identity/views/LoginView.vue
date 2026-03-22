<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { isAppRequestError, resolveRequestErrorMessage } from '@/shared/api/error'
import { BIZ_CODE } from '@/shared/constants/biz-code'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseInput from '@/shared/components/base/BaseInput.vue'
import FormField from '@/shared/components/FormField.vue'
import { useAuthStore } from '@/domains/identity/stores/auth'
import { setLocale } from '@/i18n'
import { notification } from '@/shared/utils/feedback'
import type { SecondVerifyMethod } from '@/types/auth'

const router = useRouter()
const authStore = useAuthStore()
const { locale, t } = useI18n()
const isZhCN = computed(() => locale.value === 'zh-CN')

const submitting = ref(false)
const form = reactive({
  emailCode: '',
  recoveryCode: '',
  username: '',
  password: '',
})
const fieldErrors = reactive({
  emailCode: '',
  password: '',
  recoveryCode: '',
  username: '',
})
const loginChallenge = reactive({
  challengeToken: '',
  maskedEmail: '',
  method: '' as '' | SecondVerifyMethod,
})
const verifyingSecondFactor = computed(() => loginChallenge.challengeToken.length > 0)
const verifyingRecoveryCode = computed(() => loginChallenge.method === 'recovery_code')
const verifyingTotp = computed(() => loginChallenge.method === 'totp')
const verifyCodeDigits = ref<string[]>(Array.from({ length: 6 }, () => ''))
const verifyCodeInputRefs = ref<Array<HTMLInputElement | null>>([])
const isVerifyCodeFocused = ref(false)
const isVerifyCodeShaking = ref(false)
const activeVerifyCodeIndex = ref(0)

const clearFieldError = (field: 'emailCode' | 'password' | 'recoveryCode' | 'username') => {
  fieldErrors[field] = ''
}

const resetFieldErrors = () => {
  fieldErrors.emailCode = ''
  fieldErrors.username = ''
  fieldErrors.password = ''
  fieldErrors.recoveryCode = ''
}

const resetLoginChallenge = () => {
  loginChallenge.challengeToken = ''
  loginChallenge.maskedEmail = ''
  loginChallenge.method = ''
  setVerifyCodeValue('')
  form.recoveryCode = ''
  fieldErrors.emailCode = ''
  fieldErrors.recoveryCode = ''
}

const setVerifyCodeValue = (value: string) => {
  // 六位验证码的真实值只保留数字，并同步到六个独立输入框。
  const normalizedValue = value.replace(/\D/g, '').slice(0, 6)
  verifyCodeDigits.value = Array.from({ length: 6 }, (_, index) => normalizedValue[index] ?? '')
  form.emailCode = normalizedValue
}

const focusVerifyCodeCell = (index = 0) => {
  const safeIndex = Math.min(Math.max(index, 0), 5)
  verifyCodeInputRefs.value[safeIndex]?.focus()
}

const focusNextVerifyCodeCell = () => {
  const nextIndex = verifyCodeDigits.value.findIndex((digit) => digit.length === 0)
  focusVerifyCodeCell(nextIndex === -1 ? 5 : nextIndex)
}

const setVerifyCodeInputRef = (element: unknown, index: number) => {
  verifyCodeInputRefs.value[index] = element instanceof HTMLInputElement ? element : null
}

const updateVerifyCodeFromDigits = () => {
  form.emailCode = verifyCodeDigits.value.join('')
  fieldErrors.emailCode = ''
}

const fillVerifyCodeDigits = (startIndex: number, value: string) => {
  const digits = value.replace(/\D/g, '').slice(0, 6 - startIndex)
  if (digits.length === 0) {
    verifyCodeDigits.value[startIndex] = ''
    updateVerifyCodeFromDigits()
    return
  }

  digits.split('').forEach((digit, offset) => {
    verifyCodeDigits.value[startIndex + offset] = digit
  })
  updateVerifyCodeFromDigits()

  const nextIndex = Math.min(startIndex + digits.length, 5)
  focusVerifyCodeCell(nextIndex)
}

const shakeVerifyCodeInput = () => {
  isVerifyCodeShaking.value = false
  window.setTimeout(() => {
    isVerifyCodeShaking.value = true
    window.setTimeout(() => {
      isVerifyCodeShaking.value = false
    }, 420)
  }, 0)
}

const notifyFieldError = (message: string, field: 'emailCode' | 'password' | 'recoveryCode' | 'username') => {
  fieldErrors[field] = message
  if (field === 'emailCode') {
    shakeVerifyCodeInput()
  }
  notification.error(t('loginPage.errorTitle'), message)
}

const validateLoginForm = () => {
  resetFieldErrors()
  const username = form.username.trim()

  if (username.length === 0) {
    notifyFieldError(t('loginPage.validation.usernameRequired'), 'username')
    return false
  }

  if (username.length < 3) {
    notifyFieldError(t('loginPage.validation.usernameMin'), 'username')
    return false
  }

  if (username.length > 64) {
    notifyFieldError(t('loginPage.validation.usernameMax'), 'username')
    return false
  }

  if (form.password.length === 0) {
    notifyFieldError(t('loginPage.validation.passwordRequired'), 'password')
    return false
  }

  if (form.password.length < 6) {
    notifyFieldError(t('loginPage.validation.passwordMin'), 'password')
    return false
  }

  if (form.password.length > 72) {
    notifyFieldError(t('loginPage.validation.passwordMax'), 'password')
    return false
  }

  form.username = username
  return true
}

const submitLogin = async () => {
  if (verifyingSecondFactor.value) {
    if (verifyingRecoveryCode.value) {
      if (form.recoveryCode.trim().length < 8) {
        notifyFieldError(t('loginPage.secondFactor.validationRecoveryCode'), 'recoveryCode')
        return
      }
    } else if (form.emailCode.trim().length !== 6) {
      notifyFieldError(
        verifyingTotp.value
          ? t('loginPage.secondFactor.validationTotpCode')
          : t('loginPage.secondFactor.validationEmailCode'),
        'emailCode',
      )
      return
    }

    submitting.value = true
    try {
      const data = verifyingRecoveryCode.value
        ? await authStore.completeLoginByRecoveryCode({
            challenge_token: loginChallenge.challengeToken,
            recovery_code: form.recoveryCode.trim(),
          })
        : verifyingTotp.value
          ? await authStore.completeLoginByTotp({
              challenge_token: loginChallenge.challengeToken,
              totp_code: form.emailCode.trim(),
            })
          : await authStore.completeLoginByEmail({
              challenge_token: loginChallenge.challengeToken,
              email_code: form.emailCode.trim(),
            })
      if (data.token) {
        notification.success(t('loginPage.successTitle'), t('loginPage.successDescription'))
        resetLoginChallenge()
        await router.replace(authStore.firstAccessiblePath)
      }
    } catch (error) {
      if (isAppRequestError(error)) {
        if (!verifyingTotp.value && !verifyingRecoveryCode.value && (error.code === BIZ_CODE.EMAIL_CODE_INVALID || error.code === BIZ_CODE.EMAIL_CODE_EXPIRED || error.code === BIZ_CODE.LOGIN_CHALLENGE_INVALID)) {
          notifyFieldError(t('loginPage.secondFactor.invalidEmailCode'), 'emailCode')
          return
        }
        if (verifyingTotp.value && (error.code === BIZ_CODE.TOTP_CODE_INVALID || error.code === BIZ_CODE.LOGIN_CHALLENGE_INVALID)) {
          notifyFieldError(t('loginPage.secondFactor.invalidTotpCode'), 'emailCode')
          return
        }
        if (verifyingRecoveryCode.value && (error.code === BIZ_CODE.RECOVERY_CODE_INVALID || error.code === BIZ_CODE.LOGIN_CHALLENGE_INVALID)) {
          notifyFieldError(t('loginPage.secondFactor.invalidRecoveryCode'), 'recoveryCode')
          return
        }
      }

      const message = resolveRequestErrorMessage(error, t('loginPage.errorTitle'))
      notification.error(t('loginPage.errorTitle'), message)
    } finally {
      submitting.value = false
    }
    return
  }

  if (!validateLoginForm()) {
    return
  }

  submitting.value = true

  try {
    const data = await authStore.loginByPassword({
      username: form.username,
      password: form.password,
    })
    if (data.requires_second_verify && data.challenge_token) {
      loginChallenge.method = data.second_verify_method || 'email'
      loginChallenge.challengeToken = data.challenge_token
      loginChallenge.maskedEmail = data.masked_email || ''
      setVerifyCodeValue('')
      form.recoveryCode = ''
      await nextTick()
      if (loginChallenge.method !== 'recovery_code') {
        focusNextVerifyCodeCell()
      }
      notification.info(
        loginChallenge.method === 'totp' ? t('loginPage.secondFactor.needTotp') : t('loginPage.secondFactor.needEmail'),
        loginChallenge.method === 'totp'
          ? t('loginPage.secondFactor.hintTotp')
          : t('loginPage.secondFactor.hintEmail', {
              email: loginChallenge.maskedEmail || t('loginPage.secondFactor.fallbackEmail'),
            }),
      )
      return
    }

    notification.success(t('loginPage.successTitle'), t('loginPage.successDescription'))
    // 登录成功后统一回到当前账号首个可访问页面，避免残留旧后台路径。
    await router.replace(authStore.firstAccessiblePath)
  } catch (error) {
    if (isAppRequestError(error)) {
      if (error.code === BIZ_CODE.INVALID_CREDENTIALS) {
        notification.error(t('loginPage.errorTitle'), t('loginPage.bizError.invalidCredentials'))
        return
      }

      if (error.code === BIZ_CODE.USER_LOCKED) {
        notification.error(t('loginPage.errorTitle'), t('loginPage.bizError.userLocked'))
        return
      }

      if (error.code === BIZ_CODE.USER_DISABLED) {
        notification.error(t('loginPage.errorTitle'), t('loginPage.bizError.userDisabled'))
        return
      }

      if (error.code === BIZ_CODE.INVALID_PARAMS) {
        notification.error(t('loginPage.errorTitle'), t('loginPage.bizError.invalidParams'))
        return
      }
    }

    const message = resolveRequestErrorMessage(error, t('loginPage.errorTitle'))
    notification.error(t('loginPage.errorTitle'), message)
  } finally {
    submitting.value = false
  }
}

const changeLocale = (nextLocale: 'zh-CN' | 'en-US') => {
  setLocale(nextLocale)
}

const switchSecondVerifyMethod = (method: SecondVerifyMethod) => {
  // TOTP 与恢复码共用同一个 challenge，仅切换第二步输入方式。
  loginChallenge.method = method
  fieldErrors.emailCode = ''
  fieldErrors.recoveryCode = ''
  if (method !== 'recovery_code') {
    void nextTick(() => {
      focusNextVerifyCodeCell()
    })
  }
}

const handleVerifyCodeCellFocus = (index: number) => {
  isVerifyCodeFocused.value = true
  activeVerifyCodeIndex.value = index
}

const handleVerifyCodeCellBlur = () => {
  window.setTimeout(() => {
    const activeElement = document.activeElement
    const stillFocused = verifyCodeInputRefs.value.some((input) => input === activeElement)
    if (!stillFocused) {
      isVerifyCodeFocused.value = false
    }
  }, 0)
}

const handleVerifyCodeCellInput = (index: number, event: Event) => {
  const target = event.target as HTMLInputElement
  const nextValue = target.value.replace(/\D/g, '')
  if (nextValue.length === 0) {
    verifyCodeDigits.value[index] = ''
    updateVerifyCodeFromDigits()
    return
  }

  fillVerifyCodeDigits(index, nextValue)
}

const handleVerifyCodeCellKeydown = (index: number, event: KeyboardEvent) => {
  if (event.key === 'Backspace') {
    event.preventDefault()
    if ((verifyCodeDigits.value[index] ?? '').length > 0) {
      verifyCodeDigits.value[index] = ''
      updateVerifyCodeFromDigits()
      return
    }
    if (index > 0) {
      verifyCodeDigits.value[index - 1] = ''
      updateVerifyCodeFromDigits()
      focusVerifyCodeCell(index - 1)
    }
    return
  }

  if (event.key === 'ArrowLeft' && index > 0) {
    event.preventDefault()
    focusVerifyCodeCell(index - 1)
    return
  }

  if (event.key === 'ArrowRight' && index < 5) {
    event.preventDefault()
    focusVerifyCodeCell(index + 1)
  }
}

const handleVerifyCodeCellPaste = (index: number, event: ClipboardEvent) => {
  event.preventDefault()
  fillVerifyCodeDigits(index, event.clipboardData?.getData('text') ?? '')
}

watch(
  () => form.emailCode,
  (value) => {
    // 六位验证码输入完成后自动提交，减少二次验证这一步的额外点击。
    if (!verifyingSecondFactor.value || verifyingRecoveryCode.value || submitting.value) {
      return
    }
    if (value.length === 6) {
      void submitLogin()
    }
  },
)
</script>

<template>
  <div class="login-page">
    <section class="login-card">
      <div class="login-card__top">
        <div class="login-card__title">{{ t('app.name') }}</div>
        <div class="login-card__locale-switch" aria-label="language switch">
          <button class="login-card__locale-item" :class="{ 'is-active': isZhCN }" type="button" @click="changeLocale('zh-CN')">
            中
          </button>
          <button class="login-card__locale-item" :class="{ 'is-active': !isZhCN }" type="button" @click="changeLocale('en-US')">
            EN
          </button>
        </div>
      </div>

      <form class="login-form" @submit.prevent="submitLogin">
        <template v-if="!verifyingSecondFactor">
          <FormField :label="t('loginPage.fields.username')">
            <BaseInput
              v-model="form.username"
              autocomplete="username"
              :invalid="Boolean(fieldErrors.username)"
              :max-length="64"
              :placeholder="t('loginPage.placeholders.username')"
              @input="clearFieldError('username')"
            />
          </FormField>
          <FormField :label="t('loginPage.fields.password')">
            <BaseInput
              v-model="form.password"
              autocomplete="current-password"
              :invalid="Boolean(fieldErrors.password)"
              :max-length="72"
              :placeholder="t('loginPage.placeholders.password')"
              type="password"
              @input="clearFieldError('password')"
            />
          </FormField>
          <BaseButton :loading="submitting" block native-type="submit" type="primary">{{ t('common.login') }}</BaseButton>
        </template>

        <template v-else>
          <p class="login-form__hint">
            {{
              verifyingRecoveryCode
                ? t('loginPage.secondFactor.hintRecoveryCode')
                : verifyingTotp
                  ? t('loginPage.secondFactor.hintTotp')
                  : t('loginPage.secondFactor.hintEmail', {
                      email: loginChallenge.maskedEmail || t('loginPage.secondFactor.fallbackEmail'),
                    })
            }}
          </p>
          <FormField
            v-if="!verifyingRecoveryCode"
            :label="verifyingTotp ? t('loginPage.secondFactor.labelTotpCode') : t('loginPage.secondFactor.labelEmailCode')"
          >
            <div class="verify-code-input" :class="{ 'is-focused': isVerifyCodeFocused, 'is-invalid': Boolean(fieldErrors.emailCode), 'is-shaking': isVerifyCodeShaking }">
              <input
                v-for="(digit, index) in verifyCodeDigits"
                :key="`verify-code-${index}`"
                :ref="(element) => setVerifyCodeInputRef(element, index)"
                class="verify-code-input__cell"
                :class="{
                  'is-active': isVerifyCodeFocused && activeVerifyCodeIndex === index,
                  'is-filled': digit.length > 0,
                }"
                :value="digit"
                autocomplete="one-time-code"
                inputmode="numeric"
                maxlength="1"
                @blur="handleVerifyCodeCellBlur"
                @focus="handleVerifyCodeCellFocus(index)"
                @input="handleVerifyCodeCellInput(index, $event)"
                @keydown="handleVerifyCodeCellKeydown(index, $event)"
                @paste="handleVerifyCodeCellPaste(index, $event)"
              />
            </div>
          </FormField>
          <FormField v-else :label="t('loginPage.secondFactor.labelRecoveryCode')">
            <BaseInput
              v-model="form.recoveryCode"
              :invalid="Boolean(fieldErrors.recoveryCode)"
              :max-length="16"
              :placeholder="t('loginPage.secondFactor.placeholderRecoveryCode')"
              @input="clearFieldError('recoveryCode')"
            />
          </FormField>
          <div v-if="loginChallenge.method === 'totp' || loginChallenge.method === 'recovery_code'" class="login-form__switches">
            <button
              class="login-form__switch"
              :class="{ 'is-active': verifyingTotp }"
              type="button"
              @click="switchSecondVerifyMethod('totp')"
            >
              {{ t('loginPage.secondFactor.useTotp') }}
            </button>
            <button
              class="login-form__switch"
              :class="{ 'is-active': verifyingRecoveryCode }"
              type="button"
              @click="switchSecondVerifyMethod('recovery_code')"
            >
              {{ t('loginPage.secondFactor.useRecoveryCode') }}
            </button>
          </div>
          <div class="login-form__actions">
            <BaseButton block :loading="submitting" native-type="submit" type="primary">
              {{ t('loginPage.secondFactor.submit') }}
            </BaseButton>
          </div>
        </template>
      </form>

      <div class="login-card__footer">
        <div class="login-card__footer-group">
          <span>{{ t('common.noAccount') }}</span>
          <a class="login-card__link" href="" @click.prevent="router.push('/register')">{{ t('common.register') }}</a>
        </div>
        <a class="login-card__link" href="" @click.prevent="router.push('/forgot-password')">{{ t('common.forgotPassword') }}</a>
      </div>
    </section>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  padding: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-page);
}

.login-card {
  width: min(100%, 420px);
  padding: 32px;
  border: 1px solid var(--color-border);
  border-radius: 24px;
  background: var(--color-surface-strong);
  box-shadow: var(--shadow-card);
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.login-card__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.login-card__title {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: var(--letter-spacing-tight);
  color: var(--color-text);
}

.login-card__locale-switch {
  padding: 4px;
  border: 1px solid var(--color-border);
  border-radius: 999px;
  background: var(--color-surface-soft);
  display: inline-grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  align-items: center;
  gap: 4px;
  min-width: 88px;
}

.login-card__locale-item {
  min-height: 28px;
  padding: 0 10px;
  border: none;
  border-radius: 999px;
  background: transparent;
  color: var(--color-text-subtle);
  font-size: 12px;
  font-weight: 600;
  line-height: 1;
  cursor: pointer;
  transition:
    background-color var(--transition-base),
    color var(--transition-base),
    box-shadow var(--transition-base);
}

.login-card__locale-item.is-active {
  color: var(--color-text);
  background: var(--color-surface);
  box-shadow: var(--shadow-xs);
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.login-form__hint {
  color: var(--color-text-muted);
  font-size: 14px;
  line-height: 1.6;
}

.login-form__actions {
  display: flex;
}

.login-form__switches {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.login-form__switch {
  padding: 0;
  border: none;
  background: transparent;
  color: var(--color-text-muted);
  font-size: 13px;
  cursor: pointer;
  transition: color var(--transition-base);
}

.login-form__switch.is-active {
  color: var(--color-text);
}

.verify-code-input {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 10px;
}

.verify-code-input:hover .verify-code-input__cell {
  border-color: color-mix(in srgb, var(--color-primary) 14%, var(--color-border));
}

.verify-code-input.is-focused .verify-code-input__cell {
  border-color: color-mix(in srgb, var(--color-primary) 18%, var(--color-border));
}

.verify-code-input.is-shaking {
  animation: verify-code-shake 360ms ease;
}

.verify-code-input__cell {
  height: 52px;
  border: 1px solid var(--color-border);
  border-radius: 16px;
  background: var(--color-surface-soft);
  padding: 0;
  text-align: center;
  color: var(--color-text);
  font-size: 22px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  caret-color: transparent;
  outline: none;
  transition:
    border-color var(--transition-base),
    background-color var(--transition-base),
    box-shadow var(--transition-base),
    transform var(--transition-base);
}

.verify-code-input__cell.is-active {
  border-color: color-mix(in srgb, var(--color-primary) 42%, var(--color-border));
  background: color-mix(in srgb, var(--color-primary) 6%, var(--color-surface-soft));
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--color-primary) 16%, transparent);
}

.verify-code-input__cell.is-filled {
  border-color: color-mix(in srgb, var(--color-primary) 24%, var(--color-border));
  background: color-mix(in srgb, var(--color-primary) 4%, var(--color-surface-soft));
}

.verify-code-input.is-invalid .verify-code-input__cell {
  border-color: var(--color-danger);
}

@keyframes verify-code-shake {
  0%,
  100% {
    transform: translateX(0);
  }
  20% {
    transform: translateX(-6px);
  }
  40% {
    transform: translateX(5px);
  }
  60% {
    transform: translateX(-4px);
  }
  80% {
    transform: translateX(3px);
  }
}

.login-card__footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  color: var(--color-text-muted);
  font-size: 14px;
}

.login-card__footer-group {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.login-card__link {
  color: var(--color-text);
  font-size: 14px;
  font-weight: 500;
  text-decoration: none;
  transition: color var(--transition-base);
}

.login-card__link:hover {
  color: var(--color-text-muted);
}

@media (max-width: 768px) {
  .login-page {
    padding: 16px;
  }

  .login-card {
    padding: 24px;
  }

  .login-card__top {
    align-items: flex-start;
  }

  .login-card__footer {
    flex-wrap: wrap;
  }

  .verify-code-input {
    gap: 8px;
  }

  .verify-code-input__cell {
    height: 48px;
    border-radius: 14px;
    font-size: 20px;
  }
}
</style>



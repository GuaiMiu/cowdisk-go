<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { forgotPassword, resetPassword } from '@/domains/identity/api/auth'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseInput from '@/shared/components/base/BaseInput.vue'
import FormField from '@/shared/components/FormField.vue'
import { isAppRequestError, resolveRequestErrorMessage } from '@/shared/api/error'
import { BIZ_CODE } from '@/shared/constants/biz-code'
import { setLocale } from '@/i18n'
import { notification } from '@/shared/utils/feedback'
import { ROUTE_PATH } from '@/app/router/route-map'

const router = useRouter()
const { locale, t } = useI18n()
const isZhCN = computed(() => locale.value === 'zh-CN')

const submitting = ref(false)
const form = reactive({
  email: '',
  emailCode: '',
  password: '',
  confirmPassword: '',
})
const fieldErrors = reactive({
  email: '',
  emailCode: '',
  password: '',
  confirmPassword: '',
})
const codeCooldown = ref(0)
let codeCooldownTimer: ReturnType<typeof setInterval> | null = null

const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

const clearFieldError = () => {
  fieldErrors.email = ''
}

const clearCodeError = () => {
  fieldErrors.emailCode = ''
}

const clearPasswordError = () => {
  fieldErrors.password = ''
}

const clearConfirmPasswordError = () => {
  fieldErrors.confirmPassword = ''
}

const startCodeCooldown = (seconds: number) => {
  codeCooldown.value = Math.max(0, seconds)
  if (codeCooldownTimer) {
    clearInterval(codeCooldownTimer)
  }
  if (codeCooldown.value === 0) {
    return
  }
  // 找回密码页复用统一冷却时间，避免短时间内连续打爆邮箱通道。
  codeCooldownTimer = setInterval(() => {
    if (codeCooldown.value <= 1) {
      codeCooldown.value = 0
      if (codeCooldownTimer) {
        clearInterval(codeCooldownTimer)
        codeCooldownTimer = null
      }
      return
    }
    codeCooldown.value -= 1
  }, 1000)
}

const validateForm = () => {
  fieldErrors.email = ''
  const email = form.email.trim()

  if (email.length === 0) {
    fieldErrors.email = t('forgotPasswordPage.validation.emailRequired')
    return false
  }

  if (!emailPattern.test(email)) {
    fieldErrors.email = t('forgotPasswordPage.validation.emailInvalid')
    return false
  }

  if (email.length > 128) {
    fieldErrors.email = t('forgotPasswordPage.validation.emailMax')
    return false
  }

  if (form.emailCode.trim().length !== 6) {
    fieldErrors.emailCode = '请输入 6 位邮箱验证码'
    return false
  }

  if (form.password.length < 6) {
    fieldErrors.password = '新密码至少 6 位'
    return false
  }

  if (form.confirmPassword !== form.password) {
    fieldErrors.confirmPassword = '两次输入的密码不一致'
    return false
  }

  form.email = email
  return true
}

const submitForgotPassword = async () => {
  if (!validateForm()) {
    return
  }

  submitting.value = true

  try {
    await resetPassword({
      email: form.email,
      email_code: form.emailCode.trim(),
      password: form.password,
    })
    notification.success(t('forgotPasswordPage.successTitle'), '密码已重置，请使用新密码登录')
    await router.replace(ROUTE_PATH.login)
  } catch (error) {
    if (isAppRequestError(error) && (error.code === BIZ_CODE.EMAIL_CODE_INVALID || error.code === BIZ_CODE.EMAIL_CODE_EXPIRED)) {
      fieldErrors.emailCode = '邮箱验证码无效或已过期'
      return
    }
    notification.error(t('forgotPasswordPage.successTitle'), resolveRequestErrorMessage(error, '重置密码失败'))
  } finally {
    submitting.value = false
  }
}

const sendResetCode = async () => {
  fieldErrors.email = ''
  const email = form.email.trim()
  if (email.length === 0) {
    fieldErrors.email = t('forgotPasswordPage.validation.emailRequired')
    return
  }
  if (!emailPattern.test(email)) {
    fieldErrors.email = t('forgotPasswordPage.validation.emailInvalid')
    return
  }
  if (codeCooldown.value > 0) {
    notification.info('请稍后重试', `${codeCooldown.value} 秒后可重新发送验证码`)
    return
  }
  submitting.value = true
  try {
    const data = await forgotPassword(email)
    form.email = email
    startCodeCooldown(data.retry_after)
    if (data.sent) {
      notification.success('验证码已发送', `请查收邮箱中的重置验证码，${data.expires_in} 秒内有效`)
      return
    }
    notification.info('发送过于频繁', `${data.retry_after} 秒后可重新发送验证码`)
  } catch (error) {
    notification.error('发送失败', resolveRequestErrorMessage(error, '发送验证码失败'))
  } finally {
    submitting.value = false
  }
}

onBeforeUnmount(() => {
  if (codeCooldownTimer) {
    clearInterval(codeCooldownTimer)
  }
})

const changeLocale = (nextLocale: 'zh-CN' | 'en-US') => {
  setLocale(nextLocale)
}
</script>

<template>
  <div class="forgot-password-page">
    <section class="forgot-password-card">
      <div class="forgot-password-card__top">
        <div class="forgot-password-card__title">{{ t('app.name') }}</div>
        <div class="forgot-password-card__locale-switch" aria-label="language switch">
          <button class="forgot-password-card__locale-item" :class="{ 'is-active': isZhCN }" type="button" @click="changeLocale('zh-CN')">
            中
          </button>
          <button class="forgot-password-card__locale-item" :class="{ 'is-active': !isZhCN }" type="button" @click="changeLocale('en-US')">
            EN
          </button>
        </div>
      </div>

      <div class="forgot-password-card__heading">{{ t('forgotPasswordPage.title') }}</div>
      <div class="forgot-password-card__description">{{ t('forgotPasswordPage.description') }}</div>

      <form class="forgot-password-form" @submit.prevent="submitForgotPassword">
        <FormField :error="fieldErrors.email" :label="t('forgotPasswordPage.fields.email')">
          <BaseInput
            v-model="form.email"
            autocomplete="email"
            :invalid="Boolean(fieldErrors.email)"
            :max-length="128"
            :placeholder="t('forgotPasswordPage.placeholders.email')"
            type="email"
            @input="clearFieldError"
          />
        </FormField>

        <FormField :error="fieldErrors.emailCode" label="邮箱验证码">
          <div class="forgot-password-form__code-row">
            <BaseInput
              v-model="form.emailCode"
              :invalid="Boolean(fieldErrors.emailCode)"
              :max-length="6"
              placeholder="请输入 6 位验证码"
              @input="clearCodeError"
            />
            <BaseButton :disabled="codeCooldown > 0" :loading="submitting" type="default" @click="sendResetCode">
              {{ codeCooldown > 0 ? `${codeCooldown}s 后重试` : '发送验证码' }}
            </BaseButton>
          </div>
        </FormField>

        <FormField :error="fieldErrors.password" label="新密码">
          <BaseInput
            v-model="form.password"
            :invalid="Boolean(fieldErrors.password)"
            :max-length="72"
            placeholder="请输入新密码"
            type="password"
            @input="clearPasswordError"
          />
        </FormField>

        <FormField :error="fieldErrors.confirmPassword" label="确认新密码">
          <BaseInput
            v-model="form.confirmPassword"
            :invalid="Boolean(fieldErrors.confirmPassword)"
            :max-length="72"
            placeholder="请再次输入新密码"
            type="password"
            @input="clearConfirmPasswordError"
          />
        </FormField>

        <BaseButton :loading="submitting" block native-type="submit" type="primary">{{ t('forgotPasswordPage.submit') }}</BaseButton>
      </form>

      <div class="forgot-password-card__footer">
        <a class="forgot-password-card__link" href="" @click.prevent="router.push(ROUTE_PATH.login)">{{ t('forgotPasswordPage.loginLink') }}</a>
      </div>
    </section>
  </div>
</template>

<style scoped>
.forgot-password-page {
  min-height: 100vh;
  padding: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-page);
}

.forgot-password-card {
  width: min(100%, 420px);
  padding: 32px;
  border: 1px solid var(--color-border);
  border-radius: 24px;
  background: var(--color-surface-strong);
  box-shadow: var(--shadow-card);
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.forgot-password-card__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.forgot-password-card__title {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: var(--letter-spacing-tight);
  color: var(--color-text);
}

.forgot-password-card__locale-switch {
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

.forgot-password-card__locale-item {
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

.forgot-password-card__locale-item.is-active {
  color: var(--color-text);
  background: var(--color-surface);
  box-shadow: var(--shadow-xs);
}

.forgot-password-card__heading {
  font-size: 22px;
  font-weight: 700;
  letter-spacing: var(--letter-spacing-tight);
  color: var(--color-text);
}

.forgot-password-card__description {
  color: var(--color-text-muted);
  font-size: 14px;
  line-height: 1.6;
}

.forgot-password-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.forgot-password-form__code-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 12px;
}

.forgot-password-card__footer {
  display: flex;
  justify-content: flex-start;
}

.forgot-password-card__link {
  color: var(--color-text);
  font-size: 14px;
  font-weight: 500;
  text-decoration: none;
  transition: color var(--transition-base);
}

.forgot-password-card__link:hover {
  color: var(--color-text-muted);
}

@media (max-width: 768px) {
  .forgot-password-page {
    padding: 16px;
  }

  .forgot-password-card {
    padding: 24px;
  }

  .forgot-password-card__top {
    align-items: flex-start;
  }
}
</style>



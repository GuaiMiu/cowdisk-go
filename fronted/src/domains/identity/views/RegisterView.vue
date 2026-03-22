<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { register, sendEmailCode } from '@/domains/identity/api/auth'
import { isAppRequestError, resolveRequestErrorMessage } from '@/shared/api/error'
import { BIZ_CODE } from '@/shared/constants/biz-code'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseInput from '@/shared/components/base/BaseInput.vue'
import FormField from '@/shared/components/FormField.vue'
import { setLocale } from '@/i18n'
import { notification } from '@/shared/utils/feedback'
import { ROUTE_PATH } from '@/app/router/route-map'

type RegisterField = 'confirmPassword' | 'email' | 'emailCode' | 'nickname' | 'password' | 'username'

const router = useRouter()
const { locale, t } = useI18n()
const isZhCN = computed(() => locale.value === 'zh-CN')

const submitting = ref(false)
const form = reactive({
  username: '',
  email: '',
  emailCode: '',
  nickname: '',
  password: '',
  confirmPassword: '',
})
const fieldErrors = reactive<Record<RegisterField, string>>({
  username: '',
  email: '',
  emailCode: '',
  nickname: '',
  password: '',
  confirmPassword: '',
})
const sendingCode = ref(false)
const codeCooldown = ref(0)
let codeCooldownTimer: ReturnType<typeof setInterval> | null = null

const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

const clearFieldError = (field: RegisterField) => {
  fieldErrors[field] = ''
}

const startCodeCooldown = (seconds: number) => {
  codeCooldown.value = Math.max(0, seconds)
  if (codeCooldownTimer) {
    clearInterval(codeCooldownTimer)
  }
  if (codeCooldown.value === 0) {
    return
  }
  // 用本地倒计时锁住按钮，避免用户在冷却期内重复提交。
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

const resetFieldErrors = () => {
  fieldErrors.username = ''
  fieldErrors.email = ''
  fieldErrors.emailCode = ''
  fieldErrors.nickname = ''
  fieldErrors.password = ''
  fieldErrors.confirmPassword = ''
}

const validateRegisterForm = () => {
  resetFieldErrors()
  const username = form.username.trim()
  const email = form.email.trim()
  const nickname = form.nickname.trim()

  if (username.length === 0) {
    fieldErrors.username = t('registerPage.validation.usernameRequired')
    return false
  }

  if (username.length < 3) {
    fieldErrors.username = t('registerPage.validation.usernameMin')
    return false
  }

  if (username.length > 64) {
    fieldErrors.username = t('registerPage.validation.usernameMax')
    return false
  }

  if (email.length === 0) {
    fieldErrors.email = t('registerPage.validation.emailRequired')
    return false
  }

  if (!emailPattern.test(email)) {
    fieldErrors.email = t('registerPage.validation.emailInvalid')
    return false
  }

  if (email.length > 128) {
    fieldErrors.email = t('registerPage.validation.emailMax')
    return false
  }

  if (form.emailCode.trim().length !== 6) {
    fieldErrors.emailCode = '请输入 6 位邮箱验证码'
    return false
  }

  if (nickname.length > 64) {
    fieldErrors.nickname = t('registerPage.validation.nicknameMax')
    return false
  }

  if (form.password.length === 0) {
    fieldErrors.password = t('registerPage.validation.passwordRequired')
    return false
  }

  if (form.password.length < 6) {
    fieldErrors.password = t('registerPage.validation.passwordMin')
    return false
  }

  if (form.password.length > 72) {
    fieldErrors.password = t('registerPage.validation.passwordMax')
    return false
  }

  if (form.confirmPassword.length === 0) {
    fieldErrors.confirmPassword = t('registerPage.validation.confirmPasswordRequired')
    return false
  }

  if (form.confirmPassword !== form.password) {
    fieldErrors.confirmPassword = t('registerPage.validation.passwordMismatch')
    return false
  }

  form.username = username
  form.email = email
  form.nickname = nickname
  return true
}

const submitRegister = async () => {
  if (!validateRegisterForm()) {
    return
  }

  submitting.value = true

  try {
    await register({
      username: form.username,
      email: form.email,
      email_code: form.emailCode.trim(),
      nickname: form.nickname,
      password: form.password,
    })
    notification.success(t('registerPage.successTitle'), t('registerPage.successDescription'))
    await router.replace(ROUTE_PATH.login)
  } catch (error) {
    if (isAppRequestError(error)) {
      if (error.code === BIZ_CODE.USER_ALREADY_EXISTS) {
        fieldErrors.username = t('registerPage.bizError.userExists')
        return
      }

      if (error.code === BIZ_CODE.EMAIL_ALREADY_EXISTS) {
        fieldErrors.email = t('registerPage.bizError.emailExists')
        return
      }

      if (error.code === BIZ_CODE.INVALID_PARAMS) {
        notification.error(t('registerPage.errorTitle'), t('registerPage.bizError.invalidParams'))
        return
      }
    }

    const message = resolveRequestErrorMessage(error, t('registerPage.errorTitle'))
    notification.error(t('registerPage.errorTitle'), message)
  } finally {
    submitting.value = false
  }
}

const sendRegisterCode = async () => {
  clearFieldError('email')
  clearFieldError('emailCode')
  const email = form.email.trim()
  if (email.length === 0) {
    fieldErrors.email = t('registerPage.validation.emailRequired')
    return
  }
  if (!emailPattern.test(email)) {
    fieldErrors.email = t('registerPage.validation.emailInvalid')
    return
  }
  if (codeCooldown.value > 0) {
    notification.info('请稍后重试', `${codeCooldown.value} 秒后可重新发送验证码`)
    return
  }
  sendingCode.value = true
  try {
    const data = await sendEmailCode({
      email,
      scene: 'register',
    })
    form.email = email
    startCodeCooldown(data.retry_after)
    if (data.sent) {
      notification.success('验证码已发送', `请查收邮箱中的 6 位验证码，${data.expires_in} 秒内有效`)
      return
    }
    notification.info('发送过于频繁', `${data.retry_after} 秒后可重新发送验证码`)
  } catch (error) {
    notification.error('发送失败', resolveRequestErrorMessage(error, '发送验证码失败'))
  } finally {
    sendingCode.value = false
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
  <div class="register-page">
    <section class="register-card">
      <div class="register-card__top">
        <div class="register-card__title">{{ t('app.name') }}</div>
        <div class="register-card__locale-switch" aria-label="language switch">
          <button class="register-card__locale-item" :class="{ 'is-active': isZhCN }" type="button" @click="changeLocale('zh-CN')">
            中
          </button>
          <button class="register-card__locale-item" :class="{ 'is-active': !isZhCN }" type="button" @click="changeLocale('en-US')">
            EN
          </button>
        </div>
      </div>

      <div class="register-card__heading">{{ t('registerPage.title') }}</div>

      <form class="register-form" @submit.prevent="submitRegister">
        <FormField :error="fieldErrors.username" :label="t('registerPage.fields.username')">
          <BaseInput
            v-model="form.username"
            autocomplete="username"
            :invalid="Boolean(fieldErrors.username)"
            :max-length="64"
            :placeholder="t('registerPage.placeholders.username')"
            @input="clearFieldError('username')"
          />
        </FormField>

        <FormField :error="fieldErrors.email" :label="t('registerPage.fields.email')">
          <BaseInput
            v-model="form.email"
            autocomplete="email"
            :invalid="Boolean(fieldErrors.email)"
            :max-length="128"
            :placeholder="t('registerPage.placeholders.email')"
            type="email"
            @input="clearFieldError('email')"
          />
        </FormField>

        <FormField :error="fieldErrors.emailCode" label="邮箱验证码">
          <div class="register-form__code-row">
            <BaseInput
              v-model="form.emailCode"
              :invalid="Boolean(fieldErrors.emailCode)"
              :max-length="6"
              placeholder="请输入 6 位验证码"
              @input="clearFieldError('emailCode')"
            />
            <BaseButton :disabled="codeCooldown > 0" :loading="sendingCode" type="default" @click="sendRegisterCode">
              {{ codeCooldown > 0 ? `${codeCooldown}s 后重试` : '发送验证码' }}
            </BaseButton>
          </div>
        </FormField>

        <FormField :error="fieldErrors.nickname" :label="t('registerPage.fields.nickname')">
          <BaseInput
            v-model="form.nickname"
            autocomplete="nickname"
            :invalid="Boolean(fieldErrors.nickname)"
            :max-length="64"
            :placeholder="t('registerPage.placeholders.nickname')"
            @input="clearFieldError('nickname')"
          />
        </FormField>

        <FormField :error="fieldErrors.password" :label="t('registerPage.fields.password')">
          <BaseInput
            v-model="form.password"
            autocomplete="new-password"
            :invalid="Boolean(fieldErrors.password)"
            :max-length="72"
            :placeholder="t('registerPage.placeholders.password')"
            type="password"
            @input="clearFieldError('password')"
          />
        </FormField>

        <FormField :error="fieldErrors.confirmPassword" :label="t('registerPage.fields.confirmPassword')">
          <BaseInput
            v-model="form.confirmPassword"
            autocomplete="new-password"
            :invalid="Boolean(fieldErrors.confirmPassword)"
            :max-length="72"
            :placeholder="t('registerPage.placeholders.confirmPassword')"
            type="password"
            @input="clearFieldError('confirmPassword')"
          />
        </FormField>

        <BaseButton :loading="submitting" block native-type="submit" type="primary">{{ t('registerPage.submit') }}</BaseButton>
      </form>

      <div class="register-card__footer">
        <div class="register-card__footer-group">
          <span>{{ t('registerPage.hasAccount') }}</span>
          <a class="register-card__link" href="" @click.prevent="router.push(ROUTE_PATH.login)">{{ t('registerPage.loginLink') }}</a>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.register-page {
  min-height: 100vh;
  padding: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-page);
}

.register-card {
  width: min(100%, 440px);
  padding: 32px;
  border: 1px solid var(--color-border);
  border-radius: 24px;
  background: var(--color-surface-strong);
  box-shadow: var(--shadow-card);
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.register-card__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.register-card__title {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: var(--letter-spacing-tight);
  color: var(--color-text);
}

.register-card__locale-switch {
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

.register-card__locale-item {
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

.register-card__locale-item.is-active {
  color: var(--color-text);
  background: var(--color-surface);
  box-shadow: var(--shadow-xs);
}

.register-card__heading {
  font-size: 22px;
  font-weight: 700;
  letter-spacing: var(--letter-spacing-tight);
  color: var(--color-text);
}

.register-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.register-form__code-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 12px;
}

.register-card__footer {
  display: flex;
  justify-content: flex-start;
  color: var(--color-text-muted);
  font-size: 14px;
}

.register-card__footer-group {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.register-card__link {
  color: var(--color-text);
  font-size: 14px;
  font-weight: 500;
  text-decoration: none;
  transition: color var(--transition-base);
}

.register-card__link:hover {
  color: var(--color-text-muted);
}

@media (max-width: 768px) {
  .register-page {
    padding: 16px;
  }

  .register-card {
    padding: 24px;
  }

  .register-card__top {
    align-items: flex-start;
  }
}
</style>



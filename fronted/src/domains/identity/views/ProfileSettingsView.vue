<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import { sendEmailCode, updateCurrentProfile } from '@/domains/identity/api/auth'
import { useAuthStore } from '@/domains/identity/stores/auth'
import type { SendEmailCodeRequest } from '@/types/auth'
import { isAppRequestError, resolveRequestErrorMessage } from '@/shared/api/error'
import { BIZ_CODE } from '@/shared/constants/biz-code'
import AppScrollbar from '@/shared/components/AppScrollbar.vue'
import FormField from '@/shared/components/FormField.vue'
import PageHeader from '@/shared/components/PageHeader.vue'
import SectionCard from '@/shared/components/SectionCard.vue'
import BaseAvatar from '@/shared/components/base/BaseAvatar.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseDialog from '@/shared/components/base/BaseDialog.vue'
import BaseInput from '@/shared/components/base/BaseInput.vue'
import { notification } from '@/shared/utils/feedback'

const authStore = useAuthStore()
const { t } = useI18n()

type BaseInputInstance = InstanceType<typeof BaseInput>

const avatarInputRef = ref<HTMLInputElement | null>(null)
const nicknameInputRef = ref<BaseInputInstance | null>(null)
const emailInputRef = ref<BaseInputInstance | null>(null)
const avatarPreview = ref('')
const nicknameDraft = ref('')
const emailDraft = ref('')
const emailCode = ref('')
const editingNickname = ref(false)
const editingEmail = ref(false)
const emailVerifyDialogOpen = ref(false)
const savingNickname = ref(false)
const savingEmail = ref(false)
const sendingCode = ref(false)
const emailCodeCooldown = ref(0)
let emailCodeTimer: ReturnType<typeof setInterval> | null = null
let avatarPreviewUrl = ''

const nicknameError = ref('')
const emailError = ref('')
const emailCodeError = ref('')

const currentUser = computed(() => authStore.user)
const profileAvatarName = computed(() => currentUser.value?.nickname || currentUser.value?.username || 'A')

const resetNicknameDraft = () => {
  nicknameDraft.value = currentUser.value?.nickname || ''
  nicknameError.value = ''
}

const resetEmailDraft = () => {
  emailDraft.value = currentUser.value?.email || ''
  emailError.value = ''
  emailCode.value = ''
  emailCodeError.value = ''
}

watch(
  currentUser,
  () => {
    // 当前用户资料变化后，重置所有草稿，避免旧输入残留覆盖新数据。
    resetNicknameDraft()
    resetEmailDraft()
    editingNickname.value = false
    editingEmail.value = false
    emailVerifyDialogOpen.value = false
  },
  { immediate: true },
)

const startEmailCodeCooldown = (seconds: number) => {
  emailCodeCooldown.value = Math.max(0, seconds)
  if (emailCodeTimer) {
    clearInterval(emailCodeTimer)
  }
  if (emailCodeCooldown.value === 0) {
    return
  }
  emailCodeTimer = setInterval(() => {
    if (emailCodeCooldown.value <= 1) {
      emailCodeCooldown.value = 0
      if (emailCodeTimer) {
        clearInterval(emailCodeTimer)
        emailCodeTimer = null
      }
      return
    }
    emailCodeCooldown.value -= 1
  }, 1000)
}

const openNicknameEdit = () => {
  resetNicknameDraft()
  editingNickname.value = true
  // 进入编辑态后立即聚焦输入框，减少额外点击。
  void nextTick(() => nicknameInputRef.value?.focus())
}

const openAvatarPicker = () => {
  avatarInputRef.value?.click()
}

const updateAvatarPreview = (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) {
    return
  }
  if (avatarPreviewUrl) {
    URL.revokeObjectURL(avatarPreviewUrl)
  }
  // 头像上传接口后续再接，这里先只做本地预览，避免阻塞资料页交互。
  avatarPreviewUrl = URL.createObjectURL(file)
  avatarPreview.value = avatarPreviewUrl
  input.value = ''
  notification.info(
    t('accountPage.profile.avatarPreviewTitle'),
    t('accountPage.profile.avatarPreviewDescription'),
  )
}

const cancelNicknameEdit = () => {
  resetNicknameDraft()
  editingNickname.value = false
}

const saveNickname = async () => {
  const nickname = nicknameDraft.value.trim()
  nicknameError.value = ''
  if (nickname.length > 64) {
    nicknameError.value = t('accountPage.profile.validation.nicknameMax')
    return
  }

  savingNickname.value = true
  try {
    const data = await updateCurrentProfile({
      nickname,
      email: currentUser.value?.email || '',
    })
    authStore.updateCurrentUser(data)
    editingNickname.value = false
    notification.success(t('accountPage.profile.saveSuccessTitle'), t('accountPage.profile.nicknameUpdatedDescription'))
  } catch (error) {
    notification.error(
      t('accountPage.profile.saveFailedTitle'),
      resolveRequestErrorMessage(error, t('accountPage.profile.saveFailedDescription')),
    )
  } finally {
    savingNickname.value = false
  }
}

const openEmailEdit = () => {
  resetEmailDraft()
  editingEmail.value = true
  // 邮箱进入编辑态后自动聚焦，方便直接继续输入新地址。
  void nextTick(() => emailInputRef.value?.focus())
}

const cancelEmailEdit = () => {
  resetEmailDraft()
  editingEmail.value = false
}

const validateEmailDraft = () => {
  const email = emailDraft.value.trim().toLowerCase()
  emailError.value = ''
  emailDraft.value = email

  if (!email) {
    emailError.value = t('accountPage.profile.validation.emailRequired')
    return false
  }
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
    emailError.value = t('accountPage.profile.validation.emailInvalid')
    return false
  }
  if (email.length > 128) {
    emailError.value = t('accountPage.profile.validation.emailMax')
    return false
  }
  if (email === (currentUser.value?.email || '').toLowerCase()) {
    emailError.value = t('accountPage.profile.validation.emailUnchanged')
    return false
  }
  return true
}

const confirmEmailChange = () => {
  if (!validateEmailDraft()) {
    return
  }
  emailCode.value = ''
  emailCodeError.value = ''
  emailVerifyDialogOpen.value = true
}

const closeEmailVerifyDialog = () => {
  if (sendingCode.value || savingEmail.value) {
    return
  }
  emailVerifyDialogOpen.value = false
  emailCode.value = ''
  emailCodeError.value = ''
}

const sendChangeEmailCode = async () => {
  if (!validateEmailDraft()) {
    return
  }
  sendingCode.value = true
  try {
    const data = await sendEmailCode({
      email: emailDraft.value,
      scene: 'change_email',
    } satisfies SendEmailCodeRequest)
    startEmailCodeCooldown(data.retry_after)
    if (data.sent) {
      notification.success(
        t('accountPage.profile.emailCodeSentTitle'),
        t('accountPage.profile.emailCodeSentDescription', { count: data.expires_in }),
      )
      return
    }
    notification.info(
      t('accountPage.profile.emailCodeTooFrequentTitle'),
      t('accountPage.profile.emailCodeRetryAfter', { count: data.retry_after }),
    )
  } catch (error) {
    notification.error(
      t('accountPage.profile.emailCodeSendFailedTitle'),
      resolveRequestErrorMessage(error, t('accountPage.profile.emailCodeSendFailedDescription')),
    )
  } finally {
    sendingCode.value = false
  }
}

const saveEmail = async () => {
  emailCodeError.value = ''
  if (!validateEmailDraft()) {
    return
  }
  if (emailCode.value.trim().length !== 6) {
    emailCodeError.value = t('accountPage.profile.validation.emailCodeRequired')
    return
  }

  savingEmail.value = true
  try {
    const data = await updateCurrentProfile({
      nickname: currentUser.value?.nickname || '',
      email: emailDraft.value,
      email_code: emailCode.value.trim(),
    })
    authStore.updateCurrentUser(data)
    editingEmail.value = false
    emailVerifyDialogOpen.value = false
    notification.success(t('accountPage.profile.saveSuccessTitle'), t('accountPage.profile.emailUpdatedDescription'))
  } catch (error) {
    if (isAppRequestError(error)) {
      if (error.code === BIZ_CODE.EMAIL_ALREADY_EXISTS) {
        emailError.value = t('accountPage.profile.bizError.emailExists')
        emailVerifyDialogOpen.value = false
      }
      if (error.code === BIZ_CODE.EMAIL_CODE_INVALID || error.code === BIZ_CODE.EMAIL_CODE_EXPIRED) {
        emailCodeError.value = t('accountPage.profile.bizError.emailCodeInvalid')
        return
      }
    }
    notification.error(
      t('accountPage.profile.saveFailedTitle'),
      resolveRequestErrorMessage(error, t('accountPage.profile.saveFailedDescription')),
    )
  } finally {
    savingEmail.value = false
  }
}

onBeforeUnmount(() => {
  if (emailCodeTimer) {
    clearInterval(emailCodeTimer)
  }
  if (avatarPreviewUrl) {
    URL.revokeObjectURL(avatarPreviewUrl)
  }
})
</script>

<template>
  <div class="page-content">
    <PageHeader :description="t('page.account.description')" :title="t('route.settingsProfile')" />

    <AppScrollbar axis="y" class="page-content__scrollbar">
      <SectionCard class="profile-shell">
        <section class="profile-form">
          <div class="profile-row">
            <div class="profile-row__label">{{ t('accountPage.profile.avatar') }}</div>
            <div class="profile-row__body profile-row__body--center">
              <div class="profile-row__value profile-row__value--avatar">
                <BaseAvatar :name="profileAvatarName" :size="52" :src="avatarPreview" />
              </div>
              <div class="profile-row__actions">
                <BaseButton type="text" @click="openAvatarPicker">{{ t('common.edit') }}</BaseButton>
              </div>
            </div>
            <input
              ref="avatarInputRef"
              accept="image/*"
              class="profile-row__file-input"
              type="file"
              @change="updateAvatarPreview"
            />
          </div>

          <div class="profile-row">
            <div class="profile-row__label">{{ t('accountPage.profile.username') }}</div>
            <div class="profile-row__value">{{ currentUser?.username || '--' }}</div>
          </div>

          <div class="profile-row">
            <div class="profile-row__label">{{ t('accountPage.profile.nickname') }}</div>
            <div class="profile-row__body" :class="{ 'profile-row__body--center': !editingNickname }">
              <template v-if="editingNickname">
                <div class="profile-row__editor">
                  <FormField :error="nicknameError" label="">
                    <BaseInput
                      ref="nicknameInputRef"
                      v-model="nicknameDraft"
                      autocomplete="nickname"
                      :invalid="Boolean(nicknameError)"
                      :max-length="64"
                      :placeholder="t('accountPage.profile.nicknamePlaceholder')"
                      @input="nicknameError = ''"
                      @keydown.enter.prevent="saveNickname"
                    />
                  </FormField>
                </div>
                <div class="profile-row__actions">
                  <BaseButton :disabled="savingNickname" type="text" @click="cancelNicknameEdit">
                    {{ t('common.cancel') }}
                  </BaseButton>
                  <BaseButton :loading="savingNickname" type="text" @click="saveNickname">
                    {{ t('accountPage.profile.confirmEdit') }}
                  </BaseButton>
                </div>
              </template>
              <template v-else>
                <div class="profile-row__value">{{ currentUser?.nickname || t('accountPage.profile.emptyNickname') }}</div>
                <div class="profile-row__actions">
                  <BaseButton type="text" @click="openNicknameEdit">{{ t('common.edit') }}</BaseButton>
                </div>
              </template>
            </div>
          </div>

          <div class="profile-row">
            <div class="profile-row__label">{{ t('accountPage.profile.email') }}</div>
            <div class="profile-row__body" :class="{ 'profile-row__body--center': !editingEmail }">
              <template v-if="editingEmail">
                <div class="profile-row__editor">
                  <FormField :error="emailError" label="">
                    <BaseInput
                      ref="emailInputRef"
                      v-model="emailDraft"
                      autocomplete="email"
                      :invalid="Boolean(emailError)"
                      :max-length="128"
                      :placeholder="t('accountPage.profile.emailPlaceholder')"
                      type="email"
                      @input="emailError = ''"
                      @keydown.enter.prevent="confirmEmailChange"
                    />
                  </FormField>
                </div>
                <div class="profile-row__actions">
                  <BaseButton :disabled="savingEmail || sendingCode" type="text" @click="cancelEmailEdit">
                    {{ t('common.cancel') }}
                  </BaseButton>
                  <BaseButton :disabled="savingEmail || sendingCode" type="text" @click="confirmEmailChange">
                    {{ t('accountPage.profile.confirmEdit') }}
                  </BaseButton>
                </div>
              </template>
              <template v-else>
                <div class="profile-row__value">
                  <span>{{ currentUser?.email || '--' }}</span>
                  <small class="profile-row__status" :class="{ 'is-pending': !currentUser?.email_verified }">
                    {{
                      currentUser?.email_verified
                        ? t('accountPage.security.emailVerified')
                        : t('accountPage.security.emailPending')
                    }}
                  </small>
                </div>
                <div class="profile-row__actions">
                  <BaseButton type="text" @click="openEmailEdit">{{ t('common.edit') }}</BaseButton>
                </div>
              </template>
            </div>
          </div>

          <div class="profile-row">
            <div class="profile-row__label">{{ t('accountPage.profile.role') }}</div>
            <div class="profile-row__value profile-row__value--roles">
              <span v-for="role in currentUser?.roles || []" :key="role" class="profile-role-chip">{{ role }}</span>
              <span v-if="!(currentUser?.roles?.length)" class="profile-role-chip is-muted">
                {{ t('accountPage.profile.defaultRole') }}
              </span>
            </div>
          </div>
        </section>
      </SectionCard>
    </AppScrollbar>

    <BaseDialog v-model:open="emailVerifyDialogOpen" :title="t('accountPage.profile.emailVerifyDialogTitle')">
      <div class="email-verify-dialog">
        <p class="email-verify-dialog__description">
          {{ t('accountPage.profile.emailVerifyDialogDescription', { email: emailDraft || '--' }) }}
        </p>
        <FormField :error="emailCodeError" :label="t('accountPage.profile.emailCodeLabel')">
          <div class="email-verify-dialog__row">
            <BaseInput
              v-model="emailCode"
              :invalid="Boolean(emailCodeError)"
              :max-length="6"
              :placeholder="t('accountPage.profile.emailCodePlaceholder')"
              @input="emailCodeError = ''"
              @keydown.enter.prevent="saveEmail"
            />
            <BaseButton
              :disabled="sendingCode || emailCodeCooldown > 0"
              :loading="sendingCode"
              type="default"
              @click="sendChangeEmailCode"
            >
              {{
                emailCodeCooldown > 0
                  ? t('accountPage.profile.emailCodeRetryAfter', { count: emailCodeCooldown })
                  : t('accountPage.profile.sendEmailCode')
              }}
            </BaseButton>
          </div>
        </FormField>
      </div>
      <template #footer>
        <div class="email-verify-dialog__footer">
          <BaseButton :disabled="sendingCode || savingEmail" type="default" @click="closeEmailVerifyDialog">
            {{ t('common.cancel') }}
          </BaseButton>
          <BaseButton :loading="savingEmail" type="primary" @click="saveEmail">
            {{ t('accountPage.profile.confirmVerifyAndSave') }}
          </BaseButton>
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

.profile-shell {
  gap: 0;
  background:
    radial-gradient(circle at top right, color-mix(in srgb, var(--color-fill-soft) 92%, transparent) 0, transparent 42%),
    var(--color-surface);
}

.email-verify-dialog__description {
  color: var(--color-text-muted);
  line-height: 1.7;
}

.profile-form {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.profile-row {
  display: grid;
  grid-template-columns: 132px minmax(0, 1fr);
  gap: 18px;
  align-items: start;
  margin-top: 12px;
  padding: 18px;
  border: 1px solid color-mix(in srgb, var(--color-border) 84%, transparent);
  border-radius: var(--radius-md);
  background:
    linear-gradient(180deg, color-mix(in srgb, var(--color-card-gradient-start) 96%, transparent) 0%, color-mix(in srgb, var(--color-card-gradient-end) 98%, transparent) 100%);
  box-shadow: var(--shadow-xs);
}

.profile-row__label {
  padding-top: 11px;
  color: var(--color-text-muted);
  font-size: 13px;
  font-weight: 600;
}

.profile-row__body {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.profile-row__body--center {
  align-items: center;
}

.profile-row__editor {
  flex: 1;
  min-width: 0;
  max-width: 420px;
}

.profile-row__editor :deep(.form-field) {
  gap: 0;
}

.profile-row__editor :deep(.form-field__label:empty) {
  display: none;
}

.profile-row__editor :deep(.form-field__error) {
  margin-top: 8px;
}

.profile-row__value {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  min-height: 40px;
  color: var(--color-text);
  font-size: 14px;
  font-weight: 600;
}

.profile-row__value small {
  color: var(--color-text-muted);
  font-size: 12px;
  font-weight: 600;
}

.profile-row__status {
  display: inline-flex;
  align-items: center;
  min-height: 24px;
  padding: 0 8px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-success) 14%, var(--color-surface) 86%);
  color: color-mix(in srgb, var(--color-success) 72%, var(--color-text) 28%);
  line-height: 1;
  border: 1px solid color-mix(in srgb, var(--color-success) 22%, transparent);
}

.profile-row__value small.is-pending {
  color: var(--color-warning);
  background: color-mix(in srgb, var(--color-warning) 12%, transparent);
  border-color: color-mix(in srgb, var(--color-warning) 20%, transparent);
}

.profile-row__value--roles {
  gap: 8px;
}

.profile-row__file-input {
  display: none;
}

.profile-row__actions {
  display: flex;
  align-items: center;
  gap: 4px;
  flex: 0 0 auto;
}

.profile-row__actions :deep(.base-button--text) {
  min-height: auto;
  padding: 6px 10px;
  border-radius: 999px;
  color: var(--color-text-muted);
}

.profile-row__actions :deep(.base-button--text:hover) {
  color: var(--color-text);
  background: color-mix(in srgb, var(--color-fill-soft) 88%, transparent);
}

.profile-role-chip {
  padding: 7px 12px;
  border: 1px solid var(--color-border);
  border-radius: 999px;
  background: var(--color-surface-soft);
  color: var(--color-text);
  font-size: 13px;
  font-weight: 600;
}

.profile-role-chip.is-muted {
  color: var(--color-text-muted);
}

.email-verify-dialog {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.email-verify-dialog :deep(.form-field) {
  gap: 10px;
}

.email-verify-dialog__row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 12px;
}

.email-verify-dialog__footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

@media (max-width: 768px) {
  .page-content {
    gap: 18px;
  }

  .profile-row {
    grid-template-columns: 88px minmax(0, 1fr);
    gap: 12px;
    margin-top: 10px;
    padding: 16px 14px;
    align-items: center;
  }

  .profile-row__label {
    padding-top: 0;
    align-self: center;
  }

  .profile-row__body {
    align-items: center;
    gap: 12px;
  }

  .profile-row__actions {
    width: auto;
    justify-content: flex-end;
    gap: 8px;
  }

  .profile-row__actions :deep(.base-button--text) {
    min-height: 34px;
    padding: 6px 12px;
  }

  .profile-row__editor {
    max-width: none;
  }

  .profile-row__value {
    min-height: auto;
  }

  .profile-row__status {
    min-height: 22px;
  }

  .email-verify-dialog__row,
  .email-verify-dialog__footer {
    flex-direction: column;
    align-items: stretch;
  }

  .email-verify-dialog__footer :deep(.base-button) {
    width: 100%;
  }
}

@media (max-width: 480px) {
  .page-content {
    gap: 16px;
  }

  .profile-row {
    grid-template-columns: 76px minmax(0, 1fr);
    padding: 14px 12px;
    border-radius: var(--radius-sm);
  }

  .profile-row__value {
    font-size: 13px;
    gap: 8px;
  }

  .profile-row__value--avatar :deep(.base-avatar) {
    width: 46px !important;
    height: 46px !important;
  }

  .email-verify-dialog__row {
    gap: 10px;
  }
}
</style>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import type { SecurityConfigPayload } from '@/types/system'
import FormField from '@/shared/components/FormField.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseInput from '@/shared/components/base/BaseInput.vue'
import BaseSwitch from '@/shared/components/base/BaseSwitch.vue'
import BaseTextarea from '@/shared/components/base/BaseTextarea.vue'

defineProps<{
  dirty: boolean
  form: SecurityConfigPayload
  saving: boolean
}>()

const emit = defineEmits<{
  reset: []
  save: []
}>()

const { t } = useI18n()

const ipListToText = (items: string[]) => items.join('\n')

const syncPolicyList = (target: string[], raw: string) => {
  const values = raw
    .split(/\r?\n|,/)
    .map(item => item.trim())
    .filter(Boolean)
  target.splice(0, target.length, ...Array.from(new Set(values)))
}
</script>

<template>
  <section class="config-section">
    <div class="config-section__header">
      <div>
        <h3>{{ t('systemConfigPage.security.title') }}</h3>
        <p>{{ t('systemConfigPage.security.description') }}</p>
      </div>
      <div class="config-section__actions">
        <BaseButton :disabled="!dirty || saving" type="default" @click="emit('reset')">{{ t('common.reset') }}</BaseButton>
        <BaseButton :disabled="!dirty" :loading="saving" type="primary" @click="emit('save')">{{ t('common.save') }}</BaseButton>
      </div>
    </div>

    <div class="config-grid">
      <article class="config-panel">
        <div class="switch-field">
          <div>
            <strong>{{ t('systemConfigPage.security.fields.allowRegister') }}</strong>
            <p>{{ t('systemConfigPage.security.allowRegisterHint') }}</p>
          </div>
          <BaseSwitch v-model="form.allow_register" />
        </div>
        <div class="switch-field">
          <div>
            <strong>{{ t('systemConfigPage.security.fields.allowPasswordReset') }}</strong>
            <p>{{ t('systemConfigPage.security.allowPasswordResetHint') }}</p>
          </div>
          <BaseSwitch v-model="form.allow_password_reset" />
        </div>
        <FormField :label="t('systemConfigPage.security.fields.passwordMinLength')">
          <BaseInput v-model="form.password_min_length" :min="6" type="number" />
        </FormField>
        <div class="switch-group">
          <div class="switch-field">
            <span>{{ t('systemConfigPage.security.fields.requireUppercase') }}</span>
            <BaseSwitch v-model="form.require_uppercase" />
          </div>
          <div class="switch-field">
            <span>{{ t('systemConfigPage.security.fields.requireLowercase') }}</span>
            <BaseSwitch v-model="form.require_lowercase" />
          </div>
          <div class="switch-field">
            <span>{{ t('systemConfigPage.security.fields.requireDigit') }}</span>
            <BaseSwitch v-model="form.require_digit" />
          </div>
        </div>
        <div class="switch-field">
          <span>{{ t('systemConfigPage.security.fields.force2FAForAdmins') }}</span>
          <BaseSwitch v-model="form.force_2fa_for_admins" />
        </div>
        <div class="switch-field">
          <span>{{ t('systemConfigPage.security.fields.requireVerifiedEmailForLogin') }}</span>
          <BaseSwitch v-model="form.require_verified_email_for_login" />
        </div>
      </article>
      <article class="config-panel">
        <FormField :label="t('systemConfigPage.security.fields.sessionMaxDevices')">
          <BaseInput v-model="form.session_max_devices" :min="1" type="number" />
        </FormField>
        <FormField :label="t('systemConfigPage.security.fields.sessionIdleTimeoutMinutes')">
          <BaseInput v-model="form.session_idle_timeout_minutes" :min="5" type="number" />
        </FormField>
        <div class="switch-field">
          <span>{{ t('systemConfigPage.security.fields.notifyOnNewDeviceLogin') }}</span>
          <BaseSwitch v-model="form.notify_on_new_device_login" />
        </div>
        <FormField :label="t('systemConfigPage.security.fields.verificationCodeTTLMinutes')">
          <BaseInput v-model="form.verification_code_ttl_minutes" :min="1" type="number" />
        </FormField>
        <FormField :label="t('systemConfigPage.security.fields.emailCodeRateLimitSeconds')">
          <BaseInput v-model="form.email_code_rate_limit_seconds" :min="10" type="number" />
        </FormField>
        <FormField :label="t('systemConfigPage.security.fields.inactiveFreezeDays')">
          <BaseInput v-model="form.inactive_freeze_days" :min="0" type="number" />
        </FormField>
        <FormField :label="t('systemConfigPage.security.fields.loginMaxFailures')">
          <BaseInput v-model="form.login_max_failures" :min="1" type="number" />
        </FormField>
        <FormField :label="t('systemConfigPage.security.fields.loginLockMinutes')">
          <BaseInput v-model="form.login_lock_minutes" :min="1" type="number" />
        </FormField>
        <div class="switch-field">
          <div>
            <strong>{{ t('systemConfigPage.security.fields.enableIPWhitelist') }}</strong>
            <p>{{ t('systemConfigPage.security.enableIPWhitelistHint') }}</p>
          </div>
          <BaseSwitch v-model="form.enable_ip_whitelist" />
        </div>
        <FormField :label="t('systemConfigPage.security.fields.ipWhitelist')">
          <BaseTextarea
            :model-value="ipListToText(form.ip_whitelist)"
            :rows="4"
            @update:model-value="syncPolicyList(form.ip_whitelist, $event)"
          />
        </FormField>
        <FormField :label="t('systemConfigPage.security.fields.ipBlacklist')">
          <BaseTextarea
            :model-value="ipListToText(form.ip_blacklist)"
            :rows="4"
            @update:model-value="syncPolicyList(form.ip_blacklist, $event)"
          />
        </FormField>
      </article>
    </div>
  </section>
</template>

<style scoped>
.config-section {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.config-section__header,
.switch-field {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.config-section__header h3 {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
}

.config-section__header p,
.switch-field p {
  margin: 8px 0 0;
  color: var(--color-text-muted);
  line-height: 1.7;
}

.config-section__actions {
  display: flex;
  gap: 12px;
}

.config-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.config-panel {
  padding: 20px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: linear-gradient(180deg, var(--color-card-gradient-start) 0%, var(--color-card-gradient-end) 100%);
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.switch-field strong,
.switch-field span {
  font-size: 14px;
  font-weight: 700;
  color: var(--color-text);
}

.switch-group {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

@media (max-width: 768px) {
  .config-section__header,
  .switch-field {
    flex-direction: column;
  }

  .config-section__actions {
    width: 100%;
    flex-direction: column-reverse;
  }

  .config-grid {
    grid-template-columns: 1fr;
  }
}
</style>

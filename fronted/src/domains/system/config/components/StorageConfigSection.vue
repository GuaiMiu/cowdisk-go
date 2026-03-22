<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import type { StorageConfigPayload } from '@/types/system'
import FormField from '@/shared/components/FormField.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseInput from '@/shared/components/base/BaseInput.vue'
import BaseSelect from '@/shared/components/base/BaseSelect.vue'
import BaseSwitch from '@/shared/components/base/BaseSwitch.vue'

defineProps<{
  dirty: boolean
  form: StorageConfigPayload
  saving: boolean
}>()

const emit = defineEmits<{
  reset: []
  save: []
}>()

const { t } = useI18n()

const storageDriverOptions = computed(() => [
  { label: t('systemConfigPage.storage.drivers.local'), value: 'local' },
  { label: t('systemConfigPage.storage.drivers.s3'), value: 's3' },
  { label: t('systemConfigPage.storage.drivers.minio'), value: 'minio' },
  { label: t('systemConfigPage.storage.drivers.oss'), value: 'oss' },
])
</script>

<template>
  <section class="config-section">
    <div class="config-section__header">
      <div>
        <h3>{{ t('systemConfigPage.storage.title') }}</h3>
        <p>{{ t('systemConfigPage.storage.description') }}</p>
      </div>
      <div class="config-section__actions">
        <BaseButton :disabled="!dirty || saving" type="default" @click="emit('reset')">{{ t('common.reset') }}</BaseButton>
        <BaseButton :disabled="!dirty" :loading="saving" type="primary" @click="emit('save')">{{ t('common.save') }}</BaseButton>
      </div>
    </div>

    <div class="config-grid">
      <article class="config-panel">
        <FormField :label="t('systemConfigPage.storage.fields.driver')">
          <BaseSelect v-model="form.default_driver" :options="storageDriverOptions" />
        </FormField>
        <FormField :label="t('systemConfigPage.storage.fields.quota')">
          <BaseInput v-model="form.default_quota_gb" :min="1" type="number" />
        </FormField>
      </article>
      <article class="config-panel">
        <FormField :label="t('systemConfigPage.storage.fields.retention')">
          <BaseInput v-model="form.recycle_retention_days" :min="1" type="number" />
        </FormField>
        <div class="switch-field">
          <div>
            <strong>{{ t('systemConfigPage.storage.fields.autoCleanup') }}</strong>
            <p>{{ t('systemConfigPage.storage.autoCleanupHint') }}</p>
          </div>
          <BaseSwitch v-model="form.enable_auto_cleanup" />
        </div>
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

.switch-field strong {
  font-size: 14px;
  font-weight: 700;
  color: var(--color-text);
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

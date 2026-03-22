<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import type { UploadConfigPayload } from '@/types/system'
import FormField from '@/shared/components/FormField.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseInput from '@/shared/components/base/BaseInput.vue'
import BaseSelect from '@/shared/components/base/BaseSelect.vue'
import BaseSwitch from '@/shared/components/base/BaseSwitch.vue'
import BaseTextarea from '@/shared/components/base/BaseTextarea.vue'

defineProps<{
  dirty: boolean
  form: UploadConfigPayload
  saving: boolean
}>()

const emit = defineEmits<{
  reset: []
  save: []
}>()

const { t } = useI18n()

const conflictPolicyOptions = computed(() => [
  { label: t('systemConfigPage.upload.conflictPolicy.rename'), value: 'rename' },
  { label: t('systemConfigPage.upload.conflictPolicy.overwrite'), value: 'overwrite' },
  { label: t('systemConfigPage.upload.conflictPolicy.reject'), value: 'reject' },
])
</script>

<template>
  <section class="config-section">
    <div class="config-section__header">
      <div>
        <h3>{{ t('systemConfigPage.upload.title') }}</h3>
        <p>{{ t('systemConfigPage.upload.description') }}</p>
      </div>
      <div class="config-section__actions">
        <BaseButton :disabled="!dirty || saving" type="default" @click="emit('reset')">{{ t('common.reset') }}</BaseButton>
        <BaseButton :disabled="!dirty" :loading="saving" type="primary" @click="emit('save')">{{ t('common.save') }}</BaseButton>
      </div>
    </div>

    <div class="config-grid">
      <article class="config-panel">
        <FormField :label="t('systemConfigPage.upload.fields.maxFileSize')">
          <BaseInput v-model="form.max_file_size_mb" :min="1" type="number" />
        </FormField>
        <FormField :label="t('systemConfigPage.upload.fields.chunkSize')">
          <BaseInput v-model="form.chunk_size_mb" :min="1" type="number" />
        </FormField>
        <FormField :label="t('systemConfigPage.upload.fields.chunkThreshold')">
          <BaseInput v-model="form.chunk_threshold_mb" :min="1" type="number" />
        </FormField>
      </article>
      <article class="config-panel">
        <div class="switch-field">
          <div>
            <strong>{{ t('systemConfigPage.upload.fields.enableResumeUpload') }}</strong>
            <p>{{ t('systemConfigPage.upload.enableResumeUploadHint') }}</p>
          </div>
          <BaseSwitch v-model="form.enable_resume_upload" />
        </div>
        <FormField :label="t('systemConfigPage.upload.fields.userUploadConcurrency')">
          <BaseInput v-model="form.user_upload_concurrency" :min="1" type="number" />
        </FormField>
        <div class="switch-field">
          <div>
            <strong>{{ t('systemConfigPage.upload.fields.enableInstantUpload') }}</strong>
            <p>{{ t('systemConfigPage.upload.enableInstantUploadHint') }}</p>
          </div>
          <BaseSwitch v-model="form.enable_instant_upload" />
        </div>
      </article>
      <article class="config-panel">
        <FormField :label="t('systemConfigPage.upload.fields.allowedFileTypes')">
          <BaseTextarea
            :model-value="form.allowed_file_types.join(', ')"
            :placeholder="t('systemConfigPage.upload.fileTypesPlaceholder')"
            :rows="3"
            @update:model-value="form.allowed_file_types = String($event).split(',').map((item) => item.trim()).filter(Boolean)"
          />
        </FormField>
        <FormField :label="t('systemConfigPage.upload.fields.blockedFileTypes')">
          <BaseTextarea
            :model-value="form.blocked_file_types.join(', ')"
            :placeholder="t('systemConfigPage.upload.fileTypesPlaceholder')"
            :rows="3"
            @update:model-value="form.blocked_file_types = String($event).split(',').map((item) => item.trim()).filter(Boolean)"
          />
        </FormField>
        <FormField :label="t('systemConfigPage.upload.fields.nameConflictPolicy')">
          <BaseSelect v-model="form.name_conflict_policy" :options="conflictPolicyOptions" />
        </FormField>
        <FormField :label="t('systemConfigPage.upload.fields.uploadSessionTTL')">
          <BaseInput v-model="form.upload_session_ttl_minutes" :min="5" type="number" />
        </FormField>
        <FormField :label="t('systemConfigPage.upload.fields.cleanupHours')">
          <BaseInput v-model="form.incomplete_upload_cleanup_hours" :min="1" type="number" />
        </FormField>
        <FormField :label="t('systemConfigPage.upload.fields.batchUploadFileLimit')">
          <BaseInput v-model="form.batch_upload_file_limit" :min="1" type="number" />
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

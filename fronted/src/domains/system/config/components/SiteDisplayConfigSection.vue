<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import type { SiteDisplayConfigPayload } from '@/types/system'
import FormField from '@/shared/components/FormField.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseInput from '@/shared/components/base/BaseInput.vue'
import BaseTextarea from '@/shared/components/base/BaseTextarea.vue'

defineProps<{
  dirty: boolean
  form: SiteDisplayConfigPayload
  saving: boolean
}>()

const emit = defineEmits<{
  reset: []
  save: []
}>()

const { t } = useI18n()
</script>

<template>
  <section class="config-section">
    <div class="config-section__header">
      <div>
        <h3>{{ t('systemConfigPage.siteDisplay.title') }}</h3>
        <p>{{ t('systemConfigPage.siteDisplay.description') }}</p>
      </div>
      <div class="config-section__actions">
        <BaseButton :disabled="!dirty || saving" type="default" @click="emit('reset')">{{ t('common.reset') }}</BaseButton>
        <BaseButton :disabled="!dirty" :loading="saving" type="primary" @click="emit('save')">{{ t('common.save') }}</BaseButton>
      </div>
    </div>

    <div class="config-grid">
      <article class="config-panel">
        <FormField :label="t('systemConfigPage.siteDisplay.fields.siteName')">
          <BaseInput v-model="form.site_name" />
        </FormField>
        <FormField :label="t('systemConfigPage.siteDisplay.fields.browserTitle')">
          <BaseInput v-model="form.browser_title" />
        </FormField>
        <FormField :label="t('systemConfigPage.siteDisplay.fields.logoUrl')">
          <BaseInput v-model="form.logo_url" />
        </FormField>
        <FormField :label="t('systemConfigPage.siteDisplay.fields.faviconUrl')">
          <BaseInput v-model="form.favicon_url" />
        </FormField>
        <FormField :label="t('systemConfigPage.siteDisplay.fields.primaryColor')">
          <BaseInput v-model="form.primary_color" />
        </FormField>
      </article>
      <article class="config-panel">
        <FormField :label="t('systemConfigPage.siteDisplay.fields.loginTitle')">
          <BaseInput v-model="form.login_title" />
        </FormField>
        <FormField :label="t('systemConfigPage.siteDisplay.fields.loginSubtitle')">
          <BaseTextarea v-model="form.login_subtitle" :rows="4" />
        </FormField>
        <FormField :label="t('systemConfigPage.siteDisplay.fields.loginBackgroundUrl')">
          <BaseInput v-model="form.login_background_url" />
        </FormField>
        <FormField :label="t('systemConfigPage.siteDisplay.fields.copyrightText')">
          <BaseTextarea v-model="form.copyright_text" :rows="3" />
        </FormField>
        <FormField :label="t('systemConfigPage.siteDisplay.fields.footerExtraText')">
          <BaseTextarea v-model="form.footer_extra_text" :rows="3" />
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

.config-section__header {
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

.config-section__header p {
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

@media (max-width: 768px) {
  .config-section__header {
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

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import { usePreferencesStore } from '@/domains/identity/stores/preferences'
import { getUserPreferences, updateUserPreferences } from '@/domains/identity/api/auth'
import type { UserPreferences } from '@/types/auth'
import type { AppLocale } from '@/i18n'
import { resolveRequestErrorMessage } from '@/shared/api/error'
import AppScrollbar from '@/shared/components/AppScrollbar.vue'
import FormField from '@/shared/components/FormField.vue'
import PageHeader from '@/shared/components/PageHeader.vue'
import SectionCard from '@/shared/components/SectionCard.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseSelect from '@/shared/components/base/BaseSelect.vue'
import { notification } from '@/shared/utils/feedback'
import type { AppTheme } from '@/shared/utils/theme'

const { t } = useI18n()
const preferencesStore = usePreferencesStore()

const loading = ref(false)
const saving = ref(false)
const initialPreferences = ref<UserPreferences | null>(null)
const form = reactive<UserPreferences>({
  timezone: 'Asia/Shanghai',
  list_density: 'comfortable',
  default_home: 'dashboard',
})

const timezoneOptions = [
  { label: 'Asia/Shanghai (UTC+8)', value: 'Asia/Shanghai' },
  { label: 'UTC', value: 'UTC' },
] as const

const densityOptions = [
  { label: t('accountPage.preferences.densityComfortable'), value: 'comfortable' },
  { label: t('accountPage.preferences.densityCompact'), value: 'compact' },
] as const

const homeOptions = [
  { label: t('accountPage.preferences.homeDashboard'), value: 'dashboard' },
  { label: t('accountPage.preferences.homeFiles'), value: 'files' },
  { label: t('accountPage.preferences.homeSharedLinks'), value: 'shared-links' },
  { label: t('accountPage.preferences.homeRecycleBin'), value: 'recycle-bin' },
] as const

const isDirty = computed(() => {
  if (!initialPreferences.value) {
    return false
  }
  return (
    form.timezone !== initialPreferences.value.timezone ||
    form.list_density !== initialPreferences.value.list_density ||
    form.default_home !== initialPreferences.value.default_home
  )
})

const applyPreferences = (data: UserPreferences) => {
  form.timezone = data.timezone
  form.list_density = data.list_density
  form.default_home = data.default_home
}

const snapshotPreferences = (): UserPreferences => ({
  timezone: form.timezone,
  list_density: form.list_density,
  default_home: form.default_home,
})

const loadPreferences = async () => {
  loading.value = true
  try {
    const data = await getUserPreferences()
    applyPreferences(data)
    initialPreferences.value = data
  } catch (error) {
    notification.error(
      t('accountPage.preferences.loadFailedTitle'),
      resolveRequestErrorMessage(error, t('accountPage.preferences.loadFailedDescription')),
    )
  } finally {
    loading.value = false
  }
}

const resetPreferences = () => {
  if (!initialPreferences.value) {
    return
  }
  // 重置始终回到最近一次成功保存的服务端状态，避免本地临时修改残留。
  applyPreferences(initialPreferences.value)
}

const savePreferences = async () => {
  saving.value = true
  try {
    const data = await updateUserPreferences(snapshotPreferences())
    applyPreferences(data)
    initialPreferences.value = data
    notification.success(
      t('accountPage.preferences.saveSuccessTitle'),
      t('accountPage.preferences.saveSuccessDescription'),
    )
  } catch (error) {
    notification.error(
      t('accountPage.preferences.saveFailedTitle'),
      resolveRequestErrorMessage(error, t('accountPage.preferences.saveFailedDescription')),
    )
  } finally {
    saving.value = false
  }
}

const updateRuntimeLocale = (value: string | number) => {
  // 下拉组件统一返回 string | number，这里显式收窄到语言枚举，避免模板层散落断言。
  preferencesStore.setRuntimeLocale(value as AppLocale)
}

const updateRuntimeTheme = (value: string | number) => {
  // 主题即时切换仍走统一偏好 store，模板只负责透传选择结果。
  preferencesStore.setRuntimeTheme(value as AppTheme)
}

onMounted(() => {
  void loadPreferences()
})
</script>

<template>
  <div class="page-content">
    <PageHeader :description="t('page.preferences.description')" :title="t('page.preferences.title')" />

    <AppScrollbar axis="y" class="page-content__scrollbar">
      <SectionCard class="preferences-shell">
        <section class="preferences-section">
          <div class="preferences-grid">
            <article class="preferences-panel">
              <div class="preferences-panel__header">
                <h3>{{ t('accountPage.preferences.titleRuntimeLocale') }}</h3>
                <p>{{ t('accountPage.preferences.descriptionRuntimeLocale') }}</p>
              </div>
              <FormField :label="t('accountPage.preferences.labelLocale')">
                <BaseSelect
                  :model-value="preferencesStore.currentLocale"
                  :options="[
                    { label: t('accountPage.preferences.localeZhCn'), value: 'zh-CN' },
                    { label: t('accountPage.preferences.localeEnUs'), value: 'en-US' },
                  ]"
                  @update:model-value="updateRuntimeLocale"
                />
              </FormField>
            </article>

            <article class="preferences-panel">
              <div class="preferences-panel__header">
                <h3>{{ t('accountPage.preferences.titleRuntimeTheme') }}</h3>
                <p>{{ t('accountPage.preferences.descriptionRuntimeTheme') }}</p>
              </div>
              <FormField :label="t('accountPage.preferences.labelTheme')">
                <BaseSelect
                  :model-value="preferencesStore.currentTheme"
                  :options="[
                    { label: t('accountPage.preferences.themeSystem'), value: 'system' },
                    { label: t('accountPage.preferences.themeLight'), value: 'light' },
                    { label: t('accountPage.preferences.themeDark'), value: 'dark' },
                  ]"
                  @update:model-value="updateRuntimeTheme"
                />
              </FormField>
            </article>
          </div>
        </section>

        <section class="preferences-section">
          <div class="preferences-overview">
            <div class="preferences-overview__copy">
              <h2 class="preferences-section__title">{{ t('accountPage.preferences.titleAccountPreferences') }}</h2>
              <p class="preferences-section__description">{{ t('accountPage.preferences.descriptionAccountPreferences') }}</p>
            </div>
            <div class="preferences-overview__actions">
              <BaseButton :disabled="!isDirty || saving" type="default" @click="resetPreferences">重置</BaseButton>
              <BaseButton :disabled="!isDirty" :loading="saving" type="primary" @click="savePreferences">
                {{ t('accountPage.preferences.savePreferences') }}
              </BaseButton>
            </div>
          </div>
        </section>

        <section class="preferences-section">
          <div class="preferences-grid">
            <article class="preferences-panel">
              <div class="preferences-panel__header">
                <h3>{{ t('accountPage.preferences.titleTimezone') }}</h3>
                <p>{{ t('accountPage.preferences.descriptionTimezone') }}</p>
              </div>
              <FormField :label="t('accountPage.preferences.labelTimezone')">
                <BaseSelect v-model="form.timezone" :disabled="loading" :options="[...timezoneOptions]" />
              </FormField>
            </article>

            <article class="preferences-panel">
              <div class="preferences-panel__header">
                <h3>{{ t('accountPage.preferences.titleListDensity') }}</h3>
                <p>{{ t('accountPage.preferences.descriptionListDensity') }}</p>
              </div>
              <FormField :label="t('accountPage.preferences.labelListDensity')">
                <BaseSelect v-model="form.list_density" :disabled="loading" :options="[...densityOptions]" />
              </FormField>
            </article>
          </div>
        </section>

        <section class="preferences-section">
          <div class="preferences-home">
            <div class="preferences-home__copy">
              <h2 class="preferences-section__title">{{ t('accountPage.preferences.titleDefaultHome') }}</h2>
              <p class="preferences-section__description">{{ t('accountPage.preferences.descriptionDefaultHome') }}</p>
            </div>
            <FormField :label="t('accountPage.preferences.labelDefaultHome')">
              <BaseSelect v-model="form.default_home" :disabled="loading" :options="[...homeOptions]" />
            </FormField>
          </div>
        </section>
      </SectionCard>
    </AppScrollbar>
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

.preferences-shell {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.preferences-section {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.preferences-section + .preferences-section {
  margin-top: 26px;
  padding-top: 26px;
  border-top: 1px solid color-mix(in srgb, var(--color-border) 78%, transparent);
}

.preferences-overview {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.preferences-overview__copy,
.preferences-home__copy,
.preferences-panel__header {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.preferences-overview__actions {
  flex: 0 0 auto;
  display: flex;
  gap: 12px;
}

.preferences-section__title,
.preferences-panel__header h3 {
  font-size: 18px;
  font-weight: 700;
}

.preferences-section__description,
.preferences-panel__header p {
  color: var(--color-text-muted);
  line-height: 1.7;
}

.preferences-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.preferences-panel {
  min-height: 188px;
  padding: 20px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: linear-gradient(180deg, var(--color-card-gradient-start) 0%, var(--color-card-gradient-end) 100%);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 18px;
}

.preferences-home {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 280px;
  gap: 20px;
  align-items: end;
}

@media (max-width: 768px) {
  .preferences-overview {
    flex-direction: column;
  }

  .preferences-overview__actions {
    width: 100%;
    flex-direction: column-reverse;
  }

  .preferences-grid,
  .preferences-home {
    grid-template-columns: 1fr;
  }
}
</style>



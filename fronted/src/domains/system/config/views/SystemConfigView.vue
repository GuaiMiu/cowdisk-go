<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import {
  getSystemConfig,
  updateSecurityConfig,
  updateSiteDisplayConfig,
  updateStorageConfig,
  updateUploadConfig,
} from '@/domains/system/config/api/config'
import SecurityConfigSection from '@/domains/system/config/components/SecurityConfigSection.vue'
import SiteDisplayConfigSection from '@/domains/system/config/components/SiteDisplayConfigSection.vue'
import StorageConfigSection from '@/domains/system/config/components/StorageConfigSection.vue'
import SystemConfigTabs from '@/domains/system/config/components/SystemConfigTabs.vue'
import UploadConfigSection from '@/domains/system/config/components/UploadConfigSection.vue'
import type {
  SecurityConfigPayload,
  SiteDisplayConfigPayload,
  StorageConfigPayload,
  SystemConfigPayload,
  UploadConfigPayload,
} from '@/types/system'
import { resolveRequestErrorMessage } from '@/shared/api/error'
import AppScrollbar from '@/shared/components/AppScrollbar.vue'
import PageHeader from '@/shared/components/PageHeader.vue'
import SectionCard from '@/shared/components/SectionCard.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import { notification } from '@/shared/utils/feedback'

type TabKey = 'storage' | 'security' | 'upload' | 'siteDisplay'

const { t } = useI18n()

const loading = ref(false)
const activeTab = ref<TabKey>('storage')
const savingMap = reactive<Record<TabKey, boolean>>({
  storage: false,
  security: false,
  upload: false,
  siteDisplay: false,
})

const storageForm = reactive<StorageConfigPayload>({
  default_driver: 'local',
  default_quota_gb: 10,
  recycle_retention_days: 30,
  enable_auto_cleanup: true,
})

const securityForm = reactive<SecurityConfigPayload>({
  allow_register: true,
  allow_password_reset: true,
  password_min_length: 8,
  require_uppercase: true,
  require_lowercase: true,
  require_digit: true,
  session_max_devices: 5,
  session_idle_timeout_minutes: 120,
  notify_on_new_device_login: true,
  verification_code_ttl_minutes: 10,
  email_code_rate_limit_seconds: 60,
  force_2fa_for_admins: false,
  require_verified_email_for_login: false,
  inactive_freeze_days: 0,
  enable_ip_whitelist: false,
  ip_whitelist: [],
  ip_blacklist: [],
  login_max_failures: 5,
  login_lock_minutes: 60,
})

const uploadForm = reactive<UploadConfigPayload>({
  max_file_size_mb: 1024,
  chunk_size_mb: 8,
  chunk_threshold_mb: 32,
  enable_resume_upload: true,
  user_upload_concurrency: 3,
  allowed_file_types: [],
  blocked_file_types: [],
  name_conflict_policy: 'rename',
  enable_instant_upload: true,
  upload_session_ttl_minutes: 1440,
  incomplete_upload_cleanup_hours: 72,
  batch_upload_file_limit: 100,
})

const siteDisplayForm = reactive<SiteDisplayConfigPayload>({
  site_name: 'CowDisk',
  browser_title: 'CowDisk',
  favicon_url: '',
  copyright_text: '',
  footer_extra_text: '',
  login_title: 'CowDisk Admin',
  login_subtitle: 'Secure file collaboration workspace',
  login_background_url: '',
  logo_url: '',
  primary_color: '#2563eb',
})

const initialConfig = ref<SystemConfigPayload | null>(null)

const tabs = computed<Array<{ key: TabKey; label: string }>>(() => [
  { key: 'storage', label: t('systemConfigPage.tabs.storage') },
  { key: 'security', label: t('systemConfigPage.tabs.security') },
  { key: 'upload', label: t('systemConfigPage.tabs.upload') },
  { key: 'siteDisplay', label: t('systemConfigPage.tabs.siteDisplay') },
])

const applyConfig = (config: SystemConfigPayload) => {
  Object.assign(storageForm, config.storage)
  Object.assign(securityForm, config.security)
  Object.assign(uploadForm, config.upload)
  Object.assign(siteDisplayForm, config.site_display)
}

const snapshotConfig = (): SystemConfigPayload => ({
  storage: { ...storageForm },
  security: { ...securityForm },
  upload: {
    ...uploadForm,
  },
  site_display: { ...siteDisplayForm },
})

const isStorageDirty = computed(() => initialConfig.value !== null && JSON.stringify(storageForm) !== JSON.stringify(initialConfig.value.storage))
const isSecurityDirty = computed(() => initialConfig.value !== null && JSON.stringify(securityForm) !== JSON.stringify(initialConfig.value.security))
const isUploadDirty = computed(() => {
  if (!initialConfig.value) {
    return false
  }
  return JSON.stringify({
    ...uploadForm,
  }) !== JSON.stringify(initialConfig.value.upload)
})
const isSiteDisplayDirty = computed(() => initialConfig.value !== null && JSON.stringify(siteDisplayForm) !== JSON.stringify(initialConfig.value.site_display))

const loadConfig = async () => {
  loading.value = true
  try {
    const data = await getSystemConfig()
    applyConfig(data)
    initialConfig.value = data
  } catch (error) {
    notification.error(
      t('systemConfigPage.messages.loadFailedTitle'),
      resolveRequestErrorMessage(error, t('systemConfigPage.messages.loadFailedDescription')),
    )
  } finally {
    loading.value = false
  }
}

const resetTab = (tab: TabKey) => {
  if (!initialConfig.value) {
    return
  }
  if (tab === 'storage') {
    Object.assign(storageForm, initialConfig.value.storage)
    return
  }
  if (tab === 'security') {
    Object.assign(securityForm, initialConfig.value.security)
    return
  }
  if (tab === 'upload') {
    Object.assign(uploadForm, initialConfig.value.upload)
    return
  }
  Object.assign(siteDisplayForm, initialConfig.value.site_display)
}

const saveStorage = async () => {
  savingMap.storage = true
  try {
    const data = await updateStorageConfig({ ...storageForm })
    Object.assign(storageForm, data)
    initialConfig.value = { ...(initialConfig.value || snapshotConfig()), storage: data }
    notification.success(t('systemConfigPage.messages.saveSuccessTitle'), t('systemConfigPage.messages.storageSaved'))
  } catch (error) {
    notification.error(
      t('systemConfigPage.messages.saveFailedTitle'),
      resolveRequestErrorMessage(error, t('systemConfigPage.messages.saveFailedDescription')),
    )
  } finally {
    savingMap.storage = false
  }
}

const saveSecurity = async () => {
  savingMap.security = true
  try {
    const data = await updateSecurityConfig({ ...securityForm })
    Object.assign(securityForm, data)
    initialConfig.value = { ...(initialConfig.value || snapshotConfig()), security: data }
    notification.success(t('systemConfigPage.messages.saveSuccessTitle'), t('systemConfigPage.messages.securitySaved'))
  } catch (error) {
    notification.error(
      t('systemConfigPage.messages.saveFailedTitle'),
      resolveRequestErrorMessage(error, t('systemConfigPage.messages.saveFailedDescription')),
    )
  } finally {
    savingMap.security = false
  }
}

const saveUpload = async () => {
  savingMap.upload = true
  try {
    const data = await updateUploadConfig({ ...uploadForm })
    Object.assign(uploadForm, data)
    initialConfig.value = { ...(initialConfig.value || snapshotConfig()), upload: data }
    notification.success(t('systemConfigPage.messages.saveSuccessTitle'), t('systemConfigPage.messages.uploadSaved'))
  } catch (error) {
    notification.error(
      t('systemConfigPage.messages.saveFailedTitle'),
      resolveRequestErrorMessage(error, t('systemConfigPage.messages.saveFailedDescription')),
    )
  } finally {
    savingMap.upload = false
  }
}

const saveSiteDisplay = async () => {
  savingMap.siteDisplay = true
  try {
    const data = await updateSiteDisplayConfig({ ...siteDisplayForm })
    Object.assign(siteDisplayForm, data)
    initialConfig.value = { ...(initialConfig.value || snapshotConfig()), site_display: data }
    notification.success(t('systemConfigPage.messages.saveSuccessTitle'), t('systemConfigPage.messages.siteDisplaySaved'))
  } catch (error) {
    notification.error(
      t('systemConfigPage.messages.saveFailedTitle'),
      resolveRequestErrorMessage(error, t('systemConfigPage.messages.saveFailedDescription')),
    )
  } finally {
    savingMap.siteDisplay = false
  }
}

onMounted(() => {
  void loadConfig()
})
</script>

<template>
  <div class="page-content">
    <PageHeader :description="t('page.systemConfig.description')" :title="t('page.systemConfig.title')">
      <template #actions>
        <BaseButton :loading="loading" type="default" @click="loadConfig">{{ t('common.refresh') }}</BaseButton>
      </template>
    </PageHeader>

    <AppScrollbar axis="y" class="page-content__scrollbar">
      <SectionCard class="config-shell">
        <SystemConfigTabs :active-tab="activeTab" :tabs="tabs" @change="activeTab = $event" />

        <StorageConfigSection
          v-if="activeTab === 'storage'"
          :dirty="isStorageDirty"
          :form="storageForm"
          :saving="savingMap.storage"
          @reset="resetTab('storage')"
          @save="saveStorage"
        />

        <SecurityConfigSection
          v-else-if="activeTab === 'security'"
          :dirty="isSecurityDirty"
          :form="securityForm"
          :saving="savingMap.security"
          @reset="resetTab('security')"
          @save="saveSecurity"
        />

        <UploadConfigSection
          v-else-if="activeTab === 'upload'"
          :dirty="isUploadDirty"
          :form="uploadForm"
          :saving="savingMap.upload"
          @reset="resetTab('upload')"
          @save="saveUpload"
        />

        <SiteDisplayConfigSection
          v-else
          :dirty="isSiteDisplayDirty"
          :form="siteDisplayForm"
          :saving="savingMap.siteDisplay"
          @reset="resetTab('siteDisplay')"
          @save="saveSiteDisplay"
        />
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

.config-shell {
  display: flex;
  flex-direction: column;
  gap: 26px;
}
</style>

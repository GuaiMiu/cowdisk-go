<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import { getSystemInfo } from '@/domains/system/info/api/info'
import type { SystemInfoPayload } from '@/types/system'
import { resolveRequestErrorMessage } from '@/shared/api/error'
import AppScrollbar from '@/shared/components/AppScrollbar.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseSelect from '@/shared/components/base/BaseSelect.vue'
import PageHeader from '@/shared/components/PageHeader.vue'
import SectionCard from '@/shared/components/SectionCard.vue'
import { notification } from '@/shared/utils/feedback'

const { t } = useI18n()
const loading = ref(false)
const systemInfo = ref<SystemInfoPayload | null>(null)
const refreshInterval = ref<string | number>('off')
const refreshTimer = ref<number | null>(null)

const refreshOptions = computed(() => {
  return [
    { label: t('systemInfoPage.autoRefresh.off'), value: 'off' },
    { label: t('systemInfoPage.autoRefresh.every1Second'), value: 1_000 },
    { label: t('systemInfoPage.autoRefresh.every5Seconds'), value: 5_000 },
    { label: t('systemInfoPage.autoRefresh.every10Seconds'), value: 10_000 },
  ]
})

const runtimeItems = computed(() => {
  if (!systemInfo.value) {
    return []
  }

  return [
    { label: t('systemInfoPage.runtime.goVersion'), value: systemInfo.value.runtime.go_version },
    { label: t('systemInfoPage.runtime.platform'), value: `${systemInfo.value.runtime.goos} / ${systemInfo.value.runtime.goarch}` },
    { label: t('systemInfoPage.runtime.heapAlloc'), value: t('systemInfoPage.runtime.memoryValue', { value: systemInfo.value.runtime.heap_alloc_mb }) },
    { label: t('systemInfoPage.runtime.runtimeSystem'), value: t('systemInfoPage.runtime.memoryValue', { value: systemInfo.value.runtime.runtime_system_mb }) },
  ]
})

const hostItems = computed(() => {
  if (!systemInfo.value) {
    return []
  }

  return [
    { label: t('systemInfoPage.host.hostname'), value: systemInfo.value.host.hostname || '--' },
    { label: t('systemInfoPage.host.platform'), value: systemInfo.value.host.platform || '--' },
    { label: t('systemInfoPage.host.platformVersion'), value: systemInfo.value.host.platform_version || '--' },
    { label: t('systemInfoPage.host.kernelVersion'), value: systemInfo.value.host.kernel_version || '--' },
  ]
})

const resourceItems = computed(() => {
  if (!systemInfo.value) {
    return []
  }

  return [
    { label: t('systemInfoPage.resource.cpu'), value: String(systemInfo.value.resource.num_cpu) },
    { label: t('systemInfoPage.resource.cpuUsage'), value: systemInfo.value.resource.cpu_usage_percent || '--' },
    { label: t('systemInfoPage.resource.memoryTotal'), value: t('systemInfoPage.resource.memoryValue', { value: systemInfo.value.resource.memory_total_mb }) },
    { label: t('systemInfoPage.resource.memoryAvailable'), value: t('systemInfoPage.resource.memoryValue', { value: systemInfo.value.resource.memory_available_mb }) },
    { label: t('systemInfoPage.resource.memoryUsed'), value: t('systemInfoPage.resource.memoryValue', { value: systemInfo.value.resource.memory_used_mb }) },
  ]
})

const appItems = computed(() => {
  if (!systemInfo.value) {
    return []
  }

  return [
    { label: t('systemInfoPage.app.name'), value: systemInfo.value.app.name },
    { label: t('systemInfoPage.app.mode'), value: systemInfo.value.app.gin_mode },
    { label: t('systemInfoPage.app.driver'), value: systemInfo.value.app.db_driver },
    { label: t('systemInfoPage.app.startedAt'), value: systemInfo.value.app.started_at },
    { label: t('systemInfoPage.app.serverTime'), value: systemInfo.value.app.server_time },
    { label: t('systemInfoPage.app.uptime'), value: t('systemInfoPage.app.uptimeValue', { seconds: systemInfo.value.app.uptime_seconds }) },
  ]
})

const dependencyItems = computed(() => {
  if (!systemInfo.value) {
    return []
  }

  return [
    {
      key: 'database',
      title: t('systemInfoPage.dependencies.database'),
      status: systemInfo.value.database.status,
      enabled: systemInfo.value.database.enabled,
      message: systemInfo.value.database.message,
    },
    {
      key: 'redis',
      title: t('systemInfoPage.dependencies.redis'),
      status: systemInfo.value.redis.status,
      enabled: systemInfo.value.redis.enabled,
      message: systemInfo.value.redis.message,
    },
  ]
})

const statusToneMap: Record<string, 'danger' | 'neutral' | 'success'> = {
  up: 'success',
  down: 'danger',
  disabled: 'neutral',
}

const resolveStatusLabel = (status: string) => {
  return t(`systemInfoPage.status.${status}` as const)
}

const clearRefreshTimer = () => {
  if (refreshTimer.value !== null) {
    window.clearInterval(refreshTimer.value)
    refreshTimer.value = null
  }
}

const setupRefreshTimer = () => {
  clearRefreshTimer()

  if (typeof refreshInterval.value !== 'number') {
    return
  }

  // 自动刷新只做静默拉取，避免持续弹出成功提示打断排查流程。
  refreshTimer.value = window.setInterval(() => {
    loadSystemInfo()
  }, refreshInterval.value)
}

const loadSystemInfo = async (showSuccess = false) => {
  loading.value = true

  try {
    systemInfo.value = await getSystemInfo()

    if (showSuccess) {
      notification.success(t('systemInfoPage.messages.refreshSuccessTitle'), t('systemInfoPage.messages.refreshSuccessDescription'))
    }
  } catch (error) {
    notification.error(
      t('systemInfoPage.messages.errorTitle'),
      resolveRequestErrorMessage(error, t('systemInfoPage.messages.errorTitle')),
    )
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadSystemInfo()
})

watch(refreshInterval, () => {
  setupRefreshTimer()
})

onBeforeUnmount(() => {
  clearRefreshTimer()
})
</script>

<template>
  <div class="page-content">
    <PageHeader :description="t('page.systemInfo.description')" :title="t('page.systemInfo.title')">
      <template #actions>
        <BaseSelect
          v-model="refreshInterval"
          :full-width="false"
          :options="refreshOptions"
          :placeholder="t('systemInfoPage.autoRefresh.placeholder')"
          class="page-header__select"
        />
        <BaseButton :loading="loading" size="sm" type="default" @click="loadSystemInfo(true)">
          {{ t('common.refresh') }}
        </BaseButton>
      </template>
    </PageHeader>

    <AppScrollbar axis="y" class="page-content__scrollbar">
      <SectionCard v-if="systemInfo" class="info-shell">
        <!-- 信息区统一收进一个主面板，减少“多张卡片拼盘”带来的分割感。 -->
        <section class="info-section">
          <div class="info-section__grid info-section__grid--triple">
            <div class="info-card">
              <div class="info-card__title">{{ t('systemInfoPage.sections.app') }}</div>
              <div class="info-card__list">
                <div v-for="item in appItems" :key="item.label" class="info-card__item">
                  <span>{{ item.label }}</span>
                  <strong>{{ item.value }}</strong>
                </div>
              </div>
            </div>

            <div class="info-card">
              <div class="info-card__title">{{ t('systemInfoPage.sections.runtime') }}</div>
              <div class="info-card__list">
                <div v-for="item in runtimeItems" :key="item.label" class="info-card__item">
                  <span>{{ item.label }}</span>
                  <strong>{{ item.value }}</strong>
                </div>
              </div>
            </div>

            <div class="info-card">
              <div class="info-card__title">{{ t('systemInfoPage.sections.host') }}</div>
              <div class="info-card__list">
                <div v-for="item in hostItems" :key="item.label" class="info-card__item">
                  <span>{{ item.label }}</span>
                  <strong>{{ item.value }}</strong>
                </div>
              </div>
            </div>

            <div class="info-card">
              <div class="info-card__title">{{ t('systemInfoPage.sections.resource') }}</div>
              <div class="info-card__list">
                <div v-for="item in resourceItems" :key="item.label" class="info-card__item">
                  <span>{{ item.label }}</span>
                  <strong>{{ item.value }}</strong>
                </div>
              </div>
            </div>
          </div>
        </section>

        <section class="info-section">
          <div class="info-section__header">
            <h2>{{ t('systemInfoPage.sections.dependencies') }}</h2>
          </div>
          <div class="dependency-grid">
            <article v-for="item in dependencyItems" :key="item.key" class="dependency-card">
              <div class="dependency-card__top">
                <strong>{{ item.title }}</strong>
                <span class="dependency-card__status" :class="`is-${statusToneMap[item.status] || 'neutral'}`">
                  {{ resolveStatusLabel(item.status) }}
                </span>
              </div>
              <p>{{ item.message }}</p>
              <small>{{ item.enabled ? t('systemInfoPage.dependencies.enabled') : t('systemInfoPage.dependencies.disabled') }}</small>
            </article>
          </div>
        </section>
      </SectionCard>

      <SectionCard v-else-if="!loading">
        <div class="empty-state">
          <strong>{{ t('systemInfoPage.messages.emptyTitle') }}</strong>
          <p>{{ t('systemInfoPage.messages.emptyDescription') }}</p>
        </div>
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

.page-header__select {
  flex: none;
}

.info-shell {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.info-section {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.info-section + .info-section {
  margin-top: 26px;
  padding-top: 26px;
  border-top: 1px solid color-mix(in srgb, var(--color-border) 78%, transparent);
}

.info-section__header h2 {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
  letter-spacing: var(--letter-spacing-tight);
  color: var(--color-text);
}

.info-section__grid {
  display: grid;
  gap: 14px;
}

.info-section__grid--triple {
  /* 系统信息现在有四组核心信息，改成自适应双列更稳，不会把最后一张卡片单独挤到下一行。 */
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.info-card {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-height: 0;
  padding: 18px;
  border: 1px solid color-mix(in srgb, var(--color-border) 76%, transparent);
  border-radius: var(--radius-md);
  background:
    linear-gradient(180deg, var(--color-surface-overlay) 0%, var(--color-surface-soft) 100%);
}

.info-card__title {
  font-size: 14px;
  font-weight: 700;
  color: var(--color-text-muted);
}

.info-card__list {
  display: grid;
  grid-template-columns: 1fr;
  gap: 12px;
}

.info-card__item {
  min-height: 76px;
  padding: 14px 0;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 8px;
  border-bottom: 1px solid color-mix(in srgb, var(--color-border) 72%, transparent);
}

.info-card__item:last-child {
  padding-bottom: 0;
  border-bottom: none;
}

.info-card__item span {
  color: var(--color-text-muted);
  font-size: 13px;
}

.info-card__item strong {
  color: var(--color-text);
  font-size: 15px;
  font-weight: 700;
  word-break: break-word;
}

.dependency-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.dependency-card {
  min-height: 140px;
  padding: 18px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface-soft);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.dependency-card__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.dependency-card__top strong {
  font-size: 15px;
  font-weight: 700;
}

.dependency-card__status {
  padding: 4px 8px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 700;
}

.dependency-card__status.is-success {
  background: color-mix(in srgb, var(--color-success) 18%, transparent);
  color: var(--color-success);
}

.dependency-card__status.is-danger {
  background: color-mix(in srgb, var(--color-danger) 18%, transparent);
  color: var(--color-danger);
}

.dependency-card__status.is-neutral {
  background: var(--color-fill-soft);
  color: var(--color-text-muted);
}

.dependency-card p {
  color: var(--color-text);
  font-size: 14px;
  line-height: 1.6;
  word-break: break-word;
}

.dependency-card small {
  color: var(--color-text-muted);
  font-size: 12px;
}

.empty-state {
  padding: 20px;
  border: 1px dashed var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface-soft);
}

.empty-state strong {
  display: block;
  font-size: 15px;
  font-weight: 700;
}

.empty-state p {
  margin-top: 8px;
  color: var(--color-text-muted);
  line-height: 1.6;
}

@media (max-width: 1024px) {
  .page-header__select {
    width: 100%;
  }

  .info-section__grid--triple,
  .dependency-grid {
    grid-template-columns: 1fr;
  }
}
</style>



<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import { getSessions, kickSession } from '@/domains/identity/api/auth'
import type { SessionItem } from '@/types/auth'
import AppScrollbar from '@/shared/components/AppScrollbar.vue'
import { resolveRequestErrorMessage } from '@/shared/api/error'
import PageHeader from '@/shared/components/PageHeader.vue'
import SectionCard from '@/shared/components/SectionCard.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import { openConfirm } from '@/shared/utils/confirm'
import { notification } from '@/shared/utils/feedback'

const { locale, t } = useI18n()

const loading = ref(false)
const kickingSessionID = ref('')
const sessions = ref<SessionItem[]>([])

const hasSessions = computed(() => sessions.value.length > 0)
const otherSessions = computed(() => sessions.value.filter((session) => !session.current))

const dateTimeFormatter = computed(() => {
  return new Intl.DateTimeFormat(locale.value === 'zh-CN' ? 'zh-CN' : 'en-US', {
    dateStyle: 'medium',
    timeStyle: 'short',
  })
})

const formatDateTime = (value: string) => {
  // 登录设备页统一按当前语言格式化时间，避免多语言切换后时间展示割裂。
  return dateTimeFormatter.value.format(new Date(value))
}

const loadSessionList = async (silent = false) => {
  loading.value = true

  try {
    sessions.value = await getSessions()

    if (silent) {
      notification.success(t('accountPage.sessions.refreshSuccessTitle'), t('accountPage.sessions.refreshSuccessDescription'))
    }
  } catch (error) {
    notification.error(
      t('accountPage.sections.sessions'),
      resolveRequestErrorMessage(error, t('accountPage.sections.sessions')),
    )
  } finally {
    loading.value = false
  }
}

const handleKick = async (session: SessionItem) => {
  const confirmed = await openConfirm({
    title: t('accountPage.sessions.kickConfirmTitle'),
    description: t('accountPage.sessions.kickConfirmDescription'),
  })

  if (!confirmed) {
    return
  }

  kickingSessionID.value = session.id

  try {
    await kickSession(session.id)
    sessions.value = sessions.value.filter((item) => item.id !== session.id)
    notification.success(t('accountPage.sessions.kickSuccessTitle'), t('accountPage.sessions.kickSuccessDescription'))
  } catch (error) {
    notification.error(
      t('accountPage.sections.sessions'),
      resolveRequestErrorMessage(error, t('accountPage.sections.sessions')),
    )
  } finally {
    kickingSessionID.value = ''
  }
}

onMounted(() => {
  loadSessionList()
})
</script>

<template>
  <div class="page-content">
    <PageHeader :description="t('page.account.description')" :title="t('route.settingsSessions')">
      <template #actions>
        <BaseButton :loading="loading" size="sm" type="default" @click="loadSessionList(true)">
          {{ t('common.refresh') }}
        </BaseButton>
      </template>
    </PageHeader>

    <SectionCard class="session-card">
      <div v-if="!hasSessions" class="session-card__empty">
        <strong>{{ t('accountPage.sessions.emptyTitle') }}</strong>
        <p>{{ t('accountPage.sessions.emptyDescription') }}</p>
      </div>

      <AppScrollbar v-else axis="y" class="session-card__scrollbar">
        <div class="session-card__list">
          <article v-for="session in sessions" :key="session.id" class="session-card__item">
            <div class="session-card__main">
              <div class="session-card__top">
                <strong>{{ session.user_agent || session.device_id }}</strong>
                <span v-if="session.current" class="session-card__badge">{{ t('accountPage.sessions.current') }}</span>
              </div>
              <div class="session-card__meta">
                <span>{{ t('accountPage.sessions.ip') }}: {{ session.ip || '--' }}</span>
                <span>{{ t('accountPage.sessions.createdAt') }}: {{ formatDateTime(session.created_at) }}</span>
                <span>{{ t('accountPage.sessions.lastSeenAt') }}: {{ formatDateTime(session.last_seen_at) }}</span>
                <span>{{ t('accountPage.sessions.expiresAt') }}: {{ formatDateTime(session.expires_at) }}</span>
              </div>
            </div>
            <BaseButton
              v-if="!session.current"
              :loading="kickingSessionID === session.id"
              size="sm"
              type="danger"
              @click="handleKick(session)"
            >
              {{ t('accountPage.sessions.kick') }}
            </BaseButton>
          </article>
        </div>
      </AppScrollbar>
    </SectionCard>
  </div>
</template>

<style scoped>
.page-content {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 24px;
  overflow: hidden;
}

.session-card {
  flex: 1;
}

.session-card__empty {
  padding: 20px;
  border: 1px dashed var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface-soft);
}

.session-card__empty strong {
  display: block;
  font-size: 15px;
  font-weight: 700;
}

.session-card__empty p {
  margin-top: 8px;
  color: var(--color-text-muted);
  line-height: 1.6;
}

.session-card__scrollbar {
  min-height: 0;
}

.session-card__list {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding-right: 6px;
}

.session-card__item {
  padding: 18px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface-soft);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.session-card__main {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.session-card__top {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.session-card__top strong {
  font-size: 15px;
  font-weight: 700;
}

.session-card__badge {
  padding: 4px 8px;
  border-radius: 999px;
  background: var(--color-fill-soft);
  color: var(--color-text);
  font-size: 12px;
  font-weight: 600;
}

.session-card__meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 18px;
  color: var(--color-text-muted);
  font-size: 13px;
  line-height: 1.6;
}

@media (max-width: 768px) {
  .session-card__item {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>



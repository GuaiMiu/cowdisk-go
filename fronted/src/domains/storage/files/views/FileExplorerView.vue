<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import EmptyState from '@/shared/components/EmptyState.vue'
import PageHeader from '@/shared/components/PageHeader.vue'
import SectionCard from '@/shared/components/SectionCard.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'

const { t } = useI18n()

const folders = [
  'filesPage.folders.marketingAssets',
  'filesPage.folders.contracts',
  'filesPage.folders.archive2026',
  'filesPage.folders.teamDocs',
]
</script>

<template>
  <div class="page-content">
    <PageHeader :description="t('page.files.description')" :title="t('page.files.title')">
      <template #actions>
        <BaseButton type="default">{{ t('common.create') }}</BaseButton>
        <BaseButton type="primary">{{ t('common.upload') }}</BaseButton>
      </template>
    </PageHeader>

    <SectionCard>
      <div class="folders">
        <article v-for="folder in folders" :key="folder" class="folder-card">
          <span class="folder-card__icon" />
          <strong>{{ t(folder) }}</strong>
          <small>{{ t('page.files.folderHint') }}</small>
        </article>
      </div>
    </SectionCard>

    <EmptyState :description="t('empty.description')" :title="t('empty.title')" />
  </div>
</template>

<style scoped>
.page-content {
  display: flex;
  flex-direction: column;
  gap: 24px;
  min-height: 100%;
}

.folders {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}

.folder-card {
  min-height: 148px;
  padding: 20px;
  border: 1px solid var(--color-border);
  border-radius: 22px;
  background: var(--color-surface-soft);
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  gap: 8px;
}

.folder-card__icon {
  width: 46px;
  height: 34px;
  border-radius: 14px;
  background: linear-gradient(180deg, var(--color-badge-bg) 0%, var(--color-surface-muted) 100%);
  margin-bottom: auto;
}

.folder-card strong {
  font-size: 15px;
  font-weight: 700;
}

.folder-card small {
  color: var(--color-text-muted);
}

@media (max-width: 1200px) {
  .folders {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 768px) {
  .folders {
    grid-template-columns: 1fr;
  }
}
</style>



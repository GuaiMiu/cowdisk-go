<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import EmptyState from '@/shared/components/EmptyState.vue'
import PageHeader from '@/shared/components/PageHeader.vue'
import SectionCard from '@/shared/components/SectionCard.vue'
import BaseButton from '@/shared/components/base/BaseButton.vue'

const { t } = useI18n()
</script>

<template>
  <div class="page-content">
    <PageHeader :description="t('page.recycleBin.description')" :title="t('page.recycleBin.title')">
      <template #actions>
        <BaseButton type="default">{{ t('common.viewAll') }}</BaseButton>
      </template>
    </PageHeader>

    <SectionCard>
      <div class="retention-rule">
        <strong>{{ t('page.recycleBin.retentionTitle') }}</strong>
        <p>{{ t('page.recycleBin.retentionDescription') }}</p>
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

.retention-rule {
  padding: 4px 2px;
}

.retention-rule strong {
  display: block;
  font-size: 16px;
  font-weight: 700;
}

.retention-rule p {
  margin-top: 10px;
  color: var(--color-text-muted);
  line-height: 1.7;
}
</style>



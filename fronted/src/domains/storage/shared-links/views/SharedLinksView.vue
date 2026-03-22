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
    <PageHeader :description="t('page.shared.description')" :title="t('page.shared.title')">
      <template #actions>
        <BaseButton type="primary">{{ t('common.create') }}</BaseButton>
      </template>
    </PageHeader>

    <SectionCard>
      <div class="share-summary">
        <div>
          <strong>{{ t('sharedPage.cards.policyTitle') }}</strong>
          <span>{{ t('sharedPage.cards.policyDescription') }}</span>
        </div>
        <div>
          <strong>{{ t('sharedPage.cards.visitsTitle') }}</strong>
          <span>{{ t('sharedPage.cards.visitsDescription') }}</span>
        </div>
        <div>
          <strong>{{ t('sharedPage.cards.approvalsTitle') }}</strong>
          <span>{{ t('sharedPage.cards.approvalsDescription') }}</span>
        </div>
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

.share-summary {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}

.share-summary > div {
  min-height: 140px;
  padding: 20px;
  border: 1px solid var(--color-border);
  border-radius: 20px;
  background: var(--color-surface-soft);
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  gap: 8px;
}

.share-summary strong {
  font-size: 15px;
  font-weight: 700;
}

.share-summary span {
  color: var(--color-text-muted);
  line-height: 1.6;
}

@media (max-width: 900px) {
  .share-summary {
    grid-template-columns: 1fr;
  }
}
</style>



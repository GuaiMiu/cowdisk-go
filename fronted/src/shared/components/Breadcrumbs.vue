<script setup lang="ts">
import { computed } from 'vue'

import type { BreadcrumbItem } from '@/types/navigation'

const props = defineProps<{
  compact?: boolean
  items: BreadcrumbItem[]
}>()

// 移动端只保留当前页标题，避免面包屑在窄屏里占掉头部主要空间。
const visibleItems = computed(() => (props.compact ? props.items.slice(-1) : props.items))
</script>

<template>
  <nav class="breadcrumbs" aria-label="Breadcrumb">
    <template v-for="(item, index) in visibleItems" :key="`${item.label}-${index}`">
      <RouterLink v-if="item.to" class="breadcrumbs__link" :to="item.to">
        {{ item.label }}
      </RouterLink>
      <span v-else class="breadcrumbs__current">{{ item.label }}</span>
      <span v-if="!props.compact && index < visibleItems.length - 1" class="breadcrumbs__separator">/</span>
    </template>
  </nav>
</template>

<style scoped>
.breadcrumbs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  color: var(--color-text-muted);
  font-size: 13px;
  line-height: 1;
}

.breadcrumbs__link {
  color: inherit;
  text-decoration: none;
}

.breadcrumbs__link:hover {
  color: var(--color-text);
}

.breadcrumbs__current {
  color: var(--color-text);
  font-weight: 600;
}

.breadcrumbs__separator {
  color: var(--color-text-subtle);
}

@media (max-width: 768px) {
  .breadcrumbs {
    max-width: 100%;
    font-size: 14px;
  }

  .breadcrumbs__current,
  .breadcrumbs__link {
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>



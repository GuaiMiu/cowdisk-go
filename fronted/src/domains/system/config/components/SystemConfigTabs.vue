<script setup lang="ts">
type TabKey = 'storage' | 'security' | 'upload' | 'siteDisplay'

defineProps<{
  activeTab: TabKey
  tabs: Array<{ key: TabKey; label: string }>
}>()

const emit = defineEmits<{
  change: [tab: TabKey]
}>()
</script>

<template>
  <div class="config-tabs" role="tablist" :aria-label="'system-config-tabs'">
    <button
      v-for="tab in tabs"
      :key="tab.key"
      class="config-tab"
      :class="{ 'is-active': activeTab === tab.key }"
      :aria-selected="activeTab === tab.key"
      :tabindex="activeTab === tab.key ? 0 : -1"
      role="tab"
      type="button"
      @click="emit('change', tab.key)"
    >
      {{ tab.label }}
    </button>
  </div>
</template>

<style scoped>
.config-tabs {
  display: flex;
  gap: 24px;
  padding: 0 2px;
  border-bottom: 1px solid color-mix(in srgb, var(--color-border) 78%, transparent);
}

.config-tab {
  position: relative;
  min-height: 44px;
  padding: 0 2px;
  border: none;
  background: transparent;
  color: var(--color-text-muted);
  font-size: 14px;
  font-weight: 700;
  white-space: nowrap;
  cursor: pointer;
}

.config-tab::after {
  content: '';
  position: absolute;
  right: 0;
  bottom: -1px;
  left: 0;
  height: 2px;
  border-radius: 999px;
  background: transparent;
  transition: background-color var(--transition-base);
}

.config-tab.is-active {
  color: var(--color-text);
}

.config-tab.is-active::after {
  background: var(--color-text);
}
</style>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import NavItem from './NavItem.vue'

import type { AdminNavSection } from '@/types/navigation'

defineProps<{
  collapsed: boolean
  sections: AdminNavSection[]
}>()

const { t } = useI18n()

const resolveSectionTitle = (section: AdminNavSection) => {
  return section.titleKey ? t(section.titleKey) : (section.title || '')
}

const resolveCollapsedTitle = (section: AdminNavSection) => {
  const title = resolveSectionTitle(section).trim()
  return title ? title.slice(0, 1).toUpperCase() : '-'
}
</script>

<template>
  <nav class="nav-menu">
    <section v-for="section in sections" :key="section.key" class="nav-menu__section">
      <p
        class="nav-menu__title"
        :class="{ 'is-collapsed': collapsed }"
        :title="collapsed ? resolveSectionTitle(section) : undefined"
      >
        {{ collapsed ? resolveCollapsedTitle(section) : resolveSectionTitle(section) }}
      </p>
      <div class="nav-menu__items" :class="{ 'is-collapsed': collapsed }">
        <NavItem
          v-for="item in section.items"
          :key="item.key"
          :collapsed="collapsed"
          :item="item"
        />
      </div>
    </section>
  </nav>
</template>

<style scoped>
.nav-menu {
  display: flex;
  flex-direction: column;
  gap: var(--sidebar-section-gap);
}

.nav-menu__section {
  display: flex;
  flex-direction: column;
  gap: var(--sidebar-section-inner-gap);
}

.nav-menu__title {
  display: block;
  min-height: var(--sidebar-title-min-height);
  padding-left: var(--sidebar-title-offset);
  color: var(--color-text-subtle);
  font-size: var(--font-size-xs);
  font-weight: 700;
  line-height: 1.4;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  white-space: nowrap;
  transition:
    opacity 120ms ease,
    transform 180ms cubic-bezier(0.4, 0, 1, 1);
}

.nav-menu__title.is-collapsed {
  width: var(--sidebar-track-width);
  padding-left: 0;
  color: var(--color-text-muted);
  text-align: center;
  opacity: 1;
  transform: none;
  pointer-events: auto;
}

.nav-menu__items {
  display: flex;
  flex-direction: column;
  gap: var(--sidebar-item-gap);
}

.nav-menu__items.is-collapsed {
  align-items: center;
}
</style>



<script setup lang="ts">
import AppLogo from '@/shared/components/AppLogo.vue'
import AppScrollbar from '@/shared/components/AppScrollbar.vue'

import NavMenu from './NavMenu.vue'

import type { AdminNavSection } from '@/types/navigation'

defineProps<{
  collapsed: boolean
  isMobile: boolean
  logoTo?: string
  sections: AdminNavSection[]
}>()
</script>

<template>
  <aside class="app-sidebar" :class="{ 'is-collapsed': collapsed, 'is-mobile': isMobile }">
    <div class="app-sidebar__top">
      <AppLogo :compact="collapsed" :to="logoTo" />
    </div>

    <AppScrollbar axis="y" class="app-sidebar__body">
      <NavMenu :collapsed="collapsed" :sections="sections" />
    </AppScrollbar>
  </aside>
</template>

<style scoped>
.app-sidebar {
  height: 100%;
  width: 100%;
  padding:
    var(--sidebar-shell-padding-top)
    var(--sidebar-inner-padding-inline)
    var(--sidebar-shell-padding-bottom);
  background: linear-gradient(180deg, var(--color-sidebar-gradient-start) 0%, var(--color-sidebar-gradient-end) 100%);
  display: flex;
  flex-direction: column;
  gap: var(--sidebar-shell-gap);
}

.app-sidebar__top {
  /* 顶部 logo 与菜单项共用同一条内容轨道，避免折叠态左右不对齐。 */
  padding: var(--sidebar-logo-padding-y) 0;
  display: flex;
  align-items: center;
}

.app-sidebar__body {
  flex: 1;
  min-height: 0;
}
</style>



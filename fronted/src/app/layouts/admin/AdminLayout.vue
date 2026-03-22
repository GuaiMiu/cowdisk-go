<script setup lang="ts">
import { watch } from 'vue'
import { RouterView } from 'vue-router'

import { useAuthStore } from '@/domains/identity/stores/auth'
import { useLayoutStore } from '@/app/stores/modules/layout'
import { useResponsiveLayout } from '@/composables/useResponsiveLayout'
import { useBreadcrumbs } from '@/composables/useBreadcrumbs'

import AppHeader from './components/AppHeader.vue'
import AppSidebar from '@/app/layouts/shell/AppSidebar.vue'

useResponsiveLayout()

const layoutStore = useLayoutStore()
const authStore = useAuthStore()
const { breadcrumbs } = useBreadcrumbs()

watch(
  () => layoutStore.isMobile,
  (isMobile) => {
    // 桌面端切换回移动端时，避免沿用打开状态影响首屏。
    if (isMobile) {
      layoutStore.closeMobileSidebar()
    }
  },
)
</script>

<template>
  <div class="admin-layout" :class="{ 'admin-layout--collapsed': !layoutStore.isMobile && layoutStore.sidebarCollapsed }">
    <transition name="sidebar-fade">
      <div
        v-if="layoutStore.isMobile && layoutStore.mobileSidebarOpen"
        class="admin-layout__mask"
        @click="layoutStore.closeMobileSidebar()"
      />
    </transition>

    <aside
      class="admin-layout__sidebar"
      :class="{
        'is-collapsed': !layoutStore.isMobile && layoutStore.sidebarCollapsed,
        'is-mobile-open': layoutStore.isMobile && layoutStore.mobileSidebarOpen,
      }"
    >
      <AppSidebar
        :collapsed="!layoutStore.isMobile && layoutStore.sidebarCollapsed"
        :is-mobile="layoutStore.isMobile"
        :sections="authStore.navigationSections"
      />
    </aside>

    <div
      class="admin-layout__content"
      :class="{ 'is-collapsed': !layoutStore.isMobile && layoutStore.sidebarCollapsed }"
    >
      <AppHeader
        :breadcrumbs="breadcrumbs"
        :is-mobile="layoutStore.isMobile"
        :sidebar-collapsed="layoutStore.sidebarCollapsed"
        @toggle-sidebar="layoutStore.toggleSidebar()"
      />
     <main class="admin-layout__main">
        <RouterView />
      </main>
    </div>
  </div>
</template>

<style scoped>
.admin-layout__mask {
  position: fixed;
  inset: 0;
  background: var(--color-fill-mask);
  backdrop-filter: blur(2px);
  z-index: 40;
}

.admin-layout__sidebar {
  position: fixed;
  inset: 0 auto 0 0;
  width: var(--sidebar-width);
  z-index: 50;
  /* 分隔线和宽度动画都归侧栏外壳负责，内部内容区不再感知边界线。 */
  overflow: hidden;
  contain: layout paint;
  backface-visibility: hidden;
  transition: width var(--sidebar-layout-duration) var(--sidebar-layout-easing);
}

.admin-layout__sidebar::after {
  content: '';
  position: absolute;
  top: 0;
  right: 0;
  width: var(--sidebar-divider-width);
  height: 100%;
  background: var(--color-border);
  pointer-events: none;
}

.admin-layout__sidebar.is-collapsed {
  width: var(--sidebar-collapsed-width);
}

.admin-layout__content {
  height: 100vh;
  margin-left: var(--sidebar-width);
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
  transition: margin-left var(--sidebar-layout-duration) var(--sidebar-layout-easing);
}

.admin-layout__content.is-collapsed {
  margin-left: var(--sidebar-collapsed-width);
}

.admin-layout__scrollbar {
  flex: 1;
  min-height: 0;
}

.admin-layout__main {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: var(--app-shell-content-padding-top) var(--app-shell-padding-x) var(--app-shell-content-padding-bottom);
}

@media (max-width: 1023px) {
  .admin-layout__sidebar {
    transform: translateX(-100%);
    width: min(88vw, 320px);
    transition: transform 280ms var(--sidebar-layout-easing);
  }

  .admin-layout__sidebar.is-mobile-open {
    transform: translateX(0);
  }

  .admin-layout__content,
  .admin-layout__content.is-collapsed {
    margin-left: 0;
  }

  .admin-layout__main {
    padding:
      var(--app-shell-padding-x-mobile)
      var(--app-shell-padding-x-mobile)
      calc(var(--app-shell-padding-x-mobile) + var(--space-2));
  }
}

.sidebar-fade-enter-active,
.sidebar-fade-leave-active {
  transition: opacity 220ms ease;
}

.sidebar-fade-enter-from,
.sidebar-fade-leave-to {
  opacity: 0;
}
</style>



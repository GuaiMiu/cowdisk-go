<script setup lang="ts">
import { watch } from 'vue'
import { RouterView } from 'vue-router'

import { ROUTE_PATH } from '@/app/router/route-map'
import { useLayoutStore } from '@/app/stores/modules/layout'
import AppSidebar from '@/app/layouts/shell/AppSidebar.vue'
import { useResponsiveLayout } from '@/composables/useResponsiveLayout'
import { useBreadcrumbs } from '@/composables/useBreadcrumbs'
import { driveNavigation } from '@/app/layouts/drive/config/navigation'

import DriveHeader from './components/DriveHeader.vue'

useResponsiveLayout()

const layoutStore = useLayoutStore()
const { breadcrumbs } = useBreadcrumbs()

watch(
  () => layoutStore.isMobile,
  (isMobile) => {
    // 切回移动端时主动收起侧栏，避免文件页首屏被遮挡。
    if (isMobile) {
      layoutStore.closeMobileSidebar()
    }
  },
)
</script>

<template>
  <div class="drive-layout" :class="{ 'drive-layout--collapsed': !layoutStore.isMobile && layoutStore.sidebarCollapsed }">
    <transition name="sidebar-fade">
      <div
        v-if="layoutStore.isMobile && layoutStore.mobileSidebarOpen"
        class="drive-layout__mask"
        @click="layoutStore.closeMobileSidebar()"
      />
    </transition>

    <aside
      class="drive-layout__sidebar"
      :class="{
        'is-collapsed': !layoutStore.isMobile && layoutStore.sidebarCollapsed,
        'is-mobile-open': layoutStore.isMobile && layoutStore.mobileSidebarOpen,
      }"
    >
      <AppSidebar
        :collapsed="!layoutStore.isMobile && layoutStore.sidebarCollapsed"
        :is-mobile="layoutStore.isMobile"
        :logo-to="ROUTE_PATH.driveFiles"
        :sections="driveNavigation"
      />
    </aside>

    <div
      class="drive-layout__content"
      :class="{ 'is-collapsed': !layoutStore.isMobile && layoutStore.sidebarCollapsed }"
    >
      <DriveHeader
        :breadcrumbs="breadcrumbs"
        :is-mobile="layoutStore.isMobile"
        :sidebar-collapsed="layoutStore.sidebarCollapsed"
        @toggle-sidebar="layoutStore.toggleSidebar()"
      />
      <main class="drive-layout__main">
        <RouterView />
      </main>
    </div>
  </div>
</template>

<style scoped>
.drive-layout__mask {
  position: fixed;
  inset: 0;
  background: var(--color-fill-mask);
  backdrop-filter: blur(2px);
  z-index: 40;
}

.drive-layout__sidebar {
  position: fixed;
  inset: 0 auto 0 0;
  width: var(--sidebar-width);
  z-index: 50;
  overflow: hidden;
  contain: layout paint;
  backface-visibility: hidden;
  transition: width var(--sidebar-layout-duration) var(--sidebar-layout-easing);
}

.drive-layout__sidebar::after {
  content: '';
  position: absolute;
  top: 0;
  right: 0;
  width: var(--sidebar-divider-width);
  height: 100%;
  background: var(--color-border);
  pointer-events: none;
}

.drive-layout__sidebar.is-collapsed {
  width: var(--sidebar-collapsed-width);
}

.drive-layout__content {
  min-height: 100vh;
  margin-left: var(--sidebar-width);
  background:
    radial-gradient(circle at top right, color-mix(in srgb, var(--color-badge-bg) 55%, transparent) 0%, transparent 30%),
    linear-gradient(180deg, color-mix(in srgb, var(--color-surface) 94%, transparent) 0%, var(--color-surface) 100%);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  transition: margin-left var(--sidebar-layout-duration) var(--sidebar-layout-easing);
}

.drive-layout__content.is-collapsed {
  margin-left: var(--sidebar-collapsed-width);
}

.drive-layout__main {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: var(--app-shell-content-padding-top) var(--app-shell-padding-x) var(--app-shell-content-padding-bottom);
}

@media (max-width: 1023px) {
  .drive-layout__sidebar {
    transform: translateX(-100%);
    width: min(88vw, 320px);
    transition: transform 280ms var(--sidebar-layout-easing);
  }

  .drive-layout__sidebar.is-mobile-open {
    transform: translateX(0);
  }

  .drive-layout__content,
  .drive-layout__content.is-collapsed {
    margin-left: 0;
  }

  .drive-layout__main {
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

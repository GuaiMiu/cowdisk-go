import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { loadBoolean, saveBoolean } from '@/shared/utils/storage'

const SIDEBAR_STORAGE_KEY = 'cowdisk.admin.sidebar.collapsed'
const MOBILE_BREAKPOINT = 1024

export const useLayoutStore = defineStore('layout', () => {
  // 侧边栏折叠状态只在桌面端持久化，避免移动端误复用。
  const sidebarCollapsed = ref(loadBoolean(SIDEBAR_STORAGE_KEY, false))
  const mobileSidebarOpen = ref(false)
  const viewportWidth = ref(
    typeof window === 'undefined' ? MOBILE_BREAKPOINT + 1 : window.innerWidth,
  )

  const isMobile = computed(() => viewportWidth.value < MOBILE_BREAKPOINT)

  const setViewportWidth = (width: number) => {
    viewportWidth.value = width
    if (!isMobile.value) {
      mobileSidebarOpen.value = false
    }
  }

  const setSidebarCollapsed = (collapsed: boolean) => {
    sidebarCollapsed.value = collapsed
    saveBoolean(SIDEBAR_STORAGE_KEY, collapsed)
  }

  const toggleSidebar = () => {
    if (isMobile.value) {
      mobileSidebarOpen.value = !mobileSidebarOpen.value
      return
    }

    setSidebarCollapsed(!sidebarCollapsed.value)
  }

  const closeMobileSidebar = () => {
    mobileSidebarOpen.value = false
  }

  const openMobileSidebar = () => {
    mobileSidebarOpen.value = true
  }

  return {
    closeMobileSidebar,
    isMobile,
    mobileSidebarOpen,
    openMobileSidebar,
    setSidebarCollapsed,
    setViewportWidth,
    sidebarCollapsed,
    toggleSidebar,
    viewportWidth,
  }
})



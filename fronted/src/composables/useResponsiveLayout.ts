import { onBeforeUnmount, onMounted } from 'vue'

import { useLayoutStore } from '@/app/stores/modules/layout'

export const useResponsiveLayout = () => {
  const layoutStore = useLayoutStore()

  const syncViewport = () => {
    layoutStore.setViewportWidth(window.innerWidth)
  }

  onMounted(() => {
    syncViewport()
    window.addEventListener('resize', syncViewport)
  })

  onBeforeUnmount(() => {
    window.removeEventListener('resize', syncViewport)
  })
}



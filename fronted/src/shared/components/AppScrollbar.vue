<script setup lang="ts">
import { toRef } from 'vue'

import { useOverlayScrollbar } from '@/shared/composables/useOverlayScrollbar'

import type { ScrollState } from '@/types/table'

const props = withDefaults(
  defineProps<{
    axis: 'both' | 'x' | 'y'
    hideDelay?: number
    thumbMinSize?: number
  }>(),
  {
    hideDelay: 480,
    thumbMinSize: 24,
  },
)

const emit = defineEmits<{
  (event: 'scroll', payload: ScrollState): void
}>()

// AppScrollbar 只保留结构和视觉，滚动行为统一下沉到 composable。
const {
  contentRef,
  draggingAxis,
  enableHorizontal,
  enableVertical,
  horizontalOffset,
  horizontalThumbSize,
  onScroll,
  scrolling,
  startDragging,
  syncScrollbar,
  verticalOffset,
  verticalThumbSize,
  viewportRef,
} = useOverlayScrollbar({
  axis: toRef(props, 'axis'),
  hideDelay: toRef(props, 'hideDelay'),
  onScrollChange: (payload) => emit('scroll', payload),
  thumbMinSize: toRef(props, 'thumbMinSize'),
})

defineExpose({
  getViewport: () => viewportRef.value,
  scrollTo: (options: ScrollToOptions) => {
    viewportRef.value?.scrollTo(options)
    syncScrollbar()
  },
})
</script>

<template>
  <div class="app-scrollbar" :class="{ 'is-active': scrolling || draggingAxis !== null }">
    <div ref="viewportRef" class="app-scrollbar__viewport" @scroll="onScroll">
      <div ref="contentRef" class="app-scrollbar__content">
        <slot />
      </div>
    </div>

    <div v-if="enableVertical && verticalThumbSize > 0" class="app-scrollbar__bar is-vertical">
      <div
        class="app-scrollbar__thumb"
        :style="{ height: `${verticalThumbSize}px`, transform: `translateY(${verticalOffset}px)` }"
        @pointerdown.prevent="startDragging('y', $event)"
      />
    </div>

    <div v-if="enableHorizontal && horizontalThumbSize > 0" class="app-scrollbar__bar is-horizontal">
      <div
        class="app-scrollbar__thumb"
        :style="{ width: `${horizontalThumbSize}px`, transform: `translateX(${horizontalOffset}px)` }"
        @pointerdown.prevent="startDragging('x', $event)"
      />
    </div>
  </div>
</template>

<style scoped>
.app-scrollbar {
  position: relative;
  display: flex;
  flex-direction: column;
  flex: 1;
  width: 100%;
  max-height: inherit;
  min-height: 0;
}

.app-scrollbar__viewport {
  flex: 1;
  width: 100%;
  max-height: inherit;
  min-height: 0;
  overflow: auto;
  scrollbar-width: none;
  -ms-overflow-style: none;
}

.app-scrollbar__viewport::-webkit-scrollbar {
  display: none;
}

.app-scrollbar__content {
  min-width: 100%;
}

.app-scrollbar__bar {
  position: absolute;
  user-select: none;
  z-index: 20;
  pointer-events: none;
  opacity: 0;
  transition: opacity var(--transition-base);
}

.app-scrollbar__bar.is-vertical {
  top: 6px;
  right: 2px;
  bottom: 6px;
  width: 6px;
}

.app-scrollbar__bar.is-horizontal {
  left: 6px;
  right: 6px;
  bottom: 2px;
  height: 6px;
}

.app-scrollbar:hover .app-scrollbar__bar,
.app-scrollbar:focus-within .app-scrollbar__bar,
.app-scrollbar.is-active .app-scrollbar__bar {
  opacity: 1;
}

.app-scrollbar__thumb {
  position: absolute;
  border-radius: 999px;
  background: var(--color-fill-thumb);
  cursor: pointer;
  pointer-events: auto;
  transition: background-color var(--transition-base);
}

.app-scrollbar__bar.is-vertical .app-scrollbar__thumb {
  width: 100%;
}

.app-scrollbar__bar.is-horizontal .app-scrollbar__thumb {
  height: 100%;
}

.app-scrollbar__thumb:hover {
  background: var(--color-fill-thumb-hover);
}
</style>



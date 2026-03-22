import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import type { Ref } from 'vue'

import type { ScrollState } from '@/types/table'

interface UseOverlayScrollbarOptions {
  axis: Ref<'both' | 'x' | 'y'>
  hideDelay: Ref<number>
  thumbMinSize: Ref<number>
  onScrollChange?: (payload: ScrollState) => void
}

export const useOverlayScrollbar = ({ axis, hideDelay, thumbMinSize, onScrollChange }: UseOverlayScrollbarOptions) => {
  const contentRef = ref<HTMLElement | null>(null)
  const viewportRef = ref<HTMLElement | null>(null)
  const draggingAxis = ref<'x' | 'y' | null>(null)
  const dragStartOffset = ref(0)
  const scrolling = ref(false)
  const clientHeight = ref(0)
  const clientWidth = ref(0)
  const scrollHeight = ref(0)
  const scrollWidth = ref(0)
  const verticalRatio = ref(1)
  const horizontalRatio = ref(1)
  const verticalOffset = ref(0)
  const horizontalOffset = ref(0)
  const scrollTimer = ref<number | null>(null)
  const resizeObserver = ref<ResizeObserver | null>(null)
  const enableHorizontal = computed(() => axis.value === 'both' || axis.value === 'x')
  const enableVertical = computed(() => axis.value === 'both' || axis.value === 'y')

  const verticalThumbSize = computed(() => {
    if (!enableVertical.value || scrollHeight.value <= clientHeight.value || clientHeight.value === 0) {
      return 0
    }

    return Math.max(thumbMinSize.value, (clientHeight.value * clientHeight.value) / scrollHeight.value)
  })

  const horizontalThumbSize = computed(() => {
    if (!enableHorizontal.value || scrollWidth.value <= clientWidth.value || clientWidth.value === 0) {
      return 0
    }

    return Math.max(thumbMinSize.value, (clientWidth.value * clientWidth.value) / scrollWidth.value)
  })

  const syncScrollbar = () => {
    if (!viewportRef.value) {
      return
    }

    const nextClientHeight = viewportRef.value.clientHeight
    const nextClientWidth = viewportRef.value.clientWidth
    const nextScrollHeight = viewportRef.value.scrollHeight
    const nextScrollWidth = viewportRef.value.scrollWidth
    const nextScrollLeft = viewportRef.value.scrollLeft
    const nextScrollTop = viewportRef.value.scrollTop

    clientHeight.value = nextClientHeight
    clientWidth.value = nextClientWidth
    scrollHeight.value = nextScrollHeight
    scrollWidth.value = nextScrollWidth

    verticalRatio.value =
      enableVertical.value && nextScrollHeight > nextClientHeight
        ? (nextClientHeight - verticalThumbSize.value) / (nextScrollHeight - nextClientHeight)
        : 1
    horizontalRatio.value =
      enableHorizontal.value && nextScrollWidth > nextClientWidth
        ? (nextClientWidth - horizontalThumbSize.value) / (nextScrollWidth - nextClientWidth)
        : 1
    verticalOffset.value = nextScrollTop * verticalRatio.value
    horizontalOffset.value = nextScrollLeft * horizontalRatio.value

    onScrollChange?.({
      clientHeight: nextClientHeight,
      clientWidth: nextClientWidth,
      scrollHeight: nextScrollHeight,
      scrollLeft: nextScrollLeft,
      scrollTop: nextScrollTop,
      scrollWidth: nextScrollWidth,
    })
  }

  const onScroll = () => {
    syncScrollbar()
    scrolling.value = true

    if (scrollTimer.value !== null) {
      window.clearTimeout(scrollTimer.value)
    }

    scrollTimer.value = window.setTimeout(() => {
      scrolling.value = false
      scrollTimer.value = null
    }, hideDelay.value)
  }

  const stopDragging = () => {
    draggingAxis.value = null
  }

  const onPointerMove = (event: PointerEvent) => {
    if (!viewportRef.value || !draggingAxis.value) {
      return
    }

    if (draggingAxis.value === 'y') {
      const nextTop = Math.max(0, event.clientY - dragStartOffset.value)
      viewportRef.value.scrollTop = verticalRatio.value === 0 ? 0 : nextTop / verticalRatio.value
      return
    }

    const nextLeft = Math.max(0, event.clientX - dragStartOffset.value)
    viewportRef.value.scrollLeft = horizontalRatio.value === 0 ? 0 : nextLeft / horizontalRatio.value
  }

  const startDragging = (axis: 'x' | 'y', event: PointerEvent) => {
    if (!viewportRef.value) {
      return
    }

    draggingAxis.value = axis
    dragStartOffset.value = axis === 'y' ? event.clientY - verticalOffset.value : event.clientX - horizontalOffset.value
  }

  const bindResizeObserver = async () => {
    await nextTick()

    if (!viewportRef.value || !contentRef.value) {
      return
    }

    resizeObserver.value?.disconnect()
    resizeObserver.value = new ResizeObserver(() => {
      syncScrollbar()
    })
    resizeObserver.value.observe(viewportRef.value)
    // 只观察 viewport 和 content 两层，避免对子节点全量监听带来额外开销和误触发。
    resizeObserver.value.observe(contentRef.value)

    syncScrollbar()
  }

  onMounted(() => {
    bindResizeObserver()
    window.addEventListener('pointermove', onPointerMove)
    window.addEventListener('pointerup', stopDragging)
  })

  onBeforeUnmount(() => {
    resizeObserver.value?.disconnect()
    if (scrollTimer.value !== null) {
      window.clearTimeout(scrollTimer.value)
    }
    window.removeEventListener('pointermove', onPointerMove)
    window.removeEventListener('pointerup', stopDragging)
  })

  watch([viewportRef, contentRef], () => {
    bindResizeObserver()
  })

  return {
    contentRef,
    draggingAxis,
    enableHorizontal,
    enableVertical,
    horizontalOffset,
    horizontalThumbSize,
    onScroll,
    startDragging,
    syncScrollbar,
    verticalOffset,
    verticalThumbSize,
    viewportRef,
    scrolling,
  }
}



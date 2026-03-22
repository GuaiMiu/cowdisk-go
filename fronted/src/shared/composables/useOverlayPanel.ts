import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import type { Ref } from 'vue'

export type OverlayPlacement =
  | 'bottom'
  | 'top'
  | 'bottom-start'
  | 'bottom-center'
  | 'bottom-end'
  | 'top-start'
  | 'top-center'
  | 'top-end'
  | 'left-start'
  | 'left-center'
  | 'left-end'
  | 'right-start'
  | 'right-center'
  | 'right-end'
type OverlaySide = 'bottom' | 'top' | 'left' | 'right'
type OverlayAlign = 'start' | 'center' | 'end'

export interface ResolvedOverlayPlacement {
  align: OverlayAlign
  side: OverlaySide
}

interface UseOverlayPanelOptions {
  disabled: Ref<boolean>
  placement: Ref<OverlayPlacement>
}

interface OverlayBounds {
  bottom: number
  left: number
  right: number
  top: number
}

const DEFAULT_CENTER_PLACEMENT = { align: 'center', side: 'bottom' } as const
const OPPOSITE_SIDE_MAP: Record<OverlaySide, OverlaySide> = {
  bottom: 'top',
  left: 'right',
  right: 'left',
  top: 'bottom',
}

export const useOverlayPanel = ({ disabled, placement }: UseOverlayPanelOptions) => {
  const PANEL_GAP = 12
  const VIEWPORT_GAP = 12

  const resolveExplicitPlacement = (currentPlacement: OverlayPlacement): null | ResolvedOverlayPlacement => {
    if (currentPlacement === 'bottom') {
      return { align: 'start', side: 'bottom' }
    }

    if (currentPlacement === 'top') {
      return { align: 'start', side: 'top' }
    }

    const [side, align] = currentPlacement.split('-') as [OverlaySide, OverlayAlign]

    if (!side || !align) {
      return null
    }

    return { align, side }
  }

  const resolvePreferredPlacement = (currentPlacement: OverlayPlacement): ResolvedOverlayPlacement => {
    return resolveExplicitPlacement(currentPlacement) ?? DEFAULT_CENTER_PLACEMENT
  }

  const getAlternativeAligns = (align: OverlayAlign) => {
    if (align === 'center') {
      return ['end', 'start'] as const
    }

    if (align === 'start') {
      return ['center', 'end'] as const
    }

    return ['center', 'start'] as const
  }

  const buildFallbackPlacements = (currentPlacement: OverlayPlacement) => {
    const preferredPlacement = resolvePreferredPlacement(currentPlacement)
    const oppositeSide = OPPOSITE_SIDE_MAP[preferredPlacement.side]
    const alternativeAligns = getAlternativeAligns(preferredPlacement.align)
    const [firstFallbackAlign, secondFallbackAlign] = alternativeAligns

    // 先保留用户声明的主方向，再尝试翻面和相邻对齐，避免一上来就跳到不可预期的位置。
    return [
      preferredPlacement,
      { align: preferredPlacement.align, side: oppositeSide },
      { align: firstFallbackAlign, side: preferredPlacement.side },
      { align: firstFallbackAlign, side: oppositeSide },
      { align: secondFallbackAlign, side: preferredPlacement.side },
      { align: secondFallbackAlign, side: oppositeSide },
    ] satisfies ResolvedOverlayPlacement[]
  }

  const getOverlayBounds = (
    currentPlacement: ResolvedOverlayPlacement,
    rootRect: DOMRect,
    panelRect: DOMRect,
  ): OverlayBounds => {
    let top = 0
    let left = 0

    if (currentPlacement.side === 'bottom') {
      top = rootRect.bottom + PANEL_GAP
    } else if (currentPlacement.side === 'top') {
      top = rootRect.top - panelRect.height - PANEL_GAP
    } else if (currentPlacement.align === 'start') {
      top = rootRect.top
    } else if (currentPlacement.align === 'center') {
      top = rootRect.top + (rootRect.height - panelRect.height) / 2
    } else {
      top = rootRect.bottom - panelRect.height
    }

    if (currentPlacement.side === 'right') {
      left = rootRect.right + PANEL_GAP
    } else if (currentPlacement.side === 'left') {
      left = rootRect.left - panelRect.width - PANEL_GAP
    } else if (currentPlacement.align === 'start') {
      left = rootRect.left
    } else if (currentPlacement.align === 'center') {
      left = rootRect.left + (rootRect.width - panelRect.width) / 2
    } else {
      left = rootRect.right - panelRect.width
    }

    return {
      bottom: top + panelRect.height,
      left,
      right: left + panelRect.width,
      top,
    }
  }

  const resolveBestPlacement = (
    currentPlacement: OverlayPlacement,
    rootRect: DOMRect,
    panelRect: DOMRect,
  ): ResolvedOverlayPlacement => {
    const candidates = buildFallbackPlacements(currentPlacement)
    const viewportBounds = {
      bottom: window.innerHeight - VIEWPORT_GAP,
      left: VIEWPORT_GAP,
      right: window.innerWidth - VIEWPORT_GAP,
      top: VIEWPORT_GAP,
    }
    let bestPlacement: ResolvedOverlayPlacement = candidates[0] ?? DEFAULT_CENTER_PLACEMENT
    let bestScore = Number.NEGATIVE_INFINITY

    for (const candidate of candidates) {
      const bounds = getOverlayBounds(candidate, rootRect, panelRect)
      const visibleWidth = Math.max(0, Math.min(bounds.right, viewportBounds.right) - Math.max(bounds.left, viewportBounds.left))
      const visibleHeight = Math.max(0, Math.min(bounds.bottom, viewportBounds.bottom) - Math.max(bounds.top, viewportBounds.top))
      const fitsViewport = bounds.left >= viewportBounds.left
        && bounds.right <= viewportBounds.right
        && bounds.top >= viewportBounds.top
        && bounds.bottom <= viewportBounds.bottom

      if (fitsViewport) {
        return candidate
      }

      const score = visibleWidth * visibleHeight
      if (score > bestScore) {
        bestPlacement = candidate
        bestScore = score
      }
    }

    return bestPlacement
  }

  const open = ref(false)
  const rootRef = ref<HTMLElement | null>(null)
  const panelRef = ref<HTMLElement | null>(null)
  const resolvedPlacement = ref<ResolvedOverlayPlacement>(resolvePreferredPlacement(placement.value))

  const closePanel = () => {
    open.value = false
  }

  const openPanel = () => {
    if (disabled.value) {
      return
    }

    open.value = true
  }

  const togglePanel = () => {
    if (disabled.value) {
      return
    }

    open.value = !open.value
  }

  const syncPlacement = async () => {
    if (!open.value || !rootRef.value) {
      return
    }

    await nextTick()

    if (!rootRef.value || !panelRef.value) {
      return
    }

    const rootRect = rootRef.value.getBoundingClientRect()
    const panelRect = panelRef.value.getBoundingClientRect()
    resolvedPlacement.value = resolveBestPlacement(placement.value, rootRect, panelRect)
  }

  const handleOutsideClick = (event: MouseEvent) => {
    if (!rootRef.value) {
      return
    }

    if (!rootRef.value.contains(event.target as Node)) {
      closePanel()
    }
  }

  const handleViewportScroll = (event: Event) => {
    const target = event.target

    // 面板内部滚动不应触发重新定位，否则移动端会出现“滚动时被拉回去”的感觉。
    if (target instanceof Node && (panelRef.value?.contains(target) || rootRef.value?.contains(target))) {
      return
    }

    void syncPlacement()
  }

  onMounted(() => {
    document.addEventListener('click', handleOutsideClick)
    window.addEventListener('resize', syncPlacement)
    window.addEventListener('scroll', handleViewportScroll, true)
  })

  onBeforeUnmount(() => {
    document.removeEventListener('click', handleOutsideClick)
    window.removeEventListener('resize', syncPlacement)
    window.removeEventListener('scroll', handleViewportScroll, true)
  })

  watch(open, (value) => {
    if (value) {
      syncPlacement()
    }
  })

  watch(placement, () => {
    resolvedPlacement.value = resolvePreferredPlacement(placement.value)
    syncPlacement()
  })

  return {
    closePanel,
    open,
    openPanel,
    panelRef,
    resolvedPlacement,
    rootRef,
    syncPlacement,
    togglePanel,
  }
}

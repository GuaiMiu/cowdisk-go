<script setup lang="ts">
import { computed } from 'vue'
import {
  Bell,
  Ban,
  CalendarRange,
  CircleAlert,
  Check,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  CircleHelp,
  Pencil,
  FolderKanban,
  FolderTree,
  Info,
  Languages,
  LayoutDashboard,
  Logs,
  Menu,
  MonitorSmartphone,
  MoonStar,
  PanelLeftClose,
  PanelLeftOpen,
  Plus,
  RotateCcw,
  Search,
  Settings2,
  Share2,
  ShieldCheck,
  Square,
  SquareCheck,
  SquareMinus,
  TriangleAlert,
  Trash2,
  User,
  Users,
  SunMedium,
  X,
} from 'lucide-vue-next'
import type { AppIconName } from '@/types/icon'

const props = withDefaults(
  defineProps<{
    name: AppIconName
    size?: number
    strokeWidth?: number
  }>(),
  {
    size: 18,
    strokeWidth: 1.75,
  },
)

const iconRegistry: Record<AppIconName, unknown> = {
  'alert-circle': CircleAlert,
  ban: Ban,
  bell: Bell,
  'calendar-range': CalendarRange,
  check: Check,
  'chevron-down': ChevronDown,
  'chevron-left': ChevronLeft,
  'chevron-right': ChevronRight,
  close: X,
  dashboard: LayoutDashboard,
  edit: Pencil,
  files: FolderKanban,
  help: CircleHelp,
  info: Info,
  languages: Languages,
  logs: Logs,
  menu: Menu,
  'monitor-smartphone': MonitorSmartphone,
  moon: MoonStar,
  'menu-tree': FolderTree,
  plus: Plus,
  reset: RotateCcw,
  roles: ShieldCheck,
  search: Search,
  settings: Settings2,
  share: Share2,
  'sidebar-collapse': PanelLeftClose,
  'sidebar-expand': PanelLeftOpen,
  square: Square,
  'square-check': SquareCheck,
  'square-minus': SquareMinus,
  trash: Trash2,
  user: User,
  users: Users,
  sun: SunMedium,
  warning: TriangleAlert,
}

const iconComponent = computed(() => {
  // 仅注册当前项目实际使用的 Lucide 图标，避免整包图标被打进产物。
  return iconRegistry[props.name] || CircleHelp
})
</script>

<template>
  <component
    :is="iconComponent"
    class="base-icon"
    :size="size"
    :stroke-width="strokeWidth"
    aria-hidden="true"
  />
</template>

<style scoped>
.base-icon {
  flex: none;
  display: inline-block;
}
</style>



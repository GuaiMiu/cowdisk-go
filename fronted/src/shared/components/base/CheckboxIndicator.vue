<script setup lang="ts">
import { computed } from 'vue'

import BaseIcon from '@/shared/components/base/BaseIcon.vue'

const props = withDefaults(
  defineProps<{
    checked?: boolean
    indeterminate?: boolean
    size?: number
    strokeWidth?: number
  }>(),
  {
    checked: false,
    indeterminate: false,
    size: 18,
    strokeWidth: 1.9,
  },
)

const iconName = computed(() => {
  // 勾选三态统一收口到一个纯展示组件，避免树和复选组重复维护图标判断。
  if (props.indeterminate) {
    return 'square-minus'
  }

  return props.checked ? 'square-check' : 'square'
})
</script>

<template>
  <BaseIcon class="checkbox-indicator" :name="iconName" :size="size" :stroke-width="strokeWidth" />
</template>

<style scoped>
.checkbox-indicator {
  flex: none;
}
</style>



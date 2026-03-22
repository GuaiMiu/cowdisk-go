<script setup lang="ts">
import BaseIcon from '@/shared/components/base/BaseIcon.vue'

const modelValue = defineModel<string>({
  default: '',
})

const emit = defineEmits<{
  (event: 'enter'): void
}>()

defineProps<{
  placeholder?: string
}>()
</script>

<template>
  <label class="search-input">
    <BaseIcon name="search" :size="16" />
    <!-- 搜索框统一对外抛出 enter，页面只绑定查询逻辑，不重复写键盘事件。 -->
    <input v-model="modelValue" :placeholder="placeholder" type="search" @keydown.enter.prevent="emit('enter')" />
  </label>
</template>

<style scoped>
.search-input {
  min-height: 44px;
  padding: 0 14px;
  border: 1px solid var(--color-border);
  border-radius: 14px;
  background: var(--color-surface);
  color: var(--color-text);
  display: inline-flex;
  align-items: center;
  gap: 10px;
  transition:
    border-color var(--transition-base),
    box-shadow var(--transition-base);
}

.search-input:focus-within {
  border-color: var(--color-border-strong);
  box-shadow: 0 0 0 4px var(--color-focus-ring);
}

.search-input input {
  width: 100%;
  border: none;
  outline: none;
  background: transparent;
  color: inherit;
  font-size: 14px;
}
</style>



<script setup lang="ts">
import { ref } from 'vue'

const modelValue = defineModel<string | number>({
  default: '',
})

defineProps<{
  autocomplete?: string
  invalid?: boolean
  maxLength?: number
  min?: number
  placeholder?: string
  type?: 'text' | 'email' | 'number' | 'password'
}>()

const inputRef = ref<HTMLInputElement | null>(null)

const focus = () => {
  // 暴露原生 focus，便于外层在切换编辑态后直接聚焦输入框。
  inputRef.value?.focus()
}

defineExpose({
  focus,
})
</script>

<template>
  <input
    ref="inputRef"
    v-model="modelValue"
    :autocomplete="autocomplete"
    :maxlength="maxLength"
    class="base-input"
    :class="{ 'is-invalid': invalid }"
    :min="min"
    :placeholder="placeholder"
    :type="type || 'text'"
  />
</template>

<style scoped>
.base-input {
  width: 100%;
  min-height: 42px;
  padding: 0 14px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  background: var(--color-surface);
  color: var(--color-text);
  font-size: var(--font-size-md);
  font-weight: var(--font-weight-medium);
  outline: none;
  transition:
    border-color var(--transition-base),
    box-shadow var(--transition-base);
}

.base-input::placeholder {
  color: var(--color-text-subtle);
}

.base-input:focus {
  border-color: var(--color-border-strong);
  box-shadow: 0 0 0 4px var(--color-focus-ring);
}

.base-input.is-invalid {
  border-color: color-mix(in srgb, var(--color-danger) 72%, var(--color-surface) 28%);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--color-danger) 18%, transparent);
}

.base-input.is-invalid:focus {
  border-color: var(--color-danger);
  box-shadow: 0 0 0 4px var(--color-danger-ring);
}
</style>



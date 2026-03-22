<script setup lang="ts">
const modelValue = defineModel<string>({
  default: '',
})

defineProps<{
  invalid?: boolean
  placeholder?: string
  rows?: number
}>()
</script>

<template>
  <textarea
    v-model="modelValue"
    class="base-textarea"
    :class="{ 'is-invalid': invalid }"
    :placeholder="placeholder"
    :rows="rows || 4"
  />
</template>

<style scoped>
.base-textarea {
  width: 100%;
  padding: 12px 14px;
  border: 1px solid var(--color-border);
  border-radius: 12px;
  background: var(--color-surface);
  color: var(--color-text);
  outline: none;
  resize: vertical;
  transition:
    border-color var(--transition-base),
    box-shadow var(--transition-base);
}

.base-textarea:focus {
  border-color: var(--color-border-strong);
  box-shadow: 0 0 0 4px var(--color-focus-ring);
}

.base-textarea.is-invalid {
  border-color: color-mix(in srgb, var(--color-danger) 72%, var(--color-surface) 28%);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--color-danger) 18%, transparent);
}

.base-textarea.is-invalid:focus {
  border-color: var(--color-danger);
  box-shadow: 0 0 0 4px var(--color-danger-ring);
}
</style>



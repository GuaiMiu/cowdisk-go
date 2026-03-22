<script setup lang="ts">
defineProps<{
  error?: string
  label: string
}>()
</script>

<template>
  <div class="form-field" :class="{ 'has-error': error }">
    <!-- 表单项容器不再使用 label 包整个插槽，避免复杂内容区被隐式激活。 -->
    <div class="form-field__label">{{ label }}</div>
    <slot />
    <div v-if="error" class="form-field__error">{{ error }}</div>
  </div>
</template>

<style scoped>
.form-field {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-field__label {
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-semibold);
  letter-spacing: 0.01em;
  color: var(--color-text-muted);
}

.form-field.has-error .form-field__label {
  color: var(--color-danger);
}

.form-field__error {
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-danger);
}
</style>



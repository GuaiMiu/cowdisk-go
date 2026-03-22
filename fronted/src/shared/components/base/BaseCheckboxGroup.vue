<script setup lang="ts">
import CheckboxIndicator from '@/shared/components/base/CheckboxIndicator.vue'

interface OptionItem {
  description?: string
  label: string
  value: number
}

const modelValue = defineModel<number[]>({
  default: [],
})

const props = defineProps<{
  options: OptionItem[]
}>()

const toggleValue = (value: number) => {
  const next = new Set(modelValue.value)
  if (next.has(value)) {
    next.delete(value)
  } else {
    next.add(value)
  }
  modelValue.value = Array.from(next)
}

const isChecked = (value: number) => modelValue.value.includes(value)
</script>

<template>
  <div class="checkbox-group">
    <button
      v-for="option in props.options"
      :key="option.value"
      class="checkbox-group__item"
      :class="{ 'is-checked': isChecked(option.value) }"
      type="button"
      @click="toggleValue(option.value)"
    >
      <!-- 复选组只复用勾选视觉，交互由整块按钮统一承接。 -->
      <span class="checkbox-group__indicator">
        <CheckboxIndicator :checked="isChecked(option.value)" />
      </span>
      <span class="checkbox-group__content">
        <strong>{{ option.label }}</strong>
        <small v-if="option.description">{{ option.description }}</small>
      </span>
    </button>
  </div>
</template>

<style scoped>
.checkbox-group {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.checkbox-group__item {
  padding: 14px;
  border: 1px solid var(--color-border);
  border-radius: 14px;
  background: var(--color-surface-soft);
  display: flex;
  align-items: flex-start;
  gap: 10px;
  cursor: pointer;
  text-align: left;
  transition:
    border-color var(--transition-base),
    background-color var(--transition-base);
}

.checkbox-group__item.is-checked {
  border-color: var(--color-border-strong);
  background: var(--color-fill-strong);
}

.checkbox-group__indicator {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  color: var(--color-text-subtle);
  flex: none;
}

.checkbox-group__item:hover .checkbox-group__indicator,
.checkbox-group__item:focus-visible .checkbox-group__indicator {
  color: color-mix(in srgb, var(--color-text) 78%, transparent);
}

.checkbox-group__item.is-checked .checkbox-group__indicator {
  color: var(--color-text);
}

.checkbox-group__content {
  min-width: 0;
}

.checkbox-group__content strong {
  display: block;
  font-size: 14px;
}

.checkbox-group__content small {
  display: block;
  margin-top: 4px;
  color: var(--color-text-muted);
  line-height: 1.5;
}

@media (max-width: 768px) {
  .checkbox-group {
    grid-template-columns: 1fr;
  }
}
</style>



<script setup lang="ts">
import CheckboxIndicator from '@/shared/components/base/CheckboxIndicator.vue'

const props = withDefaults(
  defineProps<{
    disabled?: boolean
    indeterminate?: boolean
  }>(),
  {
    disabled: false,
    indeterminate: false,
  },
)

const modelValue = defineModel<boolean>({
  default: false,
})

const toggle = () => {
  if (props.disabled) {
    return
  }

  // 复选框只维护布尔状态，半选态由外层根据数据计算。
  modelValue.value = !modelValue.value
}
</script>

<template>
  <button
    class="base-checkbox"
    :class="{
      'is-checked': modelValue,
      'is-disabled': props.disabled,
      'is-indeterminate': props.indeterminate,
    }"
    :aria-checked="props.indeterminate ? 'mixed' : modelValue"
    :disabled="props.disabled"
    type="button"
    @click="toggle"
  >
    <CheckboxIndicator class="base-checkbox__icon" :checked="modelValue" :indeterminate="props.indeterminate" />
  </button>
</template>

<style scoped>
.base-checkbox {
  width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: none;
  background: transparent;
  cursor: pointer;
  flex: none;
}

.base-checkbox:disabled,
.base-checkbox.is-disabled {
  cursor: not-allowed;
  opacity: 0.56;
}

.base-checkbox__icon {
  color: var(--color-text-subtle);
  transition:
    color var(--transition-base),
    filter var(--transition-base);
}

.base-checkbox:hover .base-checkbox__icon,
.base-checkbox:focus-visible .base-checkbox__icon {
  color: color-mix(in srgb, var(--color-text) 78%, transparent);
  filter: drop-shadow(0 0 4px var(--color-border-soft));
}

.base-checkbox.is-checked .base-checkbox__icon,
.base-checkbox.is-indeterminate .base-checkbox__icon {
  color: var(--color-text);
}
</style>



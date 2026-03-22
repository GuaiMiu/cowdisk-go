<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    disabled?: boolean
    loading?: boolean
  }>(),
  {
    disabled: false,
    loading: false,
  },
)

const modelValue = defineModel<boolean>({
  default: false,
})

const toggle = () => {
  if (props.disabled || props.loading) {
    return
  }

  modelValue.value = !modelValue.value
}
</script>

<template>
  <button
    class="base-switch"
    :class="{ 'is-checked': modelValue, 'is-loading': props.loading }"
    :aria-checked="modelValue"
    role="switch"
    :disabled="props.disabled || props.loading"
    type="button"
    @click="toggle"
  >
    <span class="base-switch__track">
      <span class="base-switch__thumb">
        <span v-if="props.loading" class="base-switch__spinner" />
      </span>
    </span>
  </button>
</template>

<style scoped>
.base-switch {
  --switch-width: 44px;
  --switch-height: 24px;
  --switch-padding: 2px;
  --switch-thumb-size: 20px;
  --switch-shift: calc(var(--switch-width) - var(--switch-thumb-size) - var(--switch-padding) * 2);
  width: var(--switch-width);
  height: var(--switch-height);
  display: inline-flex;
  align-items: center;
  justify-content: flex-start;
  padding: 0;
  border: none;
  background: transparent;
  cursor: pointer;
  vertical-align: middle;
  appearance: none;
  transition:
    transform var(--transition-base),
    opacity var(--transition-base);
}

.base-switch:focus-visible {
  outline: none;
}

.base-switch:focus-visible .base-switch__track {
  box-shadow: 0 0 0 4px var(--color-focus-ring);
}

.base-switch:disabled {
  cursor: not-allowed;
  opacity: 0.64;
}

.base-switch__track {
  width: 100%;
  height: 100%;
  padding: var(--switch-padding);
  border-radius: 999px;
  background: var(--color-surface-muted);
  box-shadow: inset 0 0 0 1px var(--color-border-soft);
  display: flex;
  align-items: center;
  transition:
    background-color var(--transition-base),
    box-shadow var(--transition-base);
}

.base-switch.is-checked .base-switch__track {
  background: var(--color-text);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--color-text) 24%, transparent);
}

.base-switch__thumb {
  width: var(--switch-thumb-size);
  height: var(--switch-thumb-size);
  border-radius: 50%;
  background: var(--color-surface);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  box-shadow:
    0 1px 2px color-mix(in srgb, var(--color-text) 18%, transparent),
    0 3px 10px color-mix(in srgb, var(--color-text) 8%, transparent);
  transition:
    transform var(--transition-base),
    background-color var(--transition-base);
}

.base-switch.is-checked .base-switch__thumb {
  transform: translateX(var(--switch-shift));
}

.base-switch__spinner {
  width: 10px;
  height: 10px;
  border: 1.5px solid var(--color-text-subtle);
  border-top-color: transparent;
  border-radius: 50%;
  animation: switch-spin 0.72s linear infinite;
}

@keyframes switch-spin {
  to {
    transform: rotate(360deg);
  }
}
</style>



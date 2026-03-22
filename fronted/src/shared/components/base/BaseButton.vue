<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    block?: boolean
    disabled?: boolean
    loading?: boolean
    nativeType?: 'button' | 'submit' | 'reset'
    size?: 'sm' | 'md'
    type?: 'default' | 'primary' | 'success' | 'info' | 'warning' | 'danger' | 'text'
  }>(),
  {
    block: false,
    disabled: false,
    loading: false,
    nativeType: 'button',
    size: 'md',
    type: 'default',
  },
)
</script>

<template>
  <button
    class="base-button"
    :class="[
      `base-button--${props.type}`,
      `base-button--${props.size}`,
      { 'is-block': props.block, 'is-loading': props.loading },
    ]"
    :disabled="props.disabled || props.loading"
    :type="props.nativeType"
  >
    <span v-if="props.loading" class="base-button__spinner" />
    <slot />
  </button>
</template>

<style scoped>
.base-button {
  --button-bg: var(--color-surface);
  --button-border: var(--color-border);
  --button-color: var(--color-text);
  --button-shadow: none;
  --button-hover-bg: color-mix(in srgb, var(--button-bg) 96%, var(--color-text) 4%);
  --button-hover-border: color-mix(in srgb, var(--button-border) 84%, var(--color-text) 16%);
  --button-hover-color: var(--button-color);
  --button-active-bg: color-mix(in srgb, var(--button-bg) 92%, var(--color-text) 8%);
  --button-active-border: color-mix(in srgb, var(--button-border) 76%, var(--color-text) 24%);
  --button-focus-shadow: 0 0 0 4px var(--color-focus-ring), var(--button-shadow);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  background: var(--button-bg);
  border-color: var(--button-border);
  color: var(--button-color);
  box-shadow: var(--button-shadow);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  font-weight: 600;
  cursor: pointer;
  transition:
    border-color var(--transition-base),
    background-color var(--transition-base),
    color var(--transition-base),
    box-shadow var(--transition-base),
    transform var(--transition-base);
}

.base-button:hover {
  border-color: var(--button-hover-border);
  background: var(--button-hover-bg);
  color: var(--button-hover-color);
}

.base-button:focus-visible {
  outline: none;
  box-shadow: var(--button-focus-shadow);
}

.base-button:active {
  border-color: var(--button-active-border);
  background: var(--button-active-bg);
  transform: none;
}

.base-button:disabled {
  opacity: 0.55;
  cursor: not-allowed;
  transform: none;
  box-shadow: none;
}

.base-button__spinner {
  width: 14px;
  height: 14px;
  border: 2px solid currentColor;
  border-right-color: transparent;
  border-radius: 50%;
  flex: none;
  animation: button-spin 0.72s linear infinite;
}

.base-button--sm {
  min-height: 36px;
  padding: 0 12px;
  font-size: 13px;
}

.base-button--md {
  min-height: 40px;
  padding: 0 16px;
  font-size: 14px;
}

.base-button--primary {
  --button-bg: var(--color-text);
  --button-border: var(--color-text);
  --button-color: var(--color-surface);
  --button-shadow: var(--shadow-soft);
  --button-hover-bg: color-mix(in srgb, var(--color-text) 94%, var(--color-surface) 6%);
  --button-hover-border: color-mix(in srgb, var(--color-text) 94%, var(--color-surface) 6%);
  --button-active-bg: color-mix(in srgb, var(--color-text) 90%, var(--color-surface) 10%);
  --button-active-border: color-mix(in srgb, var(--color-text) 90%, var(--color-surface) 10%);
}

.base-button--default {
  --button-bg: var(--color-surface);
  --button-border: var(--color-border);
  --button-color: var(--color-text);
}

.base-button--text {
  --button-bg: transparent;
  --button-border: transparent;
  --button-color: var(--color-text-muted);
  --button-shadow: none;
  --button-hover-bg: var(--color-fill-soft);
  --button-hover-border: transparent;
  --button-hover-color: var(--color-text);
  --button-active-bg: var(--color-fill-strong);
  --button-active-border: transparent;
}

.base-button--success {
  --button-bg: var(--color-success);
  --button-border: var(--color-success);
  --button-color: var(--color-text-inverse);
  --button-shadow: 0 4px 12px color-mix(in srgb, var(--color-success) 24%, transparent);
  --button-hover-bg: color-mix(in srgb, var(--color-success) 90%, var(--color-text-inverse) 10%);
  --button-hover-border: color-mix(in srgb, var(--color-success) 90%, var(--color-text-inverse) 10%);
  --button-active-bg: color-mix(in srgb, var(--color-success) 82%, var(--color-text-inverse) 18%);
  --button-active-border: color-mix(in srgb, var(--color-success) 82%, var(--color-text-inverse) 18%);
}

.base-button--info {
  --button-bg: var(--color-info);
  --button-border: var(--color-info);
  --button-color: var(--color-text-inverse);
  --button-shadow: 0 4px 12px color-mix(in srgb, var(--color-info) 24%, transparent);
  --button-hover-bg: color-mix(in srgb, var(--color-info) 90%, var(--color-text-inverse) 10%);
  --button-hover-border: color-mix(in srgb, var(--color-info) 90%, var(--color-text-inverse) 10%);
  --button-active-bg: color-mix(in srgb, var(--color-info) 82%, var(--color-text-inverse) 18%);
  --button-active-border: color-mix(in srgb, var(--color-info) 82%, var(--color-text-inverse) 18%);
}

.base-button--warning {
  --button-bg: var(--color-warning);
  --button-border: var(--color-warning);
  --button-color: var(--color-text-inverse);
  --button-shadow: 0 4px 12px color-mix(in srgb, var(--color-warning) 24%, transparent);
  --button-hover-bg: color-mix(in srgb, var(--color-warning) 90%, var(--color-text-inverse) 10%);
  --button-hover-border: color-mix(in srgb, var(--color-warning) 90%, var(--color-text-inverse) 10%);
  --button-active-bg: color-mix(in srgb, var(--color-warning) 82%, var(--color-text-inverse) 18%);
  --button-active-border: color-mix(in srgb, var(--color-warning) 82%, var(--color-text-inverse) 18%);
}

.base-button--danger {
  --button-bg: var(--color-danger);
  --button-border: var(--color-danger);
  --button-color: var(--color-text-inverse);
  --button-shadow: 0 4px 12px color-mix(in srgb, var(--color-danger) 24%, transparent);
  --button-hover-bg: color-mix(in srgb, var(--color-danger) 90%, var(--color-text-inverse) 10%);
  --button-hover-border: color-mix(in srgb, var(--color-danger) 90%, var(--color-text-inverse) 10%);
  --button-active-bg: color-mix(in srgb, var(--color-danger) 82%, var(--color-text-inverse) 18%);
  --button-active-border: color-mix(in srgb, var(--color-danger) 82%, var(--color-text-inverse) 18%);
}

.is-block {
  width: 100%;
}

@keyframes button-spin {
  to {
    transform: rotate(360deg);
  }
}
</style>



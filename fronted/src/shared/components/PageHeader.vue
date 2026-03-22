<script setup lang="ts">
defineProps<{
  description?: string
  title: string
}>()
</script>

<template>
  <header class="page-header">
    <div>
      <h1>{{ title }}</h1>
      <p v-if="description">{{ description }}</p>
    </div>
    <div class="page-header__actions">
      <slot name="actions" />
    </div>
  </header>
</template>

<style scoped>
.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--app-shell-page-header-gap);
}

.page-header > div:first-child {
  display: flex;
  flex-direction: column;
  gap: var(--app-shell-page-header-copy-gap);
}

.page-header h1 {
  font-size: clamp(var(--font-size-2xl), 3vw, var(--font-size-3xl));
  font-weight: var(--font-weight-bold);
  letter-spacing: var(--letter-spacing-tight);
  line-height: 1.1;
  margin: 0;
}

.page-header p {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--font-size-md);
  line-height: 1.7;
}

.page-header__actions {
  display: inline-flex;
  align-items: center;
  gap: 12px;
}

@media (max-width: 768px) {
  .page-header {
    flex-direction: column;
  }

  .page-header__actions {
    width: 100%;
  }
}
</style>



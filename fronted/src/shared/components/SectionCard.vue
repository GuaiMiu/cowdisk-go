<template>
  <section class="section-card">
    <slot />
  </section>
</template>

<style scoped>
.section-card {
  display: flex;
  flex-direction: column;
  gap: var(--space-5);
  min-height: 0;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  background: var(--color-surface);
  box-shadow: var(--shadow-card);
  padding: var(--space-6);
}
</style>



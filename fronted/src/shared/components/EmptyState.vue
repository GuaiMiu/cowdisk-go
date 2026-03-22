<script setup lang="ts">
defineProps<{
  description: string
  title: string
}>()
</script>

<template>
  <div class="empty-state">
    <div class="empty-state__icon" />
    <h3>{{ title }}</h3>
    <p>{{ description }}</p>
  </div>
</template>

<style scoped>
.empty-state {
  min-height: 240px;
  border: 1px dashed var(--color-border-strong);
  border-radius: 24px;
  background: linear-gradient(180deg, var(--color-card-muted-gradient-start) 0%, var(--color-card-muted-gradient-end) 100%);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  text-align: center;
  padding: 40px 24px;
}

.empty-state__icon {
  width: 56px;
  height: 56px;
  border-radius: 18px;
  background: var(--color-badge-bg);
}

.empty-state h3 {
  font-size: 18px;
  font-weight: 700;
}

.empty-state p {
  max-width: 420px;
  color: var(--color-text-muted);
  line-height: 1.7;
}
</style>



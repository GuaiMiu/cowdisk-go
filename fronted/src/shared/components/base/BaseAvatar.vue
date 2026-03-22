<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    name: string
    size?: number
    src?: string
  }>(),
  {
    size: 36,
    src: '',
  },
)

const fallbackText = computed(() => props.name.slice(0, 1).toUpperCase())
</script>

<template>
  <span class="base-avatar" :style="{ width: `${props.size}px`, height: `${props.size}px` }">
    <img v-if="props.src" :src="props.src" :alt="props.name" />
    <span v-else>{{ fallbackText }}</span>
  </span>
</template>

<style scoped>
.base-avatar {
  border-radius: 50%;
  background: linear-gradient(135deg, var(--color-avatar-gradient-start) 0%, var(--color-avatar-gradient-end) 100%);
  color: var(--color-avatar-text);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: 700;
  overflow: hidden;
  flex: none;
}

.base-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
</style>



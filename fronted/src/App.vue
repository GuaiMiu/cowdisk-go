<template>
  <AppMessageHost />
  <AppNotificationHost />
  <AppConfirmHost />
  <RouterView />
</template>

<script setup lang="ts">
import AppConfirmHost from '@/shared/components/feedback/AppConfirmHost.vue'
import AppMessageHost from '@/shared/components/feedback/AppMessageHost.vue'
import AppNotificationHost from '@/shared/components/feedback/AppNotificationHost.vue'
</script>



<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'

import { useAuthStore } from '@/domains/identity/stores/auth'
import BaseButton from '@/shared/components/base/BaseButton.vue'
import { ROUTE_PATH } from '@/app/router/route-map'

const router = useRouter()
const authStore = useAuthStore()
const { t } = useI18n()

const goBackHome = async () => {
  // 404 页统一回到当前账号首个可访问页面，避免落回不存在的旧路径。
  await router.replace(authStore.isAuthenticated ? authStore.firstAccessiblePath : ROUTE_PATH.login)
}
</script>

<template>
  <main class="not-found-page">
    <section class="not-found-card">
      <p class="not-found-card__code">404</p>
      <h1 class="not-found-card__title">{{ t('errorPage.notFoundTitle') }}</h1>
      <p class="not-found-card__description">{{ t('errorPage.notFoundDescription') }}</p>
      <BaseButton type="primary" @click="goBackHome">{{ t('errorPage.backHome') }}</BaseButton>
    </section>
  </main>
</template>

<style scoped>
.not-found-page {
  min-height: 100vh;
  padding: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-page);
}

.not-found-card {
  width: min(100%, 420px);
  padding: 32px;
  border: 1px solid var(--color-border);
  border-radius: 24px;
  background: var(--color-surface-strong);
  box-shadow: var(--shadow-card);
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 16px;
}

.not-found-card__code {
  color: var(--color-primary);
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.18em;
  text-transform: uppercase;
}

.not-found-card__title {
  font-size: 32px;
  line-height: 1.1;
  font-weight: 700;
  color: var(--color-text);
}

.not-found-card__description {
  color: var(--color-text-muted);
  line-height: 1.7;
}

@media (max-width: 768px) {
  .not-found-page {
    padding: 16px;
  }

  .not-found-card {
    padding: 24px;
  }
}
</style>

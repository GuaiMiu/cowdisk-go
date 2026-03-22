<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseCheckboxGroup from '@/shared/components/base/BaseCheckboxGroup.vue'
import BaseDialog from '@/shared/components/base/BaseDialog.vue'
import BaseInput from '@/shared/components/base/BaseInput.vue'
import BaseSelect from '@/shared/components/base/BaseSelect.vue'
import BaseSwitch from '@/shared/components/base/BaseSwitch.vue'
import FormField from '@/shared/components/FormField.vue'

import type { RoleItem, UserItem } from '@/types/admin'
const { t } = useI18n()

const props = defineProps<{
  loading?: boolean
  modelValue: boolean
  roles: RoleItem[]
  user?: UserItem | null
}>()

const emit = defineEmits<{
  (event: 'submit', payload: Record<string, unknown>): void
  (event: 'update:modelValue', value: boolean): void
}>()

const form = reactive({
  username: '',
  email: '',
  password: '',
  nickname: '',
  status: 1,
  is_superuser: false,
  total_space: 1073741824,
  used_space: 0,
  avatar_path: '',
  role_ids: [] as number[],
})

const errors = reactive({
  username: '',
  email: '',
  password: '',
  nickname: '',
  total_space: '',
  used_space: '',
  avatar_path: '',
})

const statusOptions = computed(() => [
  { label: t('userManagement.status.enabled'), value: 1 },
  { label: t('userManagement.status.disabled'), value: 0 },
])

const roleOptions = computed(() => {
  // 角色选项直接从当前页面传入，避免弹窗自行请求造成职责上浮。
  return props.roles.map((role) => ({
    label: role.name,
    value: role.id,
    description: role.description,
  }))
})

watch(
  () => props.user,
  (user) => {
    // 编辑态回填后端字段，创建态回到默认值。
    form.username = user?.username || ''
    form.email = user?.email || ''
    form.password = ''
    form.nickname = user?.nickname || ''
    form.status = user?.status ?? 1
    form.is_superuser = user?.is_superuser ?? false
    form.total_space = user?.total_space ?? 1073741824
    form.used_space = user?.used_space ?? 0
    form.avatar_path = user?.avatar_path || ''
    form.role_ids = user?.role_ids ? [...user.role_ids] : []
  },
  { immediate: true },
)

watch(() => form.username, () => { errors.username = '' })
watch(() => form.email, () => { errors.email = '' })
watch(() => form.password, () => { errors.password = '' })
watch(() => form.nickname, () => { errors.nickname = '' })
watch(() => form.total_space, () => { errors.total_space = '' })
watch(() => form.used_space, () => { errors.used_space = '' })
watch(() => form.avatar_path, () => { errors.avatar_path = '' })

const validateForm = () => {
  const nextErrors = {
    username: '',
    email: '',
    password: '',
    nickname: '',
    total_space: '',
    used_space: '',
    avatar_path: '',
  }

  const username = form.username.trim()
  const email = form.email.trim()
  const password = form.password
  const nickname = form.nickname.trim()
  const totalSpace = Number(form.total_space)
  const usedSpace = Number(form.used_space)
  const avatarPath = form.avatar_path.trim()
  const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

  if (!username) {
    nextErrors.username = t('userManagement.form.validation.usernameRequired')
  } else if (username.length < 3) {
    nextErrors.username = t('userManagement.form.validation.usernameMin')
  } else if (username.length > 64) {
    nextErrors.username = t('userManagement.form.validation.usernameMax')
  }

  if (!email) {
    nextErrors.email = t('userManagement.form.validation.emailRequired')
  } else if (!emailPattern.test(email)) {
    nextErrors.email = t('userManagement.form.validation.emailInvalid')
  } else if (email.length > 128) {
    nextErrors.email = t('userManagement.form.validation.emailMax')
  }

  if (!props.user && !password) {
    nextErrors.password = t('userManagement.form.validation.passwordRequired')
  } else if (password && password.length < 6) {
    nextErrors.password = t('userManagement.form.validation.passwordMin')
  } else if (password.length > 72) {
    nextErrors.password = t('userManagement.form.validation.passwordMax')
  }

  if (nickname.length > 64) {
    nextErrors.nickname = t('userManagement.form.validation.nicknameMax')
  }

  if (!Number.isFinite(totalSpace) || totalSpace < 0) {
    nextErrors.total_space = t('userManagement.form.validation.totalSpaceInvalid')
  }

  if (props.user && (!Number.isFinite(usedSpace) || usedSpace < 0)) {
    nextErrors.used_space = t('userManagement.form.validation.usedSpaceInvalid')
  }

  if (avatarPath.length > 255) {
    nextErrors.avatar_path = t('userManagement.form.validation.avatarPathMax')
  }

  Object.assign(errors, nextErrors)
  return !Object.values(nextErrors).some(Boolean)
}

const submit = () => {
  if (!validateForm()) {
    return
  }

  emit('submit', {
    ...form,
    username: form.username.trim(),
    email: form.email.trim(),
    nickname: form.nickname.trim(),
    avatar_path: form.avatar_path.trim(),
    total_space: Number(form.total_space),
    used_space: Number(form.used_space),
  })
}

const formId = 'user-form-dialog'
</script>

<template>
  <BaseDialog
    :open="props.modelValue"
    :title="props.user ? t('userManagement.form.editTitle') : t('userManagement.form.createTitle')"
    @update:open="emit('update:modelValue', $event)"
  >
    <form :id="formId" class="form-grid" @submit.prevent="submit">
      <FormField :error="errors.username" :label="t('userManagement.form.fields.username')">
        <BaseInput v-model="form.username" :invalid="Boolean(errors.username)" :max-length="64" :placeholder="t('userManagement.form.placeholders.username')" />
      </FormField>
      <FormField :error="errors.email" :label="t('userManagement.form.fields.email')">
        <BaseInput v-model="form.email" :invalid="Boolean(errors.email)" :max-length="128" :placeholder="t('userManagement.form.placeholders.email')" type="email" />
      </FormField>
      <FormField :error="errors.password" :label="t('userManagement.form.fields.password')">
        <BaseInput
          v-model="form.password"
          :invalid="Boolean(errors.password)"
          :max-length="72"
          :placeholder="props.user ? t('userManagement.form.placeholders.passwordOptional') : t('userManagement.form.placeholders.password')"
          type="password"
        />
      </FormField>
      <FormField :error="errors.nickname" :label="t('userManagement.form.fields.nickname')">
        <BaseInput v-model="form.nickname" :invalid="Boolean(errors.nickname)" :max-length="64" :placeholder="t('userManagement.form.placeholders.nickname')" />
      </FormField>
      <FormField :error="errors.total_space" :label="t('userManagement.form.fields.totalSpace')">
        <BaseInput v-model="form.total_space" :invalid="Boolean(errors.total_space)" :min="0" :placeholder="t('userManagement.form.placeholders.totalSpace')" type="number" />
      </FormField>
      <FormField v-if="props.user" :error="errors.used_space" :label="t('userManagement.form.fields.usedSpace')">
        <BaseInput v-model="form.used_space" :invalid="Boolean(errors.used_space)" :min="0" :placeholder="t('userManagement.form.placeholders.usedSpace')" type="number" />
      </FormField>
      <FormField v-if="props.user" :error="errors.avatar_path" :label="t('userManagement.form.fields.avatarPath')">
        <BaseInput v-model="form.avatar_path" :invalid="Boolean(errors.avatar_path)" :max-length="255" :placeholder="t('userManagement.form.placeholders.avatarPath')" />
      </FormField>
      <FormField :label="t('userManagement.form.fields.status')">
        <BaseSelect v-model="form.status" :options="statusOptions" />
      </FormField>
      <FormField :label="t('userManagement.form.fields.superAdmin')">
        <BaseSwitch v-model="form.is_superuser" />
      </FormField>
      <FormField class="form-grid__full" :label="t('userManagement.form.fields.roles')">
        <BaseCheckboxGroup v-model="form.role_ids" :options="roleOptions" />
      </FormField>
    </form>
    <template #footer>
      <div class="dialog-form-actions">
        <BaseButton type="default" @click="emit('update:modelValue', false)">{{ t('common.cancel') }}</BaseButton>
        <BaseButton :form="formId" :loading="props.loading" native-type="submit" type="primary">
          {{ t('common.save') }}
        </BaseButton>
      </div>
    </template>
  </BaseDialog>
</template>

<style scoped>
.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
}

.form-grid__full {
  grid-column: 1 / -1;
}

@media (max-width: 768px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>



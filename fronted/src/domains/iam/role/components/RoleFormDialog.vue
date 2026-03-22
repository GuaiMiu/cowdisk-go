<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseDialog from '@/shared/components/base/BaseDialog.vue'
import BaseInput from '@/shared/components/base/BaseInput.vue'
import BaseSelect from '@/shared/components/base/BaseSelect.vue'
import BaseTextarea from '@/shared/components/base/BaseTextarea.vue'
import FormField from '@/shared/components/FormField.vue'
import RoleMenuPermissionPanel from '@/domains/iam/role/components/RoleMenuPermissionPanel.vue'

import type { MenuItem, RoleItem } from '@/types/admin'
const { t } = useI18n()

const props = defineProps<{
  loading?: boolean
  menus: MenuItem[]
  modelValue: boolean
  role?: RoleItem | null
}>()

const emit = defineEmits<{
  (event: 'submit', payload: Record<string, unknown>): void
  (event: 'update:modelValue', value: boolean): void
}>()

const form = reactive({
  name: '',
  status: 1,
  description: '',
  menu_ids: [] as number[],
})

const errors = reactive({
  name: '',
  description: '',
})

const statusOptions = computed(() => [
  { label: t('roleManagement.status.enabled'), value: 1 },
  { label: t('roleManagement.status.disabled'), value: 0 },
])

watch(
  () => props.role,
  (role) => {
    form.name = role?.name || ''
    form.status = role?.status ?? 1
    form.description = role?.description || ''
    form.menu_ids = role?.menu_ids ? [...role.menu_ids] : []
  },
  { immediate: true },
)

watch(() => form.name, () => { errors.name = '' })
watch(() => form.description, () => { errors.description = '' })

const validateForm = () => {
  const nextErrors = {
    name: '',
    description: '',
  }

  const name = form.name.trim()
  const description = form.description.trim()

  if (!name) {
    nextErrors.name = t('roleManagement.form.validation.nameRequired')
  } else if (name.length < 2) {
    nextErrors.name = t('roleManagement.form.validation.nameMin')
  } else if (name.length > 64) {
    nextErrors.name = t('roleManagement.form.validation.nameMax')
  }

  if (description.length > 255) {
    nextErrors.description = t('roleManagement.form.validation.descriptionMax')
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
    name: form.name.trim(),
    description: form.description.trim(),
  })
}

const formId = 'role-form-dialog'
</script>

<template>
  <BaseDialog
    :open="props.modelValue"
    :title="props.role ? t('roleManagement.form.editTitle') : t('roleManagement.form.createTitle')"
    @update:open="emit('update:modelValue', $event)"
  >
    <form :id="formId" class="form-grid" @submit.prevent="submit">
      <FormField :error="errors.name" :label="t('roleManagement.form.fields.name')">
        <BaseInput v-model="form.name" :invalid="Boolean(errors.name)" :max-length="64" :placeholder="t('roleManagement.form.placeholders.name')" />
      </FormField>
      <FormField :label="t('roleManagement.form.fields.status')">
        <BaseSelect v-model="form.status" :options="statusOptions" />
      </FormField>
      <FormField :error="errors.description" class="form-grid__full" :label="t('roleManagement.form.fields.description')">
        <BaseTextarea v-model="form.description" :invalid="Boolean(errors.description)" :placeholder="t('roleManagement.form.placeholders.description')" />
      </FormField>
      <div class="form-grid__full">
        <RoleMenuPermissionPanel v-model="form.menu_ids" :menus="props.menus" />
      </div>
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



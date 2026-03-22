<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import BaseButton from '@/shared/components/base/BaseButton.vue'
import BaseDialog from '@/shared/components/base/BaseDialog.vue'
import BaseIcon from '@/shared/components/base/BaseIcon.vue'
import BaseInput from '@/shared/components/base/BaseInput.vue'
import BaseSelect from '@/shared/components/base/BaseSelect.vue'
import BaseSwitch from '@/shared/components/base/BaseSwitch.vue'
import BaseTextarea from '@/shared/components/base/BaseTextarea.vue'
import FormField from '@/shared/components/FormField.vue'
import { appIconNames } from '@/types/icon'
import { resolveAppIconName } from '@/utils/icon'

import type { MenuItem } from '@/types/admin'
import type { AppIconName } from '@/types/icon'
const { t } = useI18n()

// 菜单图标和反馈图标分开管理，避免把关闭/告警一类图标暴露到菜单配置里。
const menuIconNames = appIconNames.filter((icon) => !['alert-circle', 'close', 'warning'].includes(icon)) as AppIconName[]

const props = defineProps<{
  loading?: boolean
  menus: MenuItem[]
  menu?: MenuItem | null
  modelValue: boolean
}>()

const emit = defineEmits<{
  (event: 'submit', payload: Record<string, unknown>): void
  (event: 'update:modelValue', value: boolean): void
}>()

const form = reactive({
  parent_id: 0,
  name: '',
  type: 2,
  route_name: '',
  router_path: '',
  component_path: '',
  icon: 'dashboard' as AppIconName,
  redirect: '',
  permission_char: '',
  category: '',
  sort: 10,
  keep_alive: true,
  status: 1,
  description: '',
})

const errors = reactive({
  name: '',
  route_name: '',
  router_path: '',
  component_path: '',
  permission_char: '',
  category: '',
  sort: '',
  description: '',
})

const iconLabelMap: Partial<Record<AppIconName, string>> = {
  bell: t('menuManagement.icons.bell'),
  check: t('menuManagement.icons.check'),
  'chevron-down': t('menuManagement.icons.chevronDown'),
  'chevron-left': t('menuManagement.icons.chevronLeft'),
  'chevron-right': t('menuManagement.icons.chevronRight'),
  dashboard: t('menuManagement.icons.dashboard'),
  files: t('menuManagement.icons.files'),
  help: t('menuManagement.icons.help'),
  'menu-tree': t('menuManagement.icons.menuTree'),
  roles: t('menuManagement.icons.roles'),
  search: t('menuManagement.icons.search'),
  settings: t('menuManagement.icons.settings'),
  share: t('menuManagement.icons.share'),
  'sidebar-collapse': t('menuManagement.icons.sidebarCollapse'),
  'sidebar-expand': t('menuManagement.icons.sidebarExpand'),
  trash: t('menuManagement.icons.trash'),
  users: t('menuManagement.icons.users'),
}

const iconOptions = computed(() => {
  // 菜单图标只允许选择项目内标准 token，避免继续写入历史别名。
  return menuIconNames.map((icon) => ({
    label: iconLabelMap[icon] || icon,
    value: icon,
  }))
})

watch(
  () => props.menu,
  (menu) => {
    form.parent_id = menu?.parent_id ?? 0
    form.name = menu?.name || ''
    form.type = menu?.type ?? 2
    form.route_name = menu?.route_name || ''
    form.router_path = menu?.router_path || ''
    form.component_path = menu?.component_path || ''
    form.icon = resolveAppIconName(menu?.icon, 'dashboard')
    form.redirect = menu?.redirect || ''
    form.permission_char = menu?.permission_char || ''
    form.category = menu?.category || ''
    form.sort = menu?.sort ?? 10
    form.keep_alive = menu?.keep_alive ?? true
    form.status = menu?.status ?? 1
    form.description = menu?.description || ''
  },
  { immediate: true },
)

watch(() => form.name, () => { errors.name = '' })
watch(() => form.route_name, () => { errors.route_name = '' })
watch(() => form.router_path, () => { errors.router_path = '' })
watch(() => form.component_path, () => { errors.component_path = '' })
watch(() => form.permission_char, () => { errors.permission_char = '' })
watch(() => form.category, () => { errors.category = '' })
watch(() => form.sort, () => { errors.sort = '' })
watch(() => form.description, () => { errors.description = '' })

const validateForm = () => {
  const nextErrors = {
    name: '',
    route_name: '',
    router_path: '',
    component_path: '',
    permission_char: '',
    category: '',
    sort: '',
    description: '',
  }

  const name = form.name.trim()
  const routeName = form.route_name.trim()
  const routerPath = form.router_path.trim()
  const componentPath = form.component_path.trim()
  const permissionChar = form.permission_char.trim()
  const category = form.category.trim()
  const description = form.description.trim()
  const sort = Number(form.sort)

  if (!name) {
    nextErrors.name = t('menuManagement.form.validation.nameRequired')
  } else if (name.length > 128) {
    nextErrors.name = t('menuManagement.form.validation.nameMax')
  }

  if (routeName.length > 128) {
    nextErrors.route_name = t('menuManagement.form.validation.routeNameMax')
  }

  if (routerPath.length > 255) {
    nextErrors.router_path = t('menuManagement.form.validation.routerPathMax')
  }

  if (componentPath.length > 255) {
    nextErrors.component_path = t('menuManagement.form.validation.componentPathMax')
  }

  if (permissionChar.length > 128) {
    nextErrors.permission_char = t('menuManagement.form.validation.permissionCharMax')
  }

  if (category.length > 64) {
    nextErrors.category = t('menuManagement.form.validation.categoryMax')
  }

  if (!Number.isFinite(sort) || sort < 0) {
    nextErrors.sort = t('menuManagement.form.validation.sortInvalid')
  }

  if (description.length > 255) {
    nextErrors.description = t('menuManagement.form.validation.descriptionMax')
  }

  if (form.type === 2) {
    if (!routeName) {
      nextErrors.route_name = t('menuManagement.form.validation.routeNameRequiredForPage')
    }
    if (!routerPath) {
      nextErrors.router_path = t('menuManagement.form.validation.routerPathRequiredForPage')
    }
    if (!componentPath) {
      nextErrors.component_path = t('menuManagement.form.validation.componentPathRequiredForPage')
    }
  }

  if (form.type === 3 && !permissionChar) {
    nextErrors.permission_char = t('menuManagement.form.validation.permissionCharRequiredForAction')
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
    route_name: form.route_name.trim(),
    router_path: form.router_path.trim(),
    component_path: form.component_path.trim(),
    redirect: form.redirect.trim(),
    permission_char: form.permission_char.trim(),
    category: form.category.trim(),
    description: form.description.trim(),
    parent_id: Number(form.parent_id),
    sort: Number(form.sort),
  })
}

const parentOptions = computed(() => [
  { label: t('menuManagement.form.rootNode'), value: 0 },
  ...props.menus.map((menu) => ({ label: menu.name, value: menu.id })),
])

const typeOptions = computed(() => [
  { label: t('menuManagement.type.catalog'), value: 1 },
  { label: t('menuManagement.type.page'), value: 2 },
  { label: t('menuManagement.type.action'), value: 3 },
])

const statusOptions = computed(() => [
  { label: t('menuManagement.status.enabled'), value: 1 },
  { label: t('menuManagement.status.disabled'), value: 0 },
])

const formId = 'menu-form-dialog'
</script>

<template>
  <BaseDialog
    :open="props.modelValue"
    :title="props.menu ? t('menuManagement.form.editTitle') : t('menuManagement.form.createTitle')"
    @update:open="emit('update:modelValue', $event)"
  >
    <form :id="formId" class="form-grid" @submit.prevent="submit">
      <FormField :label="t('menuManagement.form.fields.parentId')">
        <BaseSelect v-model="form.parent_id" :options="parentOptions" />
      </FormField>
      <FormField :error="errors.name" :label="t('menuManagement.form.fields.name')">
        <BaseInput v-model="form.name" :invalid="Boolean(errors.name)" :max-length="128" :placeholder="t('menuManagement.form.placeholders.name')" />
      </FormField>
      <FormField :label="t('menuManagement.form.fields.type')">
        <BaseSelect v-model="form.type" :options="typeOptions" />
      </FormField>
      <FormField :label="t('menuManagement.form.fields.status')">
        <BaseSelect v-model="form.status" :options="statusOptions" />
      </FormField>
      <FormField :error="errors.route_name" :label="t('menuManagement.form.fields.routeName')">
        <BaseInput v-model="form.route_name" :invalid="Boolean(errors.route_name)" :max-length="128" :placeholder="t('menuManagement.form.placeholders.routeName')" />
      </FormField>
      <FormField :error="errors.router_path" :label="t('menuManagement.form.fields.routerPath')">
        <BaseInput v-model="form.router_path" :invalid="Boolean(errors.router_path)" :max-length="255" :placeholder="t('menuManagement.form.placeholders.routerPath')" />
      </FormField>
      <FormField :error="errors.component_path" :label="t('menuManagement.form.fields.componentPath')">
        <BaseInput v-model="form.component_path" :invalid="Boolean(errors.component_path)" :max-length="255" :placeholder="t('menuManagement.form.placeholders.componentPath')" />
      </FormField>
      <FormField :label="t('menuManagement.form.fields.icon')">
        <div class="icon-field">
          <BaseSelect v-model="form.icon" :options="iconOptions" />
          <span class="icon-field__preview" :title="form.icon">
            <BaseIcon :name="form.icon" :size="16" />
            <span>{{ form.icon }}</span>
          </span>
        </div>
      </FormField>
      <FormField :label="t('menuManagement.form.fields.redirect')">
        <BaseInput v-model="form.redirect" :placeholder="t('menuManagement.form.placeholders.redirect')" />
      </FormField>
      <FormField :error="errors.permission_char" :label="t('menuManagement.form.fields.permissionChar')">
        <BaseInput v-model="form.permission_char" :invalid="Boolean(errors.permission_char)" :max-length="128" :placeholder="t('menuManagement.form.placeholders.permissionChar')" />
      </FormField>
      <FormField :error="errors.category" :label="t('menuManagement.form.fields.category')">
        <BaseInput v-model="form.category" :invalid="Boolean(errors.category)" :max-length="64" :placeholder="t('menuManagement.form.placeholders.category')" />
      </FormField>
      <FormField :error="errors.sort" :label="t('menuManagement.form.fields.sort')">
        <BaseInput v-model="form.sort" :invalid="Boolean(errors.sort)" :min="0" :placeholder="t('menuManagement.form.placeholders.sort')" type="number" />
      </FormField>
      <FormField :label="t('menuManagement.form.fields.keepAlive')">
        <BaseSwitch v-model="form.keep_alive" />
      </FormField>
      <FormField :error="errors.description" class="form-grid__full" :label="t('menuManagement.form.fields.description')">
        <BaseTextarea v-model="form.description" :invalid="Boolean(errors.description)" :placeholder="t('menuManagement.form.placeholders.description')" />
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

.icon-field {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 12px;
  align-items: center;
}

.icon-field__preview {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 40px;
  padding: 0 12px;
  border: 1px solid var(--color-border);
  border-radius: 10px;
  background: var(--color-surface-soft);
  color: var(--color-text-muted);
  white-space: nowrap;
}

@media (max-width: 768px) {
  .form-grid {
    grid-template-columns: 1fr;
  }

  .icon-field {
    grid-template-columns: 1fr;
  }
}
</style>



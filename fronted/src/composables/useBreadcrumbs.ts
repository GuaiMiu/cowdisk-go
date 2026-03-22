import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'

import { SECTION_HOME_PATH } from '@/app/router/route-map'
import type { BreadcrumbItem } from '@/types/navigation'

export const useBreadcrumbs = () => {
  const route = useRoute()
  const { t } = useI18n()

  const breadcrumbs = computed<BreadcrumbItem[]>(() => {
    const items: BreadcrumbItem[] = []
    const matchedRecords = route.matched.filter((record) => record.meta?.titleKey && record.path !== '/')
    const leafRecord = matchedRecords[matchedRecords.length - 1]
    const sectionKey = leafRecord?.meta?.sectionKey ? String(leafRecord.meta.sectionKey) : ''

    if (sectionKey) {
      // 面包屑优先展示当前页面所属分组，避免始终落成“后台管理 / 当前页”这种过粗层级。
      items.push({
        label: t(sectionKey),
        to: SECTION_HOME_PATH[sectionKey],
      })
    } else {
      const homeKey = route.meta.layout === 'drive' ? 'breadcrumb.driveHome' : 'breadcrumb.home'
      items.push({
        label: t(homeKey),
      })
    }

    matchedRecords
      .forEach((record, index, records) => {
        const isLast = index === records.length - 1
        const titleKey = String(record.meta.titleKey)

        if (titleKey === sectionKey) {
          return
        }

        items.push({
          label: t(titleKey),
          to: isLast ? undefined : record.path,
        })
      })

    return items
  })

  return {
    breadcrumbs,
  }
}



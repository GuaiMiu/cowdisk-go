import type { AdminNavSection } from '@/types/navigation'
import { ROUTE_PATH } from '@/app/router/route-map'

// 网盘导航先保持单分组，后续再按“我的文件/协作/回收”细化信息架构。
export const driveNavigation: AdminNavSection[] = [
  {
    key: 'drive',
    titleKey: 'nav.drive',
    items: [
      {
        key: 'drive-files',
        path: ROUTE_PATH.driveFiles,
        icon: 'files',
        titleKey: 'route.driveFiles',
      },
      {
        key: 'drive-shared-links',
        path: ROUTE_PATH.driveSharedLinks,
        icon: 'share',
        titleKey: 'route.driveSharedLinks',
      },
      {
        key: 'drive-recycle-bin',
        path: ROUTE_PATH.driveRecycleBin,
        icon: 'trash',
        titleKey: 'route.driveRecycleBin',
      },
    ],
  },
]

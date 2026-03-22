import type { RouteRecordRaw } from 'vue-router'

import { ROUTE_PATH } from '../route-map'

export const driveRoutes: RouteRecordRaw = {
  path: ROUTE_PATH.driveRoot,
  component: () => import('@/app/layouts/drive/DriveLayout.vue'),
  meta: {
    layout: 'drive',
  },
  children: [
    {
      path: '',
      redirect: ROUTE_PATH.driveFiles,
    },
    {
      path: 'files',
      name: 'drive-files',
      component: () => import('@/domains/storage/files/views/FileExplorerView.vue'),
      meta: {
        permission: 'disk:file:read',
        titleKey: 'route.driveFiles',
        sectionKey: 'nav.drive',
      },
    },
    {
      path: 'shared-links',
      name: 'drive-shared-links',
      component: () => import('@/domains/storage/shared-links/views/SharedLinksView.vue'),
      meta: {
        permission: 'disk:share:read',
        titleKey: 'route.driveSharedLinks',
        sectionKey: 'nav.drive',
      },
    },
    {
      path: 'recycle-bin',
      name: 'drive-recycle-bin',
      component: () => import('@/domains/storage/recycle/views/RecycleBinView.vue'),
      meta: {
        permission: 'disk:trash:read',
        titleKey: 'route.driveRecycleBin',
        sectionKey: 'nav.drive',
      },
    },
  ],
}

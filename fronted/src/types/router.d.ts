import 'vue-router'

declare module 'vue-router' {
  interface RouteMeta {
    layout?: 'admin' | 'drive'
    permission?: string
    public?: boolean
    sectionKey?: string
    titleKey?: string
  }
}

export {}



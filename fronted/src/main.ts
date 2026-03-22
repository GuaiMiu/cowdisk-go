import { createApp } from 'vue'

import App from './App.vue'
import pinia from './app/stores'
import router from './app/router'
import i18n from './i18n'
import { initializeTheme } from './shared/utils/theme'

import './styles/index.css'

initializeTheme()

const app = createApp(App)

app.use(pinia)
app.use(router)
app.use(i18n)

app.mount('#app')



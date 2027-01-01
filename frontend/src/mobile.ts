import { createPinia } from 'pinia'
import { createApp } from 'vue'
import MobileShell from './layouts/MobileShell.vue'
import { installMobileHost } from './services/bridge/mobileHost'
import './styles/icons.css'
import './styles/app.css'
import './styles/shell.css'
import './styles/themes.css'
import './styles/mobile.css'

document.documentElement.classList.add('mobile-app')
await installMobileHost().catch(() => undefined)
createApp(MobileShell).use(createPinia()).mount('#app')

import { createPinia } from 'pinia'
import { createApp } from 'vue'
import App from './App.vue'
import CaptureView from './components/CaptureView.vue'
import { desktopService } from './services/desktop/desktopService'
import { shareDragText } from './utils/dragText'
import './styles/icons.css'
import './styles/app.css'
import './styles/shell.css'
import './styles/themes.css'

const app = desktopService.isCaptureWindow() ? CaptureView : App
createApp(app).use(createPinia()).mount('#app')
if (app === App) shareDragText(desktopService.setDragText)

if (import.meta.env.VITE_CAPTURE_HOOKS === '1' && app === App) {
  void import('./testing/captureHooks').then((hooks) => hooks.runCaptureHook())
}

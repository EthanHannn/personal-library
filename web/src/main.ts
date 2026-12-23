import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router'
import { initEmbedMode } from './composables/useEmbedMode'
import { initTheme } from './composables/useTheme'
import './style.css'
import './controls.css'

initEmbedMode()
initTheme()
;(window as Window & { __portalNavigate?: (path: string) => void }).__portalNavigate = (path: string) => {
  if (typeof path === 'string' && path.startsWith('/')) {
    void router.push(path)
  }
}
createApp(App).use(router).mount('#app')

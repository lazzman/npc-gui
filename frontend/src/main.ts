import { createApp } from 'vue'
import { createPinia } from 'pinia'
import './styles/fonts.css'
import './styles/tokens.css'
import './styles/base.css'

async function mount() {
  const trayPreview = import.meta.env.DEV && !window.go && new URLSearchParams(location.search).has('tray')
  if (window.go?.main?.TrayPanel || trayPreview) {
    const { default: TrayPanel } = await import('./views/TrayPanelView.vue')
    createApp(TrayPanel).mount('#app')
    return
  }
  const [{ default: App }, { default: router }] = await Promise.all([import('./App.vue'), import('./router')])
  createApp(App).use(createPinia()).use(router).mount('#app')
}

void mount()

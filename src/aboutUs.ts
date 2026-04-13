import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import AboutUsPage from './AboutUsPage.vue'

const app = createApp(AboutUsPage)
app.use(createPinia())
app.mount('#app')

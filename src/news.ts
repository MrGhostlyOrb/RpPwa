import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import NewsPage from './NewsPage.vue'

const app = createApp(NewsPage)
app.use(createPinia())
app.mount('#app')

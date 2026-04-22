import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import CustomPrintedPage from './CustomPrintedPage.vue'

const app = createApp(CustomPrintedPage)
app.use(createPinia())
app.mount('#app')

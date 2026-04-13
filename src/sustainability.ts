import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import SustainabilityPage from './SustainabilityPage.vue'

const app = createApp(SustainabilityPage)
app.use(createPinia())
app.mount('#app')

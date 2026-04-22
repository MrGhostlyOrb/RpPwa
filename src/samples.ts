import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import SamplesPage from './SamplesPage.vue'

const app = createApp(SamplesPage)
app.use(createPinia())
app.mount('#app')

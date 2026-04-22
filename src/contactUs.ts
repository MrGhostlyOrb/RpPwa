import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ContactUsPage from './ContactUsPage.vue'

const app = createApp(ContactUsPage)
app.use(createPinia())
app.mount('#app')

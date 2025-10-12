import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ShopApp from './ShopApp.vue'
import router from './router/index.js'

const app = createApp(ShopApp)
const pinia = createPinia()
app.use(pinia)
app.use(router)
app.mount('#app')

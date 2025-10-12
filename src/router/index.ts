import { createRouter, createWebHistory } from 'vue-router'
import ShopPage from '../ShopPage.vue'
import BasketPage from '../BasketPage.vue'
import CheckoutPage from '../CheckoutPage.vue'

const router = createRouter({
  history: createWebHistory('/shop/'),
  routes: [
    {
      path: '/',
      name: 'shop',
      component: ShopPage,
    },
    {
      path: '/basket',
      name: 'basket',
      component: BasketPage,
    },
    {
      path: '/checkout',
      name: 'checkout',
      component: CheckoutPage,
    },
  ],
})

export default router

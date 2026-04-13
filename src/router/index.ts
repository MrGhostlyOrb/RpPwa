import { createRouter, createWebHistory } from 'vue-router'
import ShopPage from '../ShopPage.vue'
import BasketPage from '../BasketPage.vue'
import CheckoutPage from '../CheckoutPage.vue'
import AboutUsPage from '../AboutUsPage.vue'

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
    {
      path: '/about-us',
      name: 'aboutUs',
      component: AboutUsPage,
    },
  ],
})

export default router

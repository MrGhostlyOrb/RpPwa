<script setup lang="ts">
import { computed, ref } from 'vue'
import ListCard, { type ListCardItem } from './components/ListCard.vue'
import TextCard from './components/TextCard.vue'
import TopHeader from './components/TopHeader.vue'
import type { ActionItem } from './components/UserAction.vue'
import { useShopStore } from './stores/shopStore'

const shopStore = useShopStore()

const products = computed(() => {
  const items: ListCardItem[] = shopStore.cart.map((product) => ({
    text: `${product.name} £${product.price} × ${product.quantity}`,
  }))

  const total = shopStore.cart.reduce((sum, product) => sum + product.price * product.quantity, 0)
  if (shopStore.cart.length > 0) {
    items.push({
      text: `Total: £${total.toFixed(2)} excluding VAT`,
      actions: [checkoutButton, clearBasketButton],
    })
  }
  return items
})

const checkoutButton: ActionItem = {
  text: 'checkout',
  URL: '/checkout',
  type: 'router-link',
  icon: ref('shopping_cart_checkout'),
  style: "button",
}

const clearBasketButton: ActionItem = {
  text: 'remove all items from cart',
  type: 'button',
  function: () => {
    shopStore.clearCart()
  },
  icon: ref("delete"),
  style: "button",
}

const returnToShopButton: ActionItem = {
  type: 'router-link',
  text: 'return to shop',
  URL: '/',
  style: "button",
}

const title = "Basket"
</script>

<template>
  <TopHeader />
  <br />
  <main>
    <ListCard actionLocation="center" v-if="shopStore.cart.length > 0" :list-card-items="products" :title="title"/>
    <TextCard actionLocation="center" v-if="shopStore.cart.length === 0" body="Empty basket" :actions="[returnToShopButton]" :title="title"/>
  </main>
</template>

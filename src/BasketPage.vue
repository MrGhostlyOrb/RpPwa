<script setup lang="ts">
import { computed } from 'vue'
import ListCard, { type ListCardItem } from './components/ListCard.vue'
import TextCard, { type ActionItem } from './components/TextCard.vue'
import TopHeader from './components/TopHeader.vue'
import { useShopStoreWithSessionSync } from './stores/shopStore'

const shopStore = useShopStoreWithSessionSync()

const products = computed<ListCardItem[]>(() => {
  const items: ListCardItem[] = shopStore.cart.map((product) => ({
    text: `${product.name} £${product.price} × ${product.quantity}`,
  }))

  const total = shopStore.cart.reduce((sum, product) => sum + product.price * product.quantity, 0)
  if (shopStore.cart.length > 0) {
    items.push({
      text: `Total: £${total.toFixed(2)} excluding VAT`,
      action: checkoutButton,
    })
  }
  return items
})

const checkoutButton: ActionItem = {
  text: 'checkout',
  URL: '/checkout',
  type: 'router-link',
}

const clearBasketButton: ActionItem = {
  text: 'remove all from cart',
  type: 'button',
  function: () => {
    shopStore.clearCart()
  },
}
</script>

<template>
  <TopHeader />
  <br />
  <main>
    <TextCard title="Basket" />
    <ListCard v-if="shopStore.cart.length > 0" :list-card-items="products" />
    <TextCard v-if="shopStore.cart.length === 0" body="Empty basket" />
    <TextCard v-if="shopStore.cart.length > 0" :actions="[clearBasketButton]" />
  </main>
</template>

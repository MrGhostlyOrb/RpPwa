<script setup lang="ts">
import { onMounted, ref } from 'vue'
import TextCard from './components/TextCard.vue'
import TopHeader from './components/TopHeader.vue'
import router from './router'
import type { ActionItem } from './components/UserAction.vue'
import { useShopStore } from './stores/shopStore'

const shopStore = useShopStore()

const orderSent = ref(false)

let total = 0
shopStore.cart.forEach((product) => {
  total += product.price * product.quantity * 1.2
})

const sendOrder = () => {
  fetch('/order', {
    method: 'POST',
    body: JSON.stringify(shopStore.cart),
  })
  orderSent.value = true
  shopStore.clearCart()
}

const submitOrderButton: ActionItem = {
  type: 'button',
  text: 'Send order',
  function: () => {
    sendOrder()
  },
  style: "button",
}

const returnToShopButton: ActionItem = {
  type: 'router-link',
  text: 'return to shop',
  URL: '/',
  style: "button",
}

onMounted(() => {
  if (shopStore.cart.length < 1) {
    router.push('/')
  }
})
</script>

<template>
  <TopHeader />
  <br />
  <main>
    <TextCard actionLocation="center"
      title="Checkout"
      body="Once you click 'Send Order' your order will be forwarded to our inbox and you will recieve a payment link to recieve your goods. Upon payment your order will be shipped to you."
    />
    <TextCard actionLocation="center"
      v-if="!orderSent"
      :body="'£' + total.toFixed(2) + ' including VAT'"
      :actions="[submitOrderButton]"
    />
    <TextCard actionLocation="center"
      v-if="orderSent"
      body="Your order has been sent, thank you!"
      :actions="[returnToShopButton]"
    />
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import TextCard, { type ActionItem } from './components/TextCard.vue'
import TopHeader from './components/TopHeader.vue'
import { useShopStoreWithSessionSync } from './stores/shopStore'
import router from './router'

const env = window.__ENV__ || {}
console.log(env)

declare global {
  interface Window {
    __ENV__?: {
      CDN_URL?: string
    }
  }
}

const shopStore = useShopStoreWithSessionSync()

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
}

const returnToShopButton: ActionItem = {
  type: 'router-link',
  text: 'return to shop',
  URL: '/',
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
    <TextCard
      title="Checkout"
      body="Once you click 'Send Order' your order will be forwarded to our inbox and you will recieve a payment link to recieve your goods. Upon payment your order will be shipped to you."
    />
    <TextCard
      v-if="!orderSent"
      :body="'£' + total.toFixed(2) + ' including VAT'"
      :actions="[submitOrderButton]"
    />
    <TextCard
      v-if="orderSent"
      body="Your order has been sent, thank you!"
      :actions="[returnToShopButton]"
    />
  </main>
</template>

<style scoped>
header {
  line-height: 1.5;
}

.logo {
  display: block;
  margin: 0 auto 2rem;
}

@media (min-width: 1024px) {
  header {
    display: flex;
    place-items: center;
    padding-right: calc(var(--section-gap) / 2);
  }

  .logo {
    margin: 0 2rem 0 0;
  }

  header .wrapper {
    display: flex;
    place-items: flex-start;
    flex-wrap: wrap;
  }
}
</style>

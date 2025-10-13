<script setup lang="ts">
import { useShopStoreWithSessionSync } from '../stores/shopStore'
import type { ImageItem } from './ImageCard.vue'
import type { ActionItem } from './UserAction.vue'
import UserAction from './UserAction.vue'

export type Product = {
  name: string
  description: string
  price: number
  image: ImageItem
  id: string
  quantity: number
}

const props = defineProps<{
  product: Product
}>()

const shopStore = useShopStoreWithSessionSync()

const addToBasketButton:ActionItem = {
  type: "button",
  text: "Add to basket",
  function: ()=>{shopStore.addToCart(props.product)},
  style: "button",
}
</script>

<template>
  <div class="text-card">
    <img class="image-item" :src="product.image.source" />
    <h1>{{ product.name }}</h1>
    <p v-html="product.description"></p>
    <b>£{{ product.price }} excluding VAT</b>
    <UserAction :actions="[addToBasketButton]" :has-top-margin="true"/>
  </div>
</template>

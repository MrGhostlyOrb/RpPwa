<script setup lang="ts">
import { useShopStoreWithSessionSync } from '../stores/shopStore'
import type { ImageItem } from './ImageCard.vue'

export type Product = {
  name: string
  description: string
  price: number
  image: ImageItem
  id: string
  quantity: number
}

defineProps<{
  product: Product
}>()

const shopStore = useShopStoreWithSessionSync()
</script>

<template>
  <div class="text-card">
    <img class="image-item" :src="product.image.source" />
    <h1>{{ product.name }}</h1>
    <p v-html="product.description"></p>
    <b>£{{ product.price }} excluding VAT</b>
    <div class="action-container">
      <button class="action" @click="shopStore.addToCart(product)">Add to basket</button>
    </div>
  </div>
</template>

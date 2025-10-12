<script setup lang="ts">
import ProductCard, { type Product } from './ProductCard.vue'

defineProps<{
  products: Product[]
}>()
</script>

<template>
  <div class="product-list">
    <div v-for="(product, index) in products" :key="index">
      <ProductCard :product="product" />
    </div>
  </div>
</template>

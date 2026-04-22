<script setup lang="ts">
import type { Product } from '../types/Product';
import ProductCard from './ProductCard.vue';


const props = defineProps<{
  products: Product[]
}>()
</script>

<template>
  <div class="product-list">
    <div v-for="(product, index) in props.products" :key="index">
      <ProductCard :product="product" />
    </div>
  </div>
</template>

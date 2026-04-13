<script setup lang="ts">
import { useShopStore } from '../stores/shopStore'
import type { Product } from '../types/Product';
import type { ActionItem } from './UserAction.vue'
import UserAction from './UserAction.vue'

const props = defineProps<{
  product: Product
}>()

const shopStore = useShopStore()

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
    <UserAction action-location="center" :actions="[addToBasketButton]" :has-top-margin="true"/>
  </div>
</template>

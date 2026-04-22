<script setup lang="ts">
import type { Category } from '../types/Category';
import type { ActionItem } from './UserAction.vue'
import UserAction from './UserAction.vue'

const props = defineProps<{
  category: Category
}>()

const addToBasketButton:ActionItem = {
  type: "link",
  text: "Shop",
  style: "button",
  URL: '/shop/'
}
</script>

<template>
  <div class="text-card">
    <img class="image-item" :src="props.category.image.source" />
    <h1>{{ category.name }}</h1>
    <p v-html="category.description"></p>
    <UserAction action-location="center" :actions="[addToBasketButton]" :has-top-margin="true"/>
  </div>
</template>

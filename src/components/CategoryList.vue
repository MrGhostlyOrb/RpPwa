<script setup lang="ts">
import type { Category } from '../types/Category';
import CategoryCard from './CategoryCard.vue';


const props = defineProps<{
  categories: Category[]
}>()
</script>

<template>
  <div class="product-list">
    <div v-for="(category, index) in props.categories" :key="index">
      <CategoryCard :category="category" />
    </div>
  </div>
</template>

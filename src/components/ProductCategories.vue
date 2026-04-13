<script setup lang="ts">

export type ProductCategory = {
    name: string;
    image: URL;
    location: URL;
}

defineProps<{
  categories: ProductCategory[]
}>()
</script>

<template>
<div style="display: flex; flex-direction: row; align-items: center; justify-content: space-between; gap:10px;">
  <div v-for="(category, index) in categories" :key="index" style="text-align: center; width: 12.5%;">
        <a :href="category.location.href"><div style="aspect-ratio: 1 / 1; background-color: plum; border-radius: 18px; display: flex; flex-direction: column; align-items: center; justify-content: center; padding: 10px; gap: 10px"><img :src="category.image.href" style="height: 100px; width: 100px;"><h4 style="line-height:1.2em; height:2.4em; color: #800080;">{{ category.name }}</h4></div></a>
  </div>
  </div>
</template>

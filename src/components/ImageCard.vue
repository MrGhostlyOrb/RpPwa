<script setup lang="ts">
export type ImageItem = {
  source: string;
  alternativeText: string;
}
defineProps<{
  sources: ImageItem[]
  title?: string
}>()
</script>

<template>
  <div class="image-card">
    <h1>{{ title }}</h1>
    <div class="image-container">
      <div v-for="(item, index) in sources" :key="index">
        <img :alt="item.alternativeText" class="image-item" :src="item.source" />
      </div>
    </div>
  </div>
</template>

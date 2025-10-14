<script setup lang="ts">
import CardTitle from './CardTitle.vue';

export type ImageItem = {
  source: string;
  alternativeText: string;
}
defineProps<{
  sources: ImageItem[];
  title?: string;
}>()
</script>

<template>
  <div class="image-card">
    <CardTitle v-if="title" :text="title" :has-bottom-margin="true"/>
    <div class="image-container">
      <div class="image-container" v-for="(item, index) in sources" :key="index">
        <img :alt="item.alternativeText" class="image-item" :src="item.source" />
      </div>
    </div>
  </div>
</template>

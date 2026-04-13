<script setup lang="ts">
import type { ImageItem } from '../types/ImageItem';
import CardTitle from './CardTitle.vue';

defineProps<{
  sources: ImageItem[];
  title?: string;
}>()
</script>

<template>
  <div>
    <CardTitle v-if="title" :text="title" :has-bottom-margin="true"/>
    <div :class="['image-rack', { 'image-rack-grid': sources.length > 4 }]">
      <a :href="item.link" class="image-rack-container" v-for="(item, index) in sources" :key="index" style="position: relative;">
        <img :alt="item.alternativeText" class="image-rack-item" :src="item.source" />
        <h3 style="position: absolute; bottom: 0; padding: 20px; color: white; font-weight: bold;">{{ item.text }}</h3>
      </a>
    </div>
  </div>
</template>

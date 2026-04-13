<script setup lang="ts">
import type { CardStyle } from '../types/CardStyle';
import type { ImageItem } from '../types/ImageItem';
import CardTitle from './CardTitle.vue';


defineProps<{
  sources: ImageItem[];
  title?: string;
  style?: CardStyle;
}>()
</script>

<template>
  <div :class="`${style === 'card' ? 'image-card' : 'image-box'}`">
    <CardTitle v-if="title" :text="title" :has-bottom-margin="true"/>
    <div class="image-container">
      <div class="image-container" v-for="(item, index) in sources" :key="index">
        <img :alt="item.alternativeText" class="image-item" :src="item.source" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import CardTitle from './CardTitle.vue';

defineProps<{
  title?: string
  source: URL
}>()
</script>

<template>
  <div class="text-card">
    <CardTitle v-if="title" :text="title" :has-bottom-margin="true"/>
    <iframe
      class="frame"
      :title="title"
      id="map"
      loading="lazy"
      :src="source.href"
      width="600"
      height="450"
      allowfullscreen="false"
      aria-hidden="false"
      tabindex="0"
    ></iframe>
  </div>
</template>

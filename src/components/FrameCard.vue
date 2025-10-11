<script setup lang="ts">
defineProps<{
  title: string
  source: URL
}>()
</script>

<template>
  <div class="text-card">
    <h1>{{ title }}</h1>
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

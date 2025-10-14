<script setup lang="ts">

defineProps<{
  text: string;
  hasBottomMargin?: boolean;
}>()
</script>

<template>
  <h2 :class="`heading-2 ${hasBottomMargin ? 'bottom-margin' : ''}`">{{ text }}</h2>
</template>

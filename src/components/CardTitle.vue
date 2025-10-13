<script setup lang="ts">

defineProps<{
  text: string;
}>()
</script>

<template>
  <h2 class="heading-2">{{ text }}</h2>
</template>

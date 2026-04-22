<script setup lang="ts">

const props = withDefaults(defineProps<{
  bodyText?: string
}>(), {})
</script>

<template>
  <div v-if="props.bodyText" v-html="props.bodyText"></div>
</template>

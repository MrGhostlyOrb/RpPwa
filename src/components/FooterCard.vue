<script setup lang="ts">
import TextCard, { type ActionItem } from './TextCard.vue';

const footerButtons: ActionItem[] = [
  {
    URL: '/privacy',
    text: 'privacy policy',
    type: 'link',
  },
  {
    type: 'link',
    URL: 'https://github.com/mrghostlyorb',
    text: 'copyright',
  },
]
</script>

<template>
  <TextCard actionLocation="center" :actions="footerButtons" />
</template>

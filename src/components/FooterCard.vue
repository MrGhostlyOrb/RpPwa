<script setup lang="ts">
import type { ActionItem } from './UserAction.vue';
import TextCard from './TextCard.vue';

const footerButtons: ActionItem[] = [
  {
    URL: '/privacy',
    text: 'privacy policy',
    type: 'link',
    style: "button",
  },
  {
    type: 'link',
    URL: 'https://github.com/mrghostlyorb',
    text: 'copyright',
    style: "button",
  },
]
</script>

<template>
  <TextCard actionLocation="center" :actions="footerButtons" />
</template>

<script setup lang="ts">
import CardTitle from './CardTitle.vue';
import UserAction, { type ActionItem, type ActionLocation } from './UserAction.vue'
defineProps<{
  title?: string
  body?: string
  actions?: ActionItem[]
  actionLocation?: ActionLocation
}>()
</script>

<template>
  <div class="text-card">
    <CardTitle v-if="title" :text="title" :has-bottom-margin="!!body"/>
    <p v-html="body"></p>
    <UserAction :actions="actions" :action-location="actionLocation" :hasTopMargin="!!(title || body)"/>
  </div>
</template>

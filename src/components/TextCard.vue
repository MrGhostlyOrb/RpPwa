<script setup lang="ts">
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
    <h1>{{ title }}</h1>
    <p v-html="body"></p>
    <UserAction :actions="actions" :action-location="actionLocation"/>
  </div>
</template>

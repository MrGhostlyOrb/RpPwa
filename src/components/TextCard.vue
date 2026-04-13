<script setup lang="ts">
import type { CardStyle } from '../types/CardStyle';
import CardTitle from './CardTitle.vue';
import UserAction, { type ActionItem, type ActionLocation } from './UserAction.vue'
withDefaults(defineProps<{
  title?: string
  body?: string
  actions?: ActionItem[]
  actionLocation: ActionLocation
  style?: CardStyle
}>(), {style: 'card'})
</script>

<template>
  <div :class="`${style === 'card' ? 'text-card' : 'text-box'}`">
    <CardTitle v-if="title" :text="title" :has-bottom-margin="!!body"/>
    <p v-if="body" v-html="body"></p>
    <UserAction v-if="actions" :actions="actions" :action-location="actionLocation" :hasTopMargin="!!(title || body)"/>
  </div>
</template>

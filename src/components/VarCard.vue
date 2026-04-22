<script setup lang="ts">
import UserAction, { type ActionItem, type ActionLocation } from './UserAction.vue'
import CardBody from './CardBody.vue';
import type { ImageItem } from '../types/ImageItem';

const props = withDefaults(defineProps<{
  title?: string;
  body?: string;
  image?: ImageItem;
  actions?: ActionItem[];
  actionLocation?: ActionLocation;
  padding?: boolean;
  rounded?: boolean;
  imageCard?: boolean;
  clickable?: boolean;
  components?: boolean;
}>(), {})
</script>

<template>
  <a v-if="props.imageCard" style="position: relative;" :href="clickable ? props.image?.link : undefined">
    <img :src="props.image?.source" :alt="props.image?.alternativeText" :class="'image-rack-item'">
    <h3 style="position: absolute; bottom: 0; padding: 20px; color: white; font-weight: bold;">{{ props.image?.text }}
    </h3>
  </a>
  <div v-if="!props.imageCard"
    :class="`card ${props.padding ? 'padding' : ''} ${props.rounded ? 'rounded' : ''} ${$attrs.class ?? ''}`">
    <h2 v-if="props.title">{{ props.title }}</h2>
    <CardBody :bodyText="props.body" />
    <img class="" v-if="props.image" :src="props.image.source" :alt="props.image.alternativeText"
      :class="'image-rack-item'">
    <UserAction v-if="props.actions" :actions="props.actions" :action-location="props.actionLocation ?? 'center'"
      :hasTopMargin="!!(props.title || props.body)" />
    <div v-if="props.components" style="display: flex;">
      <slot />
    </div>
  </div>
</template>

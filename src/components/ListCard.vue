<script setup lang="ts">
import type { CardStyle } from '../types/CardStyle';
import CardTitle from './CardTitle.vue';
import type { ActionItem, ActionLocation } from './UserAction.vue';
import UserAction from './UserAction.vue';


export type ListCardItem = {
  actions?: ActionItem[];
  text?: string;
  title?: string;
}

defineProps<{
  listCardItems: ListCardItem[];
  title?: string;
  style?: CardStyle;
  actionLocation: ActionLocation;
}>()
</script>

<template>
  <div :class="`${style === 'card' ? 'list-card' : 'list-box'}`">
    <CardTitle v-if="title" :text="title" :has-bottom-margin="true"/>
    <ul class="list-card-link" v-for="(item, index) in listCardItems" :key="index">
      <li class="list-flex left" style="margin: 5px">
        <p v-if="item.text">{{ item.text }}</p>
        <UserAction :action-location="actionLocation" v-if="item.actions" :actions="item.actions" :has-top-margin="!item.actions.some(a => a.type === 'link')"/>
      </li>
    </ul>
  </div>
</template>

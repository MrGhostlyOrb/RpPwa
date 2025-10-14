<script setup lang="ts">
import CardTitle from './CardTitle.vue';
import type { ActionItem } from './UserAction.vue';
import UserAction from './UserAction.vue';


export type ListCardItem = {
  actions?: ActionItem[];
  text: string;
  title?: string;
}

defineProps<{
  listCardItems: ListCardItem[];
  title?: string;
}>()
</script>

<template>
  <div class="list-card">
    <CardTitle v-if="title" :text="title" :has-bottom-margin="true"/>
    <ul class="list-card-link" v-for="(item, index) in listCardItems" :key="index">
      <li class="list-flex left" style="margin: 5px">
        <p>{{ item.text }}</p>
        <UserAction v-if="item.actions" :actions="item.actions" :has-top-margin="!item.actions.some(a => a.type === 'link')"/>
      </li>
    </ul>
  </div>
</template>

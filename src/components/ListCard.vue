<script setup lang="ts">
import type { ActionItem } from './UserAction.vue';
import UserAction from './UserAction.vue';


export type ListCardItem = {
  action?: ActionItem
  text: string
}

defineProps<{
  listCardItems: ListCardItem[]
}>()
</script>

<template>
  <div class="list-card">
    <ul class="list-card-link" v-for="(item, index) in listCardItems" :key="index">
      <li class="list-flex left" style="margin: 5px">
        <p>{{ item.text }}</p>
        <UserAction v-if="item.action" :actions="[item.action]" :has-top-margin="item.action.type == 'link' ? false : true"/>
      </li>
    </ul>
  </div>
</template>

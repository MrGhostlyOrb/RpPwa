<script setup lang="ts">
import type { ActionItem } from './TextCard.vue'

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
        <div v-if="item.action" class="action-container">
          <a v-if="item.action && item.action.type === 'link'" :href="item.action.URL">{{
            item.action.text
          }}</a>
          <router-link
            class="action"
            :to="item.action.URL"
            v-if="item.action && item.action.type === 'router-link'"
            >{{ item.action.text }}</router-link
          >
          <button
            class="action"
            v-if="item.action && item.action.type === 'button'"
            v-on:click="item.action.function()"
          >
            <span v-if="item.action.icon" class="material-icons" style="padding-right: 5px">{{
              item.action.icon
            }}</span>
            {{ item.action.text }}
          </button>
        </div>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
export type ActionItem = ButtonItem | LinkItem | RouterLinkItem
export type ButtonItem = {
  type: 'button'
  function: () => void
  text: string
  icon?: string
}
export type LinkItem = {
  type: 'link'
  URL: string | undefined
  text: string
}
export type RouterLinkItem = {
  type: 'router-link'
  URL: string
  text: string
}
export type ActionLocation = 'left' | 'center' | 'right'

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
    <div v-if="actions" :class="`${actionLocation ?? ''} action-container`">
      <div v-for="(action, index) in actions" :key="index">
        <a class="action" v-if="action.type === 'link'" :href="action.URL">{{ action.text }}</a>
        <router-link class="action" :to="action.URL" v-if="action.type === 'router-link'">{{
          action.text
        }}</router-link>
        <button class="action" v-if="action.type === 'button'" v-on:click="action.function()">
          <span v-if="action.icon" class="material-icons" style="padding-right: 5px">{{
            action.icon
          }}</span>
          {{ action.text }}
        </button>
      </div>
    </div>
  </div>
</template>

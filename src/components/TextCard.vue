<script setup lang="ts">
export type ActionItem = ButtonItem | LinkItem
export type ButtonItem = {
  type: 'button';
  function: () => void;
  text: string;
  icon?: string;
}
export type LinkItem = {
  type: 'link';
  URL: string;
  text: string;
}
export type ActionLocation = "left" | "center" | "right"

defineProps<{
  title?: string;
  body?: string;
  actions?: ActionItem[];
  actionLocation?: ActionLocation
}>()
</script>

<template>
  <div class="text-card">
    <h1>{{ title }}</h1>
    <p v-html="body"></p>
    <br v-if="actions && body" />
    <div v-if="actions" :class="`${actionLocation ?? ''} action-container`">
      <div v-for="(action, index) in actions" :key="index">
        <a class="action" v-if="action.type === 'link'" :href="action.URL">{{ action.text }}</a>
        <button class="action" v-if="action.type === 'button'" v-on:click="action.function()">
          <span v-if="action.icon" class="material-icons" style="padding-right: 5px;">{{ action.icon }}</span>
          {{ action.text }}
        </button>
      </div>
    </div>
  </div>
</template>

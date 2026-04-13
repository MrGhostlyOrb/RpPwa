<script setup lang="ts">
import type { Ref } from 'vue';


export type ActionItem = ButtonItem | LinkItem | RouterLinkItem;


export type ButtonItem = {
  type: 'button';
  function: (param?:unknown) => void;
  text?: string;
  icon?: Ref<string>;
  style: ActionStyle;
}
export type LinkItem = {
  type: 'link';
  URL: string | undefined;
  text?: string;
  icon?: Ref<string>;
  style: ActionStyle;
}
export type RouterLinkItem = {
  type: 'router-link';
  URL: string;
  text?: string;
  icon?: Ref<string>;
  style: ActionStyle;
}
export type ActionLocation = 'left' | 'center' | 'right';

export type ActionStyle = 'link' | 'button' | 'floating' | 'none';


defineProps<{
  actions?: ActionItem[] | undefined;
  actionLocation: ActionLocation;
  hasTopMargin?: boolean | undefined;
}>()
</script>

<template>
  <div v-if="actions" :class="`${actionLocation} action-container ${hasTopMargin ? 'top-margin' : ''}`">
      <div v-for="(action, index) in actions" :key="index">
        <a :class="`action ${action.style} ${actionLocation}`" v-if="action.type === 'link'" :href="action.URL"><span v-if="action.icon" class="material-icons" :style="`${action.text !== '' && action.text ? 'padding-right: 5px' : ''}`">{{
            action.icon.value
          }}</span>{{ action.text ?? "" }}</a>
        <router-link :class="`action ${action.style} ${actionLocation}`" :to="action.URL" v-if="action.type === 'router-link'">
          <span v-if="action.icon" class="material-icons" :style="`${action.text !== '' && action.text ? 'padding-right: 5px' : ''}`">
            {{action.icon.value}}
          </span>{{
          action.text ?? ""
        }}</router-link>
        <button :class="`action ${action.style} ${actionLocation}`" v-if="action.type === 'button'" v-on:click="action.function()">
          <span v-if="action.icon" class="material-icons" :style="`${action.text !== '' && action.text ? 'padding-right: 5px' : ''}`">{{
            action.icon.value
          }}</span>
          {{ action.text ?? "" }}
        </button>
      </div>
    </div>
</template>

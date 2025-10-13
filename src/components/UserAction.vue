<script setup lang="ts">

export type ActionItem = ButtonItem | LinkItem | RouterLinkItem;


export type ButtonItem = {
  type: 'button';
  function: () => void;
  text: string;
  icon?: string;
  style: ActionStyle;
}
export type LinkItem = {
  type: 'link';
  URL: string | undefined;
  text: string;
  icon?: string;
  style: ActionStyle;
}
export type RouterLinkItem = {
  type: 'router-link';
  URL: string;
  text: string;
  icon?: string;
  style: ActionStyle;
}
export type ActionLocation = 'left' | 'center' | 'right';

export type ActionStyle = 'link' | 'button' | 'floating';


defineProps<{
  actions?: ActionItem[] | undefined;
  actionLocation?: ActionLocation | undefined;
  hasTopMargin?: boolean | undefined;
}>()
</script>

<template>
  <div v-if="actions" :class="`${actionLocation ?? ''} action-container ${hasTopMargin ? 'top-margin' : ''}`">
      <div v-for="(action, index) in actions" :key="index">
        <a :class="`action ${action.style}`" v-if="action.type === 'link'" :href="action.URL"><span v-if="action.icon" class="material-icons" style="padding-right: 5px">{{
            action.icon
          }}</span>{{ action.text }}</a>
        <router-link :class="`action ${action.style}`" :to="action.URL" v-if="action.type === 'router-link'">
          <span v-if="action.icon" class="material-icons" style="padding-right: 5px">{{
            action.icon
          }}</span>{{
          action.text
        }}</router-link>
        <button class="action button" v-if="action.type === 'button'" v-on:click="action.function()">
          <span v-if="action.icon" class="material-icons" style="padding-right: 5px">{{
            action.icon
          }}</span>
          {{ action.text }}
        </button>
      </div>
    </div>
</template>

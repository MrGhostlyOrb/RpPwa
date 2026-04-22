<script setup lang="ts">
import UserAction, { type ActionItem } from './UserAction.vue';


defineProps<{
  images: string[];
  title : string;
  subTitle: string;
  body: string;
  actions: ActionItem[];
}>()

</script>

<template>
    <div style="display: flex; flex-direction: column; position: relative;">
        <img style="height: 600px; border-radius: 18px;" src="/static/images/hero.webp">
        <div style="position: absolute; top: 20%; left: 5%; width: 35%;">
            <h1 v-html="title" style="font-weight: bold" class="green-text"></h1>
            <br>
            <h2 style="font-weight: bold; color: gray;">{{ subTitle }}</h2>
            <br>
            <p style="color: gray;" v-html="body"></p>
            <br>
            <br>
            <UserAction action-location="left" :actions="actions"/>
        </div>
    </div>
</template>
